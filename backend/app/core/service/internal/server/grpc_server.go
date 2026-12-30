package server

import (
	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/transport/grpc"

	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"github.com/tx7do/kratos-bootstrap/rpc"

	"go-wind-cms/app/core/service/internal/service"

	accesskeyV1 "go-wind-cms/api/gen/go/access_key/service/v1"
	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	commentV1 "go-wind-cms/api/gen/go/comment/service/v1"
	configV1 "go-wind-cms/api/gen/go/config/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	dictV1 "go-wind-cms/api/gen/go/dict/service/v1"
	flowV1 "go-wind-cms/api/gen/go/flow/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	interactionV1 "go-wind-cms/api/gen/go/interaction/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
	monitorAlertV1 "go-wind-cms/api/gen/go/monitor_alert/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	onlineSessionV1 "go-wind-cms/api/gen/go/online_session/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	redisCacheV1 "go-wind-cms/api/gen/go/redis_cache/service/v1"
	serverMonitorV1 "go-wind-cms/api/gen/go/server_monitor/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	statsV1 "go-wind-cms/api/gen/go/stats/service/v1"
	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"
	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
	webhookV1 "go-wind-cms/api/gen/go/webhook/service/v1"

	"go-wind-cms/pkg/middleware/ent"

	"go-wind-cms/app/core/service/internal/data"
)

func NewGrpcMiddleware(
	ctx *bootstrap.Context,
	dataAccessAuditLogRepo *data.DataAccessAuditLogRepo,
) []middleware.Middleware {
	var ms []middleware.Middleware
	ms = append(ms, logging.Server(ctx.GetLogger()))
	ms = append(ms, ent.Server())
	// 数据访问审计：pre-handler 种累加器、post-handler 落库。须在 ent.Server 之后
	//（操作者 viewer 由其注入）；中间件在 handler 外层，SQL 全部发生在其 handler
	// 阶段，累加器覆盖完整。
	auditAccumulator := NewAuditAccumulatorMiddleware(dataAccessAuditLogRepo)
	ms = append(ms, auditAccumulator.Middleware())
	return ms
}

