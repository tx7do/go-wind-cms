package server

import (
	"context"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/selector"
	"github.com/go-kratos/kratos/v2/transport/http"

	authzEngine "github.com/tx7do/kratos-authz/engine"
	authz "github.com/tx7do/kratos-authz/middleware"

	swaggerUI "github.com/tx7do/kratos-swagger-ui"

	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"github.com/tx7do/kratos-bootstrap/rpc"

	"go-wind-cms/app/admin/service/cmd/server/assets"
	"go-wind-cms/app/admin/service/internal/service"

	adminV1 "go-wind-cms/api/gen/go/admin/service/v1"
	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"

	"go-wind-cms/pkg/metadata"
	"go-wind-cms/pkg/middleware/auth"
	entmiddleware "go-wind-cms/pkg/middleware/ent"
	applogging "go-wind-cms/pkg/middleware/logging"
	"go-wind-cms/pkg/middleware/tenantgate"
)

// NewRestMiddleware 创建中间件
func NewRestMiddleware(
	ctx *bootstrap.Context,
	accessTokenChecker auth.AccessTokenChecker,
	authorizer authzEngine.Engine,
	tenantQuotaChecker identityV1.TenantQuotaServiceClient,
	apiAuditLogServiceClient auditV1.ApiAuditLogServiceClient,
	loginAuditLogServiceClient auditV1.LoginAuditLogServiceClient,
	operationAuditLogServiceClient auditV1.OperationAuditLogServiceClient,
	permissionAuditLogServiceClient auditV1.PermissionAuditLogServiceClient,
	policyEvaluationLogServiceClient permissionV1.PolicyEvaluationLogServiceClient,
) []middleware.Middleware {
	var ms []middleware.Middleware
	ms = append(ms, logging.Server(ctx.GetLogger()))

	// 策略评估日志：包装鉴权引擎，每次 IsAuthorized 评估判定落
	// sys_policy_evaluation_logs（CMS 现状引擎为 noop，effect_details 如实记录）
	var wrappedAuthorizer authzEngine.Authorizer = newEvalLoggingEngine(authorizer, policyEvaluationLogServiceClient)

	// add white list for authentication.
	// GenerateCaptcha 和 VerifyCaptcha 必须在白名单中，因为登录需要验证码，
	// 而获取验证码时用户尚无 token（鸡生蛋问题）。
	rpc.AddWhiteList(
		adminV1.OperationAuthenticationServiceLogin,
		adminV1.OperationAuthenticationServiceGenerateCaptcha,
		adminV1.OperationAuthenticationServiceVerifyCaptcha,
		// AuthenticationService.GetOidcAuthorizeUrl：OIDC 登录的前置步骤（登录页
		// 尚无 token），与 Login 同列免鉴权；state 防 CSRF 由 core 生成校验。
		adminV1.OperationAuthenticationServiceGetOidcAuthorizeUrl,
		// AuthenticationService.RefreshToken：access token 过期后凭 refresh_token 换新，
		// 调用时 bearer 往往已过期，若要求有效 token 刷新将永远 401。
		adminV1.OperationAuthenticationServiceRefreshToken,
		// AuthenticationService.ForgotPassword / ResetPasswordByCode：忘记密码两步
		//（发重置验证码 / 凭码重置），发生在登录之前、调用方必然无 token。
		// 防枚举由 core 的"查无此人静默 200"承担，验证码单次有效 10 分钟。
		adminV1.OperationAuthenticationServiceForgotPassword,
		adminV1.OperationAuthenticationServiceResetPasswordByCode,
		// AuthenticationService.GetTenantBranding：登录页按租户编号渲染 Logo/名称，
		// 登录前置步骤；只暴露展示字段，未命中返回 found=false 防枚举。
		adminV1.OperationAuthenticationServiceGetTenantBranding,
		// AccessKeyService.IssueToken：AK/SK 令牌交换（机器对机器），免鉴权——
		// 它本身即是认证；调用方凭 AccessKey 头无 bearer，须在白名单内。
		adminV1.OperationAccessKeyServiceIssueToken,
		// MFAService.VerifyMFAChallenge：两步验证挑战校验（半登录态换正式令牌），
		// 调用方仅持一次性挑战凭据、无 bearer；凭据本身 5 分钟一次性消费即防护。
		adminV1.OperationMFAServiceVerifyMFAChallenge,
	)

	ms = append(ms, applogging.Server(
		applogging.WithWriteApiLogFunc(func(ctx context.Context, data *auditV1.ApiAuditLog) error {
			data.Source = trans.Ptr("admin")
			ctx, _ = metadata.NewContext(ctx, metadata.NewUserOperator(0, 0, 0, identityV1.DataScope_ALL))
			// TODO 如果系统的负载比较小，可以同步写入数据库，否则，建议使用异步方式，即投递进队列。
			_, err := apiAuditLogServiceClient.Create(ctx, &auditV1.CreateApiAuditLogRequest{Data: data})
			return err
		}),
		applogging.WithWriteLoginLogFunc(func(ctx context.Context, data *auditV1.LoginAuditLog) error {
			// TODO 如果系统的负载比较小，可以同步写入数据库，否则，建议使用异步方式，即投递进队列。
			data.Source = trans.Ptr("admin")
			ctx, _ = metadata.NewContext(ctx, metadata.NewUserOperator(0, 0, 0, identityV1.DataScope_ALL))
			_, err := loginAuditLogServiceClient.Create(ctx, &auditV1.CreateLoginAuditLogRequest{Data: data})
			return err
		}),
		applogging.WithWriteOperationLogFunc(func(ctx context.Context, data *auditV1.OperationAuditLog) error {
			ctx, _ = metadata.NewContext(ctx, metadata.NewUserOperator(0, 0, 0, identityV1.DataScope_ALL))
			_, err := operationAuditLogServiceClient.Create(ctx, &auditV1.CreateOperationAuditLogRequest{Data: data})
			return err
		}),
		applogging.WithWritePermissionAuditLogFunc(func(ctx context.Context, data *auditV1.PermissionAuditLog) error {
			ctx, _ = metadata.NewContext(ctx, metadata.NewUserOperator(0, 0, 0, identityV1.DataScope_ALL))
			_, err := permissionAuditLogServiceClient.Create(ctx, &auditV1.CreatePermissionAuditLogRequest{Data: data})
			return err
		}),
	))

	// 鉴权必须在 ent.Server() 之前执行：auth.Server 对非白名单请求注入
	// OperatorMetadata，随后 ent.Server() 才能据此构建带租户作用域的 UserViewer。
	// 若顺序颠倒，ent.Server() 总以 md==nil 兜底为 SystemViewer，导致租户隔离失效。
	// tenantgate 最后：依赖 auth 注入的操作者租户，做租户状态与 API_CALL 配额闸门
	//（fail-open；判定在 core，审计中间件在最外层已被拒绝的请求同样落行同口径）。
	ms = append(ms, selector.Server(
		auth.Server(
			auth.WithAccessTokenChecker(accessTokenChecker),
			auth.WithInjectMetadata(true),
			auth.WithInjectEnt(true),
		),
		authz.Server(wrappedAuthorizer),
		tenantgate.Server(tenantQuotaChecker),
	).Match(rpc.NewRestWhiteListMatcher()).Build())

	// ent.Server() 必须在 auth.Server 之后：此时非白名单请求已注入 OperatorMetadata，
	// 可构建 UserViewer；白名单请求（登录/验证码）md==nil 但在白名单内，兜底 SystemViewer。
	ms = append(ms, entmiddleware.Server())

	return ms
}

