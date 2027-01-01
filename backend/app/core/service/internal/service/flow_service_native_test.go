package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	flowV1 "go-wind-cms/api/gen/go/flow/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestFlowServiceNativeSqlite_CRUDAndPlaceholders(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	flowRepo := data.NewFlowRepo(bctx, entClient)
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	pageRepo := data.NewPageRepo(bctx, entClient, data.NewPageTranslationRepo(bctx, entClient), data.NewSectionRepo(bctx, entClient, data.NewSectionTranslationRepo(bctx, entClient)))
	svc := NewFlowService(bctx, flowRepo, postRepo, pageRepo, nil, nil)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := svc.Create(ctx, &flowV1.CreateFlowRuleRequest{
		Data: &flowV1.FlowRule{
			Name:         trans.Ptr("Notify on publish"),
			TriggerEvent: trans.Ptr("post.published"),
			Actions:      trans.Ptr(`[{"type":"notification","title":"Published","content":"Post {{entity_id}}","target_user_ids":[1]}]`),
			Enabled:      trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	ruleID := created.GetId()
	require.NotZero(t, ruleID)

	got, err := svc.Get(ctx, &flowV1.GetFlowRuleRequest{Id: ruleID})
	require.NoError(t, err)
	require.Equal(t, "Notify on publish", got.GetName())

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	// Placeholder expansion
	expanded := svc.expandPlaceholders("Event={{event}} Entity={{entity_id}} Title={{title}}", got, &task.FlowExecutePayload{
		Event:    "post.published",
		EntityID: 42,
		Snapshot: map[string]string{"title": "Hello"},
	})
	require.Contains(t, expanded, "post.published")
	require.Contains(t, expanded, "42")
	require.Contains(t, expanded, "Hello")

	// Update
	_, err = svc.Update(ctx, &flowV1.UpdateFlowRuleRequest{
		Id: ruleID,
		Data: &flowV1.FlowRule{
			Name:         trans.Ptr("Notify on publish v2"),
			TriggerEvent: trans.Ptr("post.published"),
			Actions:      trans.Ptr(`[{"type":"notification","title":"Published v2","content":"Post {{entity_id}}","target_user_ids":[1]}]`),
			Enabled:      trans.Ptr(false),
		},
	})
	require.NoError(t, err)

	// Invalid actions rejected
	_, err = svc.Create(ctx, &flowV1.CreateFlowRuleRequest{
		Data: &flowV1.FlowRule{
			Name:         trans.Ptr("Bad rule"),
			TriggerEvent: trans.Ptr("post.published"),
			Actions:      trans.Ptr(`not-json`),
			Enabled:      trans.Ptr(true),
		},
	})
	require.Error(t, err)

	// Delete
	_, err = svc.Delete(ctx, &flowV1.DeleteFlowRuleRequest{Id: ruleID})
	require.NoError(t, err)
}