// NewGrpcServer new a gRPC server.
func NewGrpcServer(
	ctx *bootstrap.Context,
	middlewares []middleware.Middleware,

	authenticationService *service.AuthenticationService,
	mfaService *service.MFAService,
	backupArchiveService *service.BackupArchiveService,
	searchSynonymService *service.SearchSynonymService,
	reviewLogService *service.ReviewLogService,
	loginPolicyService *service.LoginPolicyService,
	userCredentialService *service.UserCredentialService,

	taskService *service.TaskService,
	monitorAlertService *service.MonitorAlertService,
	onlineSessionService *service.OnlineSessionService,
	accessKeyService *service.AccessKeyService,
	tenantQuotaService *service.TenantQuotaService,
	configService *service.ConfigService,
	aiAgentService *service.AiAgentService,
	serverMonitorService *service.ServerMonitorService,
	redisCacheMonitorService *service.RedisCacheMonitorService,

	fileService *service.FileService,

	dictTypeService *service.DictTypeService,
	dictEntryService *service.DictEntryService,
	languageService *service.LanguageService,

	tenantService *service.TenantService,
	userService *service.UserService,
	roleService *service.RoleService,
	positionService *service.PositionService,
	orgUnitService *service.OrgUnitService,

	menuService *service.MenuService,
	apiService *service.ApiService,
	permissionService *service.PermissionService,
	permissionGroupService *service.PermissionGroupService,
	permissionAuditLogService *service.PermissionAuditLogService,
	policyEvaluationLogService *service.PolicyEvaluationLogService,

	loginAuditLogService *service.LoginAuditLogService,
	apiAuditLogService *service.ApiAuditLogService,
	operationAuditLogService *service.OperationAuditLogService,
	dataAccessAuditLogService *service.DataAccessAuditLogService,

	internalMessageService *service.InternalMessageService,
	internalMessageCategoryService *service.InternalMessageCategoryService,
	internalMessageRecipientService *service.InternalMessageRecipientService,

	commentService *service.CommentService,

	interactionService *service.InteractionService,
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

	flowService *service.FlowService,
	postService *service.PostService,
	categoryService *service.CategoryService,
	tagService *service.TagService,
	pageService *service.PageService,

	contentModelService *service.ContentModelService,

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
	collabDocStateService *service.CollabDocStateService,

	notificationService *service.NotificationService,
	notificationChannelService *service.NotificationChannelService,
	notificationRuleService *service.NotificationRuleService,
	notificationTemplateService *service.NotificationTemplateService,
	notificationPreferenceService *service.NotificationPreferenceService,

	// register:param ── 新模块服务形参在此行后注册(make register 工具锚点,勿删)
) (*grpc.Server, error) {
	cfg := ctx.GetConfig()

	if cfg == nil || cfg.Server == nil || cfg.Server.Grpc == nil {
		return nil, nil
	}

	srv, err := rpc.CreateGrpcServer(cfg, middlewares...)
	if err != nil {
		return nil, err
	}

	taskV1.RegisterTaskServiceServer(srv, taskService)
	monitorAlertV1.RegisterMonitorAlertServiceServer(srv, monitorAlertService)
	onlineSessionV1.RegisterOnlineSessionServiceServer(srv, onlineSessionService)
	accesskeyV1.RegisterAccessKeyServiceServer(srv, accessKeyService)
	identityV1.RegisterTenantQuotaServiceServer(srv, tenantQuotaService)
	configV1.RegisterConfigServiceServer(srv, configService)
	aiV1.RegisterAiAgentServiceServer(srv, aiAgentService)
	serverMonitorV1.RegisterServerMonitorServiceServer(srv, serverMonitorService)
	redisCacheV1.RegisterRedisCacheMonitorServiceServer(srv, redisCacheMonitorService)

	authenticationV1.RegisterLoginPolicyServiceServer(srv, loginPolicyService)
	authenticationV1.RegisterAuthenticationServiceServer(srv, authenticationService)
	authenticationV1.RegisterMFAServiceServer(srv, mfaService)
	taskV1.RegisterBackupArchiveServiceServer(srv, backupArchiveService)
	contentV1.RegisterSearchSynonymServiceServer(srv, searchSynonymService)
	contentV1.RegisterReviewLogServiceServer(srv, reviewLogService)
	authenticationV1.RegisterUserCredentialServiceServer(srv, userCredentialService)

	dictV1.RegisterDictTypeServiceServer(srv, dictTypeService)
	dictV1.RegisterDictEntryServiceServer(srv, dictEntryService)
	dictV1.RegisterLanguageServiceServer(srv, languageService)

	permissionV1.RegisterApiServiceServer(srv, apiService)
	permissionV1.RegisterMenuServiceServer(srv, menuService)

	permissionV1.RegisterPermissionServiceServer(srv, permissionService)
	permissionV1.RegisterPermissionGroupServiceServer(srv, permissionGroupService)
	permissionV1.RegisterPolicyEvaluationLogServiceServer(srv, policyEvaluationLogService)
	permissionV1.RegisterRoleServiceServer(srv, roleService)

	identityV1.RegisterUserServiceServer(srv, userService)
	identityV1.RegisterOrgUnitServiceServer(srv, orgUnitService)
	identityV1.RegisterPositionServiceServer(srv, positionService)
	identityV1.RegisterTenantServiceServer(srv, tenantService)

	auditV1.RegisterLoginAuditLogServiceServer(srv, loginAuditLogService)
	auditV1.RegisterApiAuditLogServiceServer(srv, apiAuditLogService)
	auditV1.RegisterOperationAuditLogServiceServer(srv, operationAuditLogService)
	auditV1.RegisterDataAccessAuditLogServiceServer(srv, dataAccessAuditLogService)
	auditV1.RegisterPermissionAuditLogServiceServer(srv, permissionAuditLogService)

	storageV1.RegisterFileServiceServer(srv, fileService)

	internalMessageV1.RegisterInternalMessageServiceServer(srv, internalMessageService)
	internalMessageV1.RegisterInternalMessageCategoryServiceServer(srv, internalMessageCategoryService)
	internalMessageV1.RegisterInternalMessageRecipientServiceServer(srv, internalMessageRecipientService)

	commentV1.RegisterCommentServiceServer(srv, commentService)

	interactionV1.RegisterInteractionServiceServer(srv, interactionService)
	interactionV1.RegisterInteractionAdminServiceServer(srv, interactionAdminService)

	statsV1.RegisterStatsServiceServer(srv, statsService)
	aiV1.RegisterAiProviderServiceServer(srv, aiProviderService)
	aiV1.RegisterAiContentServiceServer(srv, aiContentService)
	aiV1.RegisterAiChatServiceServer(srv, aiChatService)
	aiV1.RegisterAiConversationServiceServer(srv, aiConversationService)
	aiV1.RegisterAiMessageServiceServer(srv, aiMessageService)
	aiV1.RegisterAiKnowledgeBaseServiceServer(srv, aiKnowledgeService)
	aiV1.RegisterAiUsageLogServiceServer(srv, aiUsageLogService)
	aiV1.RegisterAiQueryServiceServer(srv, aiQueryService)

	contentV1.RegisterPostServiceServer(srv, postService)
	contentV1.RegisterCategoryServiceServer(srv, categoryService)
	contentV1.RegisterTagServiceServer(srv, tagService)
	contentV1.RegisterPageServiceServer(srv, pageService)

	siteV1.RegisterSiteSettingServiceServer(srv, siteSettingService)
	contentV1.RegisterContentModelServiceServer(srv, contentModelService)

	siteV1.RegisterSiteServiceServer(srv, siteService)
	siteV1.RegisterNavigationServiceServer(srv, navigationService)
	siteV1.RegisterNavigationItemServiceServer(srv, navigationItemService)

	mediaV1.RegisterMediaAssetServiceServer(srv, mediaAssetService)

	flowV1.RegisterFlowRuleServiceServer(srv, flowService)

	socialV1.RegisterSocialServiceServer(srv, socialService)
	webhookV1.RegisterWebhookServiceServer(srv, webhookService)
	contentV1.RegisterFormSubmissionServiceServer(srv, formSubmissionService)
	contentV1.RegisterRedirectServiceServer(srv, redirectService)
	contentV1.RegisterExperimentServiceServer(srv, experimentService)
	contentV1.RegisterEditLockServiceServer(srv, editLockService)
	contentV1.RegisterCollabDocStateServiceServer(srv, collabDocStateService)
	notifyV1.RegisterNotificationServiceServer(srv, notificationService)
	notifyV1.RegisterNotificationChannelServiceServer(srv, notificationChannelService)
	notifyV1.RegisterNotificationRuleServiceServer(srv, notificationRuleService)
	notifyV1.RegisterNotificationTemplateServiceServer(srv, notificationTemplateService)
	notifyV1.RegisterNotificationPreferenceServiceServer(srv, notificationPreferenceService)

	// register:route ── 新模块路由在此行后注册(make register 工具锚点,勿删)

	return srv, nil
}
