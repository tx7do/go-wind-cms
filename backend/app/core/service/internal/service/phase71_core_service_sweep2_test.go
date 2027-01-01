package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
	"go-wind-cms/pkg/task"
)

func TestCoreServiceSweep2_Phase71(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))

	// 1. audit_retention.go
	tSvc := &TaskService{log: bctx.NewLoggerHelper("task-test")}
	require.Error(t, tSvc.AsyncAuditRetentionSweep("audit.retention.sweep", nil))
	t.Setenv(auditLogRetentionEnv, "0")
	tSvc.auditLogRetentionRepo = data.NewAuditLogRetentionRepo(bctx, entClient)
	require.NoError(t, tSvc.AsyncAuditRetentionSweep("audit.retention.sweep", nil))
	require.Equal(t, 365, parseAuditLogRetentionDays(""))
	require.Equal(t, 365, parseAuditLogRetentionDays("invalid"))
	require.Equal(t, 180, parseAuditLogRetentionDays(" 180 "))

	// 2. content_health_service.go
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	chSvc := NewContentHealthService(bctx, postRepo)
	chSvc.RegisterInternalMessages(nil)
	require.NoError(t, chSvc.AsyncContentHealthSweep("content.health.sweep", nil))

	// 3. ai_chat_service.go
	convRepo := data.NewAiConversationRepo(bctx, entClient)
	msgRepo := data.NewAiMessageRepo(bctx, entClient)
	provRepo := data.NewAiProviderRepo(bctx, entClient)
	usageRepo := data.NewAiUsageLogRepo(bctx, entClient)
	kbRepo := data.NewAiKnowledgeRepo(bctx, entClient)
	chatSvc := NewAiChatService(bctx, convRepo, msgRepo, provRepo, usageRepo, kbRepo, entClient)
	_, err := chatSvc.resolveProvider(ctx, 0)
	require.Error(t, err)
	_, _ = chatSvc.resolveConversation(uCtx, 0, 0, 1, &ent.AiProvider{ID: 1}, "hello")
	_, _ = chatSvc.resolveConversation(uCtx, 999999, 0, 1, &ent.AiProvider{ID: 1}, "hello")
	_ = aiV1.AiProvider{}

	// 4. notification_fanout.go
	ns := NewNotificationService(bctx, data.NewNotificationDeliveryRepo(bctx, entClient), data.NewNotificationRuleRepo(bctx, entClient), data.NewNotificationTemplateRepo(bctx, entClient), nil)
	ns.RegisterInternalMessages(nil)
	ns.EnqueueContentEventFanout(ctx, notifyV1.EventType_POST_PUBLISHED, 0, "t", "c", 1)
	require.Error(t, ns.AsyncNotificationFanout(ctx, "notification.fanout", nil))
	require.Error(t, ns.AsyncNotificationFanout(ctx, "notification.fanout", &task.NotificationFanoutTaskData{EventType: "UNKNOWN_EVENT"}))
	require.NoError(t, ns.AsyncNotificationFanout(ctx, "notification.fanout", &task.NotificationFanoutTaskData{EventType: notifyV1.EventType_POST_PUBLISHED.String(), TenantID: 0}))
	ns.DispatchToSubscribersLocalized(ctx, notifyV1.EventType_POST_PUBLISHED, 1, nil)
	ns.DispatchToSubscribersLocalized(ctx, notifyV1.EventType_POST_PUBLISHED, 1, func(string) (string, string) { return "T", "C" })
	require.Contains(t, audienceSummary(&notifyV1.NotificationRule{Channel: notifyV1.Channel_INTERNAL.Enum(), UserIds: []int64{1}}), "1 users")
	require.Contains(t, audienceSummary(&notifyV1.NotificationRule{Channel: notifyV1.Channel_EMAIL.Enum(), Emails: []string{"a@example.com"}}), "1 emails")
	require.Contains(t, audienceSummary(&notifyV1.NotificationRule{Channel: notifyV1.Channel_SMS.Enum(), Phones: []string{"138"}}), "1 phones")
	require.NotEmpty(t, audienceSummary(&notifyV1.NotificationRule{Channel: notifyV1.Channel_WEBHOOK.Enum(), WebhookUrl: trans.Ptr("https://example.com/hook")}))
	require.Equal(t, "-", audienceSummary(&notifyV1.NotificationRule{}))

	// 5. api_service.go
	apiSvc := NewApiService(bctx, data.NewApiRepo(bctx, entClient))
	cnt, err := apiSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotNil(t, cnt)
	_, err = apiSvc.SyncApis(ctx, &permissionV1.SyncApisRequest{Apis: []*permissionV1.Api{{Path: trans.Ptr("/sync-71"), Method: trans.Ptr("GET"), Operation: trans.Ptr("Sync71")}}})
	require.NoError(t, err)

	// 6. navigation_item_service.go
	niSvc := NewNavigationItemService(bctx, data.NewNavigationItemRepo(bctx, entClient))
	_, _ = niSvc.Create(uCtx, &siteV1.CreateNavigationItemRequest{Data: &siteV1.NavigationItem{Title: trans.Ptr("nav71")}})
	_, _ = niSvc.Update(uCtx, &siteV1.UpdateNavigationItemRequest{Id: 999999, Data: &siteV1.NavigationItem{Title: trans.Ptr("nav71-u")}})

	// 7. form_submission_service.go
	fsSvc := NewFormSubmissionService(bctx, data.NewFormSubmissionRepo(bctx, entClient), nil)
	_, err = fsSvc.Submit(ctx, &contentV1.SubmitFormSubmissionRequest{})
	require.Error(t, err)
}
