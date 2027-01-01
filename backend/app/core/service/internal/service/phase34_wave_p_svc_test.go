package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	flowV1 "go-wind-cms/api/gen/go/flow/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestFlowServiceWorkersAndActions_WaveP(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	hookSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(hookSrv.Close)

	flowRepo := data.NewFlowRepo(bctx, entClient)
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	svc := NewFlowService(bctx, flowRepo, postRepo, nil, nil, nil)

	// Create a flow rule with webhook action
	rule, err := flowRepo.Create(ctx, &flowV1.FlowRule{
		Name:         trans.Ptr("Hook on Publish"),
		TriggerEvent: trans.Ptr("post.published"),
		Enabled:      trans.Ptr(true),
		Actions:      trans.Ptr(`[{"type":"webhook","url":"` + hookSrv.URL + `"}]`),
	})
	require.NoError(t, err)

	// Create a post so enrichSnapshot has real data
	post, err := postRepo.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Code:       trans.Ptr("flow-post-p"),
			Status:     contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
			EditorType: contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("Flow Post")},
			},
		},
	})
	require.NoError(t, err)

	// entityStatus helper
	st, err := svc.entityStatus(ctx, "post.published", post.GetId())
	require.NoError(t, err)
	require.Equal(t, "POST_STATUS_PUBLISHED", st)
	stUnknown, _ := svc.entityStatus(ctx, "unknown.event", 1)
	require.Empty(t, stUnknown)

	// enrichSnapshot
	snap := svc.enrichSnapshot(ctx, "post.published", post.GetId(), map[string]string{"event": "post.published"})
	require.NotEmpty(t, snap)

	payload := &task.FlowExecutePayload{
		RuleID:   rule.GetId(),
		Event:    "post.published",
		EntityID: post.GetId(),
		Snapshot: snap,
	}

	// ExecuteWorker runs matching rule
	require.NoError(t, svc.ExecuteWorker("flow.execute", payload))

	// Direct action execution helpers
	svc.executeActions(ctx, rule, payload)
	svc.executeActionsJSON(ctx, rule, payload, rule.GetActions(), 0, "main")
	require.NoError(t, svc.executeScheduled(ctx, payload))

	// DispatchFlow with nil taskService is safe (no panic)
	svc.DispatchFlow(ctx, "post.published", post.GetId(), snap)
}

func TestNotificationServiceDeep_WaveP(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	ruleRepo := data.NewNotificationRuleRepo(bctx, entClient)
	tmplRepo := data.NewNotificationTemplateRepo(bctx, entClient)
	delivRepo := data.NewNotificationDeliveryRepo(bctx, entClient)
	svc := NewNotificationService(bctx, delivRepo, ruleRepo, tmplRepo, nil)

	// RegisterTaskEnqueuer
	svc.RegisterTaskEnqueuer(&fakeTaskScheduler{})

	// ListDelivery / GetDelivery
	dList, err := svc.ListDelivery(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.NotNil(t, dList)

	_, err = svc.GetDelivery(ctx, &notifyV1.GetNotificationDeliveryRequest{Id: 99999})
	require.Error(t, err)

	// AsyncDeliverySweep on empty DB
	require.NoError(t, svc.AsyncDeliverySweep("notification.delivery.sweep", nil))
}
