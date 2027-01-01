package server

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/app/core/service/internal/service"
)

func TestCoreServerHelpers_Phase168(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ms := NewGrpcMiddleware(bctx, nil)
	require.Len(t, ms, 3)

	// nil server config -> returns nil
	require.Nil(t, NewAsynqServer(bctx, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil))

	srv, err := NewGrpcServer(bctx, ms,
		nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil,
		nil, nil, nil,
		nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil,
		nil, nil, nil,
		nil,
		nil, nil,
		nil, nil, nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil,
		nil,
		nil, nil, nil, nil,
		nil,
		nil, nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil,
	)
	require.NoError(t, err)
	require.Nil(t, srv)

	// Valid gRPC config registers all services in memory without binding network port
	grpcBctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{
		Server: &conf.Server{
			Grpc: &conf.Server_GRPC{
				Addr: "127.0.0.1:0",
			},
		},
	}, log.DefaultLogger)
	srv, err = NewGrpcServer(grpcBctx, ms,
		&service.AuthenticationService{}, &service.MFAService{}, &service.BackupArchiveService{}, &service.SearchSynonymService{}, &service.ReviewLogService{}, &service.LoginPolicyService{}, &service.UserCredentialService{},
		&service.TaskService{}, &service.MonitorAlertService{}, &service.OnlineSessionService{}, &service.AccessKeyService{}, &service.TenantQuotaService{}, &service.ConfigService{}, &service.AiAgentService{}, &service.ServerMonitorService{}, &service.RedisCacheMonitorService{},
		&service.FileService{},
		&service.DictTypeService{}, &service.DictEntryService{}, &service.LanguageService{},
		&service.TenantService{}, &service.UserService{}, &service.RoleService{}, &service.PositionService{}, &service.OrgUnitService{},
		&service.MenuService{}, &service.ApiService{}, &service.PermissionService{}, &service.PermissionGroupService{}, &service.PermissionAuditLogService{}, &service.PolicyEvaluationLogService{},
		&service.LoginAuditLogService{}, &service.ApiAuditLogService{}, &service.OperationAuditLogService{}, &service.DataAccessAuditLogService{},
		&service.InternalMessageService{}, &service.InternalMessageCategoryService{}, &service.InternalMessageRecipientService{},
		&service.CommentService{},
		&service.InteractionService{}, &service.InteractionAdminService{},
		&service.StatsService{}, &service.AiProviderService{}, &service.AiContentService{}, &service.AiChatService{}, &service.AiConversationService{}, &service.AiMessageService{}, &service.AiKnowledgeService{}, &service.AiUsageLogService{}, &service.AiQueryService{},
		&service.FlowService{}, &service.PostService{}, &service.CategoryService{}, &service.TagService{}, &service.PageService{},
		&service.ContentModelService{},
		&service.SiteService{}, &service.SiteSettingService{}, &service.NavigationService{}, &service.NavigationItemService{},
		&service.MediaAssetService{},
		&service.SocialService{}, &service.WebhookService{}, &service.FormSubmissionService{}, &service.RedirectService{}, &service.ExperimentService{}, &service.EditLockService{}, &service.CollabDocStateService{},
		&service.NotificationService{}, &service.NotificationChannelService{}, &service.NotificationRuleService{}, &service.NotificationTemplateService{}, &service.NotificationPreferenceService{},
	)
	require.NoError(t, err)
	require.NotNil(t, srv)

	// NewAsynqServer registers all task subscribers in memory without connecting to Redis
	asynqBctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{
		Server: &conf.Server{
			Asynq: &conf.Server_Asynq{
				RedisClientOpts: &conf.Server_Asynq_Uri{Uri: "redis://127.0.0.1:6379/0"},
			},
		},
	}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	taskSvc := service.NewTaskService(asynqBctx, data.NewTaskRepo(asynqBctx, entClient), nil, nil, nil, nil)
	asynqSrv := NewAsynqServer(asynqBctx,
		taskSvc,
		&service.SearchService{},
		&service.AiKnowledgeService{},
		&service.AiQueryService{},
		&service.AiContentService{},
		&service.SocialService{},
		&service.PostService{},
		&service.WebhookService{},
		&service.InternalMessageService{},
		&service.FlowService{},
		&service.NotificationService{},
		&service.MonitorAlertService{},
		&service.TenantQuotaService{},
		&service.ContentHealthService{},
	)
	require.NotNil(t, asynqSrv)
}
