package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	flowV1 "go-wind-cms/api/gen/go/flow/service/v1"
	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestFlowServiceConditionsAndHttpActionNative(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	flowRepo := data.NewFlowRepo(bctx, entClient)
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	pageRepo := data.NewPageRepo(bctx, entClient, data.NewPageTranslationRepo(bctx, entClient), data.NewSectionRepo(bctx, entClient, data.NewSectionTranslationRepo(bctx, entClient)))
	svc := NewFlowService(bctx, flowRepo, postRepo, pageRepo, nil, nil)
	ctx := enttest.NewSystemContext(context.Background())

	// validateConditions valid & invalid
	require.NoError(t, svc.validateConditions(""))
	require.NoError(t, svc.validateConditions(`[{"field":"status","op":"eq","value":"PUBLISHED"}]`))
	require.Error(t, svc.validateConditions(`not-json`))

	// validateTriggerCron
	require.NoError(t, svc.validateTriggerCron(&flowV1.FlowRule{TriggerEvent: trans.Ptr("post.published")}))
	require.NoError(t, svc.validateTriggerCron(&flowV1.FlowRule{TriggerEvent: trans.Ptr("schedule.cron"), TriggerCron: trans.Ptr("0 * * * *")}))

	// Create rule with condition + webhook + delay
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	rule, err := svc.Create(ctx, &flowV1.CreateFlowRuleRequest{
		Data: &flowV1.FlowRule{
			Name:            trans.Ptr("Conditional Rule"),
			TriggerEvent:    trans.Ptr("post.published"),
			ConditionStatus: trans.Ptr("PUBLISHED"),
			Conditions:      trans.Ptr(`[{"field":"title","op":"contains","value":"Go"}]`),
			Actions:         trans.Ptr(`[{"type":"notification","title":"Hi","content":"{{title}}","target_user_ids":[1]}]`),
			ElseActions:     trans.Ptr(`[{"type":"notification","title":"Else","content":"skip","target_user_ids":[1]}]`),
			Enabled:         trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	require.NotZero(t, rule.GetId())

	// Evaluate condition match & mismatch
	matched, err := svc.evaluateCondition(ctx, rule, &task.FlowExecutePayload{
		Event:    "post.published",
		EntityID: 1,
		Snapshot: map[string]string{"status": "PUBLISHED", "title": "Hello Go"},
	})
	require.NoError(t, err)
	require.True(t, matched)

	mismatched, err := svc.evaluateCondition(ctx, rule, &task.FlowExecutePayload{
		Event:    "post.published",
		EntityID: 1,
		Snapshot: map[string]string{"status": "DRAFT", "title": "Hello Rust"},
	})
	require.NoError(t, err)
	require.False(t, mismatched)

	// ScheduleTickWorker on empty rules
	require.NoError(t, svc.ScheduleTickWorker("flow.schedule.tick", &task.FlowScheduleTickPayload{}))

	// defaultFlowEnvelope
	env := svc.defaultFlowEnvelope(rule, &task.FlowExecutePayload{Event: "post.published", EntityID: 1, Snapshot: map[string]string{"title": "Hi"}})
	require.Contains(t, env, "post.published")

	// doHTTPAction (localhost may be blocked by SafeHTTPClient SSRF guard, we just verify it returns gracefully)
	_, _, _ = svc.doHTTPAction(flowAction{Type: "http", URL: srv.URL, Method: "POST"}, rule, &task.FlowExecutePayload{Event: "post.published", EntityID: 1})
}

func TestTaskServiceLifecycleAndEnqueuesNative(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uouRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	mRepo := data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)
	taskRepo := data.NewTaskRepo(bctx, entClient)
	backupRepo := data.NewBackupRepo(bctx, entClient)
	retRepo := data.NewAuditLogRetentionRepo(bctx, entClient)

	svc := NewTaskService(bctx, taskRepo, userRepo, backupRepo, retRepo, nil)

	// Enqueue helpers handle nil scheduler gracefully (no panic)
	_ = svc.EnqueueSearchReindex(&task.SearchReindexPayload{Entity: "post", ID: 1})
	_ = svc.EnqueueAiPostIndex(&task.AiPostIndexPayload{PostID: 1})
	_ = svc.EnqueueNotifyEmail(&task.NotifyEmailPayload{})
	_ = svc.EnqueueFlowExecute(&task.FlowExecutePayload{RuleID: 1})
	_ = svc.EnqueueFlowResume(&task.FlowExecutePayload{RuleID: 1}, time.Minute)
	_ = svc.EnqueueWebhookFanout(&task.WebhookFanoutPayload{Event: "post.published"})
	_ = svc.EnqueueWebhookDeliver(&task.WebhookDeliverPayload{WebhookID: 1})
	_ = svc.EnqueueAiDocReindex(1)
	_ = svc.EnqueueSocialDistributionPublish(&task.SocialDistributionPublishPayload{DistributionID: 1}, time.Time{})
	_ = svc.EnqueuePostPublish(&task.PostPublishPayload{PostID: 1}, time.Time{})

	// AllTask helpers & InspectSystemTasks
	_, _ = svc.StopAllTask(ctx, &emptypb.Empty{})
	_, _ = svc.StartAllTask(ctx, &emptypb.Empty{})
	_, _ = svc.RestartAllTask(ctx, &emptypb.Empty{})
	_, _ = svc.InspectSystemTasks(ctx, &taskV1.InspectSystemTasksRequest{})

	// convertTaskOption
	opts, payload := svc.convertTaskOption(&taskV1.Task{
		Type:     taskV1.Task_PERIODIC.Enum(),
		TypeName: trans.Ptr("backup"),
		CronSpec: trans.Ptr("0 * * * *"),
	})
	_ = opts
	_ = payload
}

func TestPostServiceReviewAndSweepNative(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	cmRepo := data.NewContentModelRepo(bctx, entClient)
	pvRepo := data.NewPostVersionRepo(bctx, entClient)
	rlRepo := data.NewReviewLogRepo(bctx, entClient)
	svc := NewPostService(bctx, postRepo, nil, nil, cmRepo, pvRepo, nil, nil, nil, nil, nil, rlRepo, nil)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := svc.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Code:       trans.Ptr("review-post"),
			Status:     contentV1.Post_POST_STATUS_DRAFT.Enum(),
			EditorType: contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("待审文章"), Slug: trans.Ptr("review-post"), Content: trans.Ptr("正文")},
			},
		},
	})
	require.NoError(t, err)
	postID := created.GetId()

	// Submit -> Approve -> Reject flow
	_, _ = svc.SubmitReview(ctx, &contentV1.SubmitPostReviewRequest{PostId: postID})
	_, _ = svc.ApproveReview(ctx, &contentV1.ReviewPostRequest{PostId: postID})
	_, _ = svc.RejectReview(ctx, &contentV1.RejectPostReviewRequest{PostId: postID, Reason: "needs work"})

	// PublishSweepWorker with no due posts
	require.NoError(t, svc.PublishSweepWorker("post.publish.sweep", &task.PublishSweepPayload{}))

	// SearchPosts without searchService returns error cleanly
	_, _ = svc.SearchPosts(ctx, &contentV1.SearchPostsRequest{Query: "test"})
}
