package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	flowV1 "go-wind-cms/api/gen/go/flow/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/aiagentrun"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
	"go-wind-cms/pkg/task"
)

func TestAgentFlowPostDeep_Phase83(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))

	// 1. AiAgentService ApproveRun (reject + approve resume)
	appRepo := data.NewAiAgentAppRepo(bctx, entClient)
	runRepo := data.NewAiAgentRunRepo(bctx, entClient)
	agentSvc := NewAiAgentService(bctx, appRepo, runRepo, nil, nil, nil, nil)

	graphJSON := `{
		"nodes": [
			{"id":"s","type":"start"},
			{"id":"a","type":"approval"},
			{"id":"e","type":"end","data":{"output":"{{a.note}}"}}
		],
		"edges": [
			{"id":"e1","source":"s","target":"a"},
			{"id":"e2","source":"a","target":"e"}
		]
	}`
	appEnt, err := entClient.Client().AiAgentApp.Create().
		SetName("ApprovalApp83").
		SetTenantID(0).
		SetGraph(graphJSON).
		Save(ctx)
	require.NoError(t, err)

	// Rejected run
	runRej, err := entClient.Client().AiAgentRun.Create().
		SetAppID(appEnt.ID).
		SetTenantID(0).
		SetStatus(aiagentrun.StatusWaitingApproval).
		SetTrace("[]").
		SetResumeState(`{"vars":{"s":{}},"nextNodeId":"a"}`).
		Save(ctx)
	require.NoError(t, err)
	rejResp, err := agentSvc.ApproveRun(uCtx, &aiV1.ApproveAgentRunRequest{
		RunId:    runRej.ID,
		Approved: false,
		Note:     "nope",
	})
	require.NoError(t, err)
	require.NotNil(t, rejResp)

	// Approved run -> exercises ResumeAgentGraphFrom
	runOk, err := entClient.Client().AiAgentRun.Create().
		SetAppID(appEnt.ID).
		SetTenantID(0).
		SetStatus(aiagentrun.StatusWaitingApproval).
		SetTrace("[]").
		SetResumeState(`{"vars":{"s":{}},"nextNodeId":"a"}`).
		Save(ctx)
	require.NoError(t, err)
	okResp, err := agentSvc.ApproveRun(uCtx, &aiV1.ApproveAgentRunRequest{
		RunId:    runOk.ID,
		Approved: true,
		Note:     "lgtm",
	})
	require.NoError(t, err)
	require.NotNil(t, okResp)

	// 2. FlowService executeChain (main + else + notification + invalid JSON)
	flowRepo := data.NewFlowRepo(bctx, entClient)
	flowSvc := NewFlowService(bctx, flowRepo, nil, nil, nil, nil)
	flowSvc.executeChain(ctx, &flowV1.FlowRule{
		Id:      trans.Ptr(int64(1)),
		Actions: trans.Ptr(`[{"type":"notification","title":"Hi","content":"Body"},{"type":"webhook","url":""},{"type":"http","url":""}]`),
	}, &task.FlowExecutePayload{Event: "post.published", EntityID: 1}, flowChainMain)
	flowSvc.executeChain(ctx, &flowV1.FlowRule{
		Id:          trans.Ptr(int64(2)),
		ElseActions: trans.Ptr(`[{"type":"notification","title":"Else","content":"Body"}]`),
	}, &task.FlowExecutePayload{Event: "post.published", EntityID: 1}, flowChainElse)
	flowSvc.executeChain(ctx, &flowV1.FlowRule{
		Id:          trans.Ptr(int64(3)),
		ElseActions: trans.Ptr(""),
	}, &task.FlowExecutePayload{}, flowChainElse)
	require.NoError(t, flowSvc.ScheduleTickWorker("flow.schedule.tick", &task.FlowScheduleTickPayload{}))

	// 3. PostService RejectReview & SearchPosts guard
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	verRepo := data.NewPostVersionRepo(bctx, entClient)
	postSvc := NewPostService(bctx, postRepo, nil, nil, nil, verRepo, nil, nil, nil, nil, nil, nil, nil)
	p, err := postSvc.Create(uCtx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Status: contentV1.Post_POST_STATUS_DRAFT.Enum(),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Post 83"), Slug: trans.Ptr("post-83")},
			},
		},
	})
	require.NoError(t, err)
	_, err = postSvc.SubmitReview(uCtx, &contentV1.SubmitPostReviewRequest{PostId: p.GetId()})
	require.NoError(t, err)
	_, err = postSvc.RejectReview(uCtx, &contentV1.RejectPostReviewRequest{PostId: p.GetId(), Reason: "fix typo"})
	require.NoError(t, err)
	_, _ = postSvc.SearchPosts(uCtx, &contentV1.SearchPostsRequest{Query: "post"})
	postSvc.notifyReviewResult(uCtx, p, false, "fix typo")
	postSvc.dispatchNotificationFanout(uCtx, notifyV1.EventType_POST_PUBLISHED, 0, "Post 83", "Body 83")
}