// NewRestServer new an REST server.
func NewRestServer(
	ctx *bootstrap.Context,

	middlewares []middleware.Middleware,
	accessTokenChecker auth.AccessTokenChecker,

	userService *service.UserService,
	userProfileService *service.UserProfileService,
	mfaService *service.MFAService,
	backupService *service.BackupService,
	searchSynonymService *service.SearchSynonymService,
	reviewLogService *service.ReviewLogService,
	roleService *service.RoleService,
	tenantService *service.TenantService,
	orgUnitService *service.OrgUnitService,
	positionService *service.PositionService,

	menuSvc *service.MenuService,
	apiService *service.ApiService,
	permissionGroupService *service.PermissionGroupService,
	permissionService *service.PermissionService,

	adminPortalService *service.AdminPortalService,
	previewService *service.PreviewService,
	taskService *service.TaskService,

	authenticationService *service.AuthenticationService,
	loginPolicyService *service.LoginPolicyService,

	dictTypeService *service.DictTypeService,
	dictEntryService *service.DictEntryService,
	languageService *service.LanguageService,

	fileSvc *service.FileService,
	fileTransferService *service.FileTransferService,

	translatorService *service.TranslatorService,

	internalMessageService *service.InternalMessageService,
	internalMessageCategoryService *service.InternalMessageCategoryService,
	internalMessageRecipientService *service.InternalMessageRecipientService,

	apiAuditLogService *service.ApiAuditLogService,
	dataAccessAuditLogService *service.DataAccessAuditLogService,
	loginAuditLogService *service.LoginAuditLogService,
	policyEvaluationLogService *service.PolicyEvaluationLogService,
	operationAuditLogService *service.OperationAuditLogService,
	permissionAuditLogService *service.PermissionAuditLogService,

	commentService *service.CommentService,
	interactionAdminService *service.InteractionAdminService,
	statsService *service.StatsService,
	aiProviderService *service.AiProviderService,
	aiContentService *service.AiContentService,
	aiChatService *service.AiChatService,
	aiConversationService *service.AiConversationService,
	aiMessageService *service.AiMessageService,
	aiKnowledgeService *service.AiKnowledgeService,
	aiUsageLogService *service.AiUsageLogService,
	aiQueryService *service.AiQueryService,
	auditExportService *service.AuditExportService,

	postService *service.PostService,
	categoryService *service.CategoryService,
	tagService *service.TagService,
	contentModelService *service.ContentModelService,
	componentDefinitionService *service.ComponentDefinitionService,
	pageService *service.PageService,

	siteService *service.SiteService,
	siteSettingService *service.SiteSettingService,
	navigationService *service.NavigationService,
	navigationItemService *service.NavigationItemService,

	mediaAssetService *service.MediaAssetService,
	socialService *service.SocialService,
	webhookService *service.WebhookService,
	formSubmissionService *service.FormSubmissionService,
	redirectService *service.RedirectService,
	experimentService *service.ExperimentService,
	editLockService *service.EditLockService,

	flowRuleService *service.FlowRuleService,

	notificationService *service.NotificationService,
	monitorAlertService *service.MonitorAlertService,
	onlineSessionService *service.OnlineSessionService,
	accessKeyService *service.AccessKeyService,
	tenantQuotaService *service.TenantQuotaService,
	configService *service.ConfigService,
	aiAgentService *service.AiAgentService,
	serverMonitorService *service.ServerMonitorService,
	redisCacheMonitorService *service.RedisCacheMonitorService,
	notificationChannelService *service.NotificationChannelService,
	notificationRuleService *service.NotificationRuleService,
	notificationTemplateService *service.NotificationTemplateService,
	notificationPreferenceService *service.NotificationPreferenceService,

	// register:param ── 新模块服务形参在此行后注册(make register 工具锚点,勿删)
) *http.Server {
	cfg := ctx.GetConfig()

	if cfg == nil || cfg.Server == nil || cfg.Server.Rest == nil {
		return nil
	}

	srv, err := rpc.CreateRestServer(cfg, middlewares...)
	if err != nil {
		panic(err)
	}

	// 全站请求体护栏包在最外层（CORS/pprof 过滤器与路由都在其内层），
	// 使 401/413 的判定发生在任何 body 读取之前。
	srv.Handler = requestBodyGuard(accessTokenChecker)(srv.Handler)

	adminV1.RegisterAuthenticationServiceHTTPServer(srv, authenticationService)
	adminV1.RegisterLoginPolicyServiceHTTPServer(srv, loginPolicyService)

	adminV1.RegisterUserProfileServiceHTTPServer(srv, userProfileService)
	adminV1.RegisterMFAServiceHTTPServer(srv, mfaService)
	adminV1.RegisterBackupServiceHTTPServer(srv, backupService)
	adminV1.RegisterSearchSynonymServiceHTTPServer(srv, searchSynonymService)
	adminV1.RegisterReviewLogServiceHTTPServer(srv, reviewLogService)
	adminV1.RegisterUserServiceHTTPServer(srv, userService)
	adminV1.RegisterRoleServiceHTTPServer(srv, roleService)
	adminV1.RegisterTenantServiceHTTPServer(srv, tenantService)
	adminV1.RegisterOrgUnitServiceHTTPServer(srv, orgUnitService)
	adminV1.RegisterPositionServiceHTTPServer(srv, positionService)

	adminV1.RegisterAdminPortalServiceHTTPServer(srv, adminPortalService)
	adminV1.RegisterPreviewServiceHTTPServer(srv, previewService)
	adminV1.RegisterTaskServiceHTTPServer(srv, taskService)

	adminV1.RegisterDictTypeServiceHTTPServer(srv, dictTypeService)
	adminV1.RegisterDictEntryServiceHTTPServer(srv, dictEntryService)
	adminV1.RegisterLanguageServiceHTTPServer(srv, languageService)

	adminV1.RegisterApiServiceHTTPServer(srv, apiService)
	adminV1.RegisterMenuServiceHTTPServer(srv, menuSvc)
	adminV1.RegisterPermissionGroupServiceHTTPServer(srv, permissionGroupService)
	adminV1.RegisterPermissionServiceHTTPServer(srv, permissionService)

	adminV1.RegisterApiAuditLogServiceHTTPServer(srv, apiAuditLogService)
	adminV1.RegisterDataAccessAuditLogServiceHTTPServer(srv, dataAccessAuditLogService)
	adminV1.RegisterLoginAuditLogServiceHTTPServer(srv, loginAuditLogService)
	adminV1.RegisterOperationAuditLogServiceHTTPServer(srv, operationAuditLogService)
	adminV1.RegisterPermissionAuditLogServiceHTTPServer(srv, permissionAuditLogService)
	adminV1.RegisterPolicyEvaluationLogServiceHTTPServer(srv, policyEvaluationLogService)

	// 审计日志/用量流水服务端导出：手动注册（二进制文件响应 + Content-Disposition，
	// proto 生成路由不支持）。鉴权在 handler 内显式做（验 Bearer + 重建操作者）。
	srv.Route("/").GET("admin/v1/audit-logs:export", func(ctx http.Context) error {
		return auditExportService.ServeExport(ctx.Response(), ctx.Request())
	})
	srv.Route("/").GET("admin/v1/ai/usage-logs:export", func(ctx http.Context) error {
		return auditExportService.ServeAiUsageExport(ctx.Response(), ctx.Request())
	})

	adminV1.RegisterInternalMessageServiceHTTPServer(srv, internalMessageService)
	adminV1.RegisterInternalMessageCategoryServiceHTTPServer(srv, internalMessageCategoryService)
	adminV1.RegisterInternalMessageRecipientServiceHTTPServer(srv, internalMessageRecipientService)

	adminV1.RegisterTranslatorServiceHTTPServer(srv, translatorService)

	// 注册文件传输服务，用于处理文件上传下载等功能
	// TODO 它不能够使用代码生成器生成的Handler，需要手动注册。代码生成器生成的Handler无法处理文件上传下载的请求。
	// 但，代码生成器生成代码可以提供给OpenAPI使用。
	registerFileTransferServiceHandler(srv, fileTransferService)
	adminV1.RegisterFileServiceHTTPServer(srv, fileSvc)

	adminV1.RegisterPostServiceHTTPServer(srv, postService)

	// 内容模型管理 HTTP 路由
	adminV1.RegisterContentModelServiceHTTPServer(srv, contentModelService)
	adminV1.RegisterComponentDefinitionServiceHTTPServer(srv, componentDefinitionService)
	adminV1.RegisterCategoryServiceHTTPServer(srv, categoryService)
	adminV1.RegisterTagServiceHTTPServer(srv, tagService)
	adminV1.RegisterCommentServiceHTTPServer(srv, commentService)
	adminV1.RegisterSocialServiceHTTPServer(srv, socialService)
	adminV1.RegisterWebhookServiceHTTPServer(srv, webhookService)

	adminV1.RegisterFlowRuleServiceHTTPServer(srv, flowRuleService)
	adminV1.RegisterFormSubmissionServiceHTTPServer(srv, formSubmissionService)
	adminV1.RegisterRedirectServiceHTTPServer(srv, redirectService)
	adminV1.RegisterExperimentServiceHTTPServer(srv, experimentService)
	adminV1.RegisterEditLockServiceHTTPServer(srv, editLockService)
	adminV1.RegisterNotificationServiceHTTPServer(srv, notificationService)
	adminV1.RegisterMonitorAlertServiceHTTPServer(srv, monitorAlertService)
	adminV1.RegisterOnlineSessionServiceHTTPServer(srv, onlineSessionService)
	adminV1.RegisterAccessKeyServiceHTTPServer(srv, accessKeyService)
	adminV1.RegisterTenantQuotaServiceHTTPServer(srv, tenantQuotaService)
	adminV1.RegisterConfigServiceHTTPServer(srv, configService)
	adminV1.RegisterAiAgentServiceHTTPServer(srv, aiAgentService)
	adminV1.RegisterServerMonitorServiceHTTPServer(srv, serverMonitorService)
	adminV1.RegisterRedisCacheMonitorServiceHTTPServer(srv, redisCacheMonitorService)
	adminV1.RegisterNotificationChannelServiceHTTPServer(srv, notificationChannelService)
	adminV1.RegisterNotificationRuleServiceHTTPServer(srv, notificationRuleService)
	adminV1.RegisterNotificationTemplateServiceHTTPServer(srv, notificationTemplateService)
	adminV1.RegisterNotificationPreferenceServiceHTTPServer(srv, notificationPreferenceService)
	adminV1.RegisterInteractionAdminServiceHTTPServer(srv, interactionAdminService)
	adminV1.RegisterStatsServiceHTTPServer(srv, statsService)
	adminV1.RegisterAiProviderServiceHTTPServer(srv, aiProviderService)
	adminV1.RegisterAiContentServiceHTTPServer(srv, aiContentService)
	adminV1.RegisterAiChatServiceHTTPServer(srv, aiChatService)
	adminV1.RegisterAiConversationServiceHTTPServer(srv, aiConversationService)
	adminV1.RegisterAiMessageServiceHTTPServer(srv, aiMessageService)
	adminV1.RegisterAiKnowledgeBaseServiceHTTPServer(srv, aiKnowledgeService)
	adminV1.RegisterAiUsageLogServiceHTTPServer(srv, aiUsageLogService)
	adminV1.RegisterAiQueryServiceHTTPServer(srv, aiQueryService)
	adminV1.RegisterPageServiceHTTPServer(srv, pageService)

	adminV1.RegisterSiteSettingServiceHTTPServer(srv, siteSettingService)
	adminV1.RegisterSiteServiceHTTPServer(srv, siteService)
	adminV1.RegisterNavigationServiceHTTPServer(srv, navigationService)
	adminV1.RegisterNavigationItemServiceHTTPServer(srv, navigationItemService)

	adminV1.RegisterMediaAssetServiceHTTPServer(srv, mediaAssetService)

	// register:route ── 新模块路由在此行后注册(make register 工具锚点,勿删)

	if cfg.GetServer().GetRest().GetEnableSwagger() {
		swaggerUI.RegisterSwaggerUIServerWithOption(
			srv,
			swaggerUI.WithTitle("GoWind Content Hub Admin API"),
			swaggerUI.WithMemoryData(assets.OpenApiData, "yaml"),
		)
	}

	return srv
}
