package service

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestTaskService_Phase50AllEnqueueMethods(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	repo := data.NewTaskRepo(bctx, entClient)

	// 1. nil scheduler paths
	nilSvc := NewTaskService(bctx, repo, nil, nil, nil, nil)
	require.Error(t, nilSvc.EnqueueSearchReindex(nil))
	require.NoError(t, nilSvc.EnqueueSearchReindex(&task.SearchReindexPayload{Entity: "post", ID: 1, Op: "index"}))
	require.NoError(t, nilSvc.EnqueueAiPostIndex(nil))
	require.NoError(t, nilSvc.EnqueueAiPostIndex(&task.AiPostIndexPayload{PostID: 1, Op: "index"}))
	require.NoError(t, nilSvc.EnqueueNotifyEmail(nil))
	require.NoError(t, nilSvc.EnqueueNotifyEmail(&task.NotifyEmailPayload{UserID: 1}))
	require.NoError(t, nilSvc.EnqueueFlowExecute(nil))
	require.NoError(t, nilSvc.EnqueueFlowExecute(&task.FlowExecutePayload{Event: "post.published", EntityID: 1}))
	require.NoError(t, nilSvc.EnqueueFlowResume(nil, time.Second))
	require.NoError(t, nilSvc.EnqueueFlowResume(&task.FlowExecutePayload{RuleID: 1}, time.Second))
	require.NoError(t, nilSvc.EnqueueWebhookFanout(nil))
	require.NoError(t, nilSvc.EnqueueWebhookFanout(&task.WebhookFanoutPayload{Event: "post.published", EntityID: 1}))
	require.NoError(t, nilSvc.EnqueueWebhookDeliver(nil))
	require.NoError(t, nilSvc.EnqueueWebhookDeliver(&task.WebhookDeliverPayload{WebhookID: 1, Event: "post.published"}))
	require.NoError(t, nilSvc.EnqueueAiDocReindex(1))
	require.Error(t, nilSvc.EnqueueSocialDistributionPublish(nil, time.Time{}))
	require.Error(t, nilSvc.EnqueueSocialDistributionPublish(&task.SocialDistributionPublishPayload{DistributionID: 1}, time.Time{}))
	require.Error(t, nilSvc.EnqueuePostPublish(nil, time.Time{}))
	require.Error(t, nilSvc.EnqueuePostPublish(&task.PostPublishPayload{PostID: 1}, time.Time{}))

	// 2. with fake scheduler
	sched := &fakeTaskScheduler{}
	svc := NewTaskService(bctx, repo, nil, nil, nil, nil)
	svc.taskScheduler = sched
	require.NoError(t, svc.EnqueueSearchReindex(&task.SearchReindexPayload{Entity: "post", ID: 1, Op: "index"}))
	require.NoError(t, svc.EnqueueAiPostIndex(&task.AiPostIndexPayload{PostID: 1, Op: "index"}))
	require.NoError(t, svc.EnqueueNotifyEmail(&task.NotifyEmailPayload{UserID: 1}))
	require.NoError(t, svc.EnqueueFlowExecute(&task.FlowExecutePayload{Event: "post.published", EntityID: 1}))
	require.NoError(t, svc.EnqueueFlowResume(&task.FlowExecutePayload{RuleID: 1}, 2*time.Second))
	require.NoError(t, svc.EnqueueWebhookFanout(&task.WebhookFanoutPayload{Event: "post.published", EntityID: 1}))
	require.NoError(t, svc.EnqueueWebhookDeliver(&task.WebhookDeliverPayload{WebhookID: 1, Event: "post.published"}))
	require.NoError(t, svc.EnqueueAiDocReindex(1))
	require.NoError(t, svc.EnqueueSocialDistributionPublish(&task.SocialDistributionPublishPayload{DistributionID: 1}, time.Now().Add(time.Minute)))
	require.NoError(t, svc.EnqueuePostPublish(&task.PostPublishPayload{PostID: 1}, time.Now().Add(time.Minute)))
	require.Len(t, sched.tasks, 10)
}
