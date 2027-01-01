package server

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-cms/app/admin/service/internal/service"
)

func TestAdminNewRestServer_Phase170(t *testing.T) {
	nilBctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	call := func(bctx *bootstrap.Context) interface{} {
		return NewRestServer(bctx, nil, nil,
			&service.UserService{}, &service.UserProfileService{}, &service.MFAService{}, &service.BackupService{}, &service.SearchSynonymService{}, &service.ReviewLogService{}, &service.RoleService{}, &service.TenantService{}, &service.OrgUnitService{}, &service.PositionService{},
			&service.MenuService{}, &service.ApiService{}, &service.PermissionGroupService{}, &service.PermissionService{},
			&service.AdminPortalService{}, &service.PreviewService{}, &service.TaskService{},
			&service.AuthenticationService{}, &service.LoginPolicyService{},
			&service.DictTypeService{}, &service.DictEntryService{}, &service.LanguageService{},
			&service.FileService{}, &service.FileTransferService{},
			&service.TranslatorService{},
			&service.InternalMessageService{}, &service.InternalMessageCategoryService{}, &service.InternalMessageRecipientService{},
			&service.ApiAuditLogService{}, &service.DataAccessAuditLogService{}, &service.LoginAuditLogService{}, &service.PolicyEvaluationLogService{}, &service.OperationAuditLogService{}, &service.PermissionAuditLogService{},
			&service.CommentService{}, &service.InteractionAdminService{}, &service.StatsService{},
			&service.AiProviderService{}, &service.AiContentService{}, &service.AiChatService{}, &service.AiConversationService{}, &service.AiMessageService{}, &service.AiKnowledgeService{}, &service.AiUsageLogService{}, &service.AiQueryService{}, &service.AuditExportService{},
			&service.PostService{}, &service.CategoryService{}, &service.TagService{}, &service.ContentModelService{}, &service.ComponentDefinitionService{}, &service.PageService{},
			&service.SiteService{}, &service.SiteSettingService{}, &service.NavigationService{}, &service.NavigationItemService{},
			&service.MediaAssetService{}, &service.SocialService{}, &service.WebhookService{}, &service.FormSubmissionService{}, &service.RedirectService{}, &service.ExperimentService{}, &service.EditLockService{},
			&service.FlowRuleService{},
			&service.NotificationService{}, &service.MonitorAlertService{}, &service.OnlineSessionService{}, &service.AccessKeyService{}, &service.TenantQuotaService{}, &service.ConfigService{}, &service.AiAgentService{}, &service.ServerMonitorService{}, &service.RedisCacheMonitorService{}, &service.NotificationChannelService{}, &service.NotificationRuleService{}, &service.NotificationTemplateService{}, &service.NotificationPreferenceService{},
		)
	}
	require.Nil(t, call(nilBctx))

	restBctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{
		Server: &conf.Server{
			Rest: &conf.Server_REST{Addr: "127.0.0.1:0"},
		},
	}, log.DefaultLogger)
	require.NotNil(t, call(restBctx))
}
