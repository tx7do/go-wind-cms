package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestAiAgentService_Phase44GuardsAndCRUD(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	appRepo := data.NewAiAgentAppRepo(bctx, entClient)
	runRepo := data.NewAiAgentRunRepo(bctx, entClient)
	svc := NewAiAgentService(bctx, appRepo, runRepo, nil, nil, nil, nil)

	// Nil / 0 id guards
	_, err := svc.Get(ctx, nil)
	require.Error(t, err)
	_, err = svc.Create(ctx, nil)
	require.Error(t, err)
	_, err = svc.Update(ctx, nil)
	require.Error(t, err)
	_, err = svc.Update(ctx, &aiV1.UpdateAiAgentAppRequest{Data: &aiV1.AiAgentApp{}})
	require.Error(t, err)
	_, err = svc.Delete(ctx, nil)
	require.Error(t, err)
	_, err = svc.GetRun(ctx, nil)
	require.Error(t, err)
	_, err = svc.Run(ctx, nil)
	require.Error(t, err)
	_, err = svc.ApproveRun(ctx, nil)
	require.Error(t, err)

	// Invalid graph rejected
	_, err = svc.Create(ctx, &aiV1.CreateAiAgentAppRequest{
		Data: &aiV1.AiAgentApp{
			Name:  trans.Ptr("BadGraph"),
			Graph: trans.Ptr(`{"nodes":[],"edges":[]}`),
		},
	})
	require.Error(t, err)

	// Create valid minimal graph, Get, Update, ListRuns, Delete
	validGraph := `{"nodes":[{"id":"s","type":"start","data":{"inputs":[{"name":"q","type":"string"}]}},{"id":"e","type":"end","data":{"outputs":{"ans":"{{s.q}}"}}}],"edges":[{"source":"s","target":"e"}]}`
	created, err := svc.Create(ctx, &aiV1.CreateAiAgentAppRequest{
		Data: &aiV1.AiAgentApp{
			Name:    trans.Ptr("Agent44"),
			Graph:   trans.Ptr(validGraph),
			Enabled: trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	id := created.GetId()

	got, err := svc.Get(ctx, &aiV1.GetAiAgentAppRequest{Id: id})
	require.NoError(t, err)
	require.Equal(t, "Agent44", got.GetName())

	_, err = svc.Update(ctx, &aiV1.UpdateAiAgentAppRequest{
		Id: id,
		Data: &aiV1.AiAgentApp{
			Name:  trans.Ptr("Agent44-v2"),
			Graph: trans.Ptr(validGraph),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	runs, err := svc.ListRuns(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(0), runs.GetTotal())

	// ApproveRun on missing run
	_, err = svc.ApproveRun(ctx, &aiV1.ApproveAgentRunRequest{RunId: 999999})
	require.Error(t, err)

	// Run happy path
	runResp, err := svc.Run(ctx, &aiV1.RunAiAgentAppRequest{
		Id:    id,
		Input: map[string]string{"q": "hello"},
	})
	require.NoError(t, err)
	require.NotZero(t, runResp.GetId())

	gotRun, err := svc.GetRun(ctx, &aiV1.GetAiAgentRunRequest{Id: runResp.GetId()})
	require.NoError(t, err)
	require.Equal(t, runResp.GetId(), gotRun.GetId())

	_, err = svc.Delete(ctx, &aiV1.DeleteAiAgentAppRequest{Id: id})
	require.NoError(t, err)
}
