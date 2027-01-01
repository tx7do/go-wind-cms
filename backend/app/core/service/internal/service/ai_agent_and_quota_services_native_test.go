package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestAiAgentServiceNativeSqlite_CRUDAndRun(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	appRepo := data.NewAiAgentAppRepo(bctx, entClient)
	runRepo := data.NewAiAgentRunRepo(bctx, entClient)
	provRepo := data.NewAiProviderRepo(bctx, entClient)
	usageRepo := data.NewAiUsageLogRepo(bctx, entClient)
	svc := NewAiAgentService(bctx, appRepo, runRepo, provRepo, nil, usageRepo, nil)

	const validGraph = `{"nodes":[{"id":"n1","type":"start","data":{"inputs":[{"name":"q","type":"string"}]}},{"id":"n2","type":"end","data":{"output":"hello {{n1.q}}"}}],"edges":[{"source":"n1","target":"n2"}]}`

	created, err := svc.Create(ctx, &aiV1.CreateAiAgentAppRequest{
		Data: &aiV1.AiAgentApp{
			Name:        trans.Ptr("Echo Agent"),
			Description: trans.Ptr("Simple echo graph"),
			Graph:       trans.Ptr(validGraph),
			Enabled:     trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	appID := created.GetId()
	require.NotZero(t, appID)

	got, err := svc.Get(ctx, &aiV1.GetAiAgentAppRequest{Id: appID})
	require.NoError(t, err)
	require.Equal(t, "Echo Agent", got.GetName())

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	// Execute minimal start->end graph!
	runResp, err := svc.Run(ctx, &aiV1.RunAiAgentAppRequest{
		Id:    appID,
		Input: map[string]string{"q": "world"},
	})
	require.NoError(t, err)
	runID := runResp.GetId()
	require.NotZero(t, runID)

	runs, err := svc.ListRuns(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, runs.GetTotal(), int64(1))

	gotRun, err := svc.GetRun(ctx, &aiV1.GetAiAgentRunRequest{Id: runID})
	require.NoError(t, err)
	require.Equal(t, runID, gotRun.GetId())

	// Invalid graph rejected
	_, err = svc.Create(ctx, &aiV1.CreateAiAgentAppRequest{
		Data: &aiV1.AiAgentApp{Name: trans.Ptr("Bad"), Graph: trans.Ptr(`{}`)},
	})
	require.Error(t, err)

	_, err = svc.Update(ctx, &aiV1.UpdateAiAgentAppRequest{
		Id:         appID,
		Data:       &aiV1.AiAgentApp{Description: trans.Ptr("Echo v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"description"}},
	})
	require.NoError(t, err)

	_, err = svc.Delete(ctx, &aiV1.DeleteAiAgentAppRequest{Id: appID})
	require.NoError(t, err)
}

func TestTenantQuotaServiceNativeSqlite_CRUD(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	qRepo := data.NewTenantQuotaRepo(bctx, entClient)
	pRepo := data.NewQuotaPlanRepo(bctx, entClient)
	svc := NewTenantQuotaService(bctx, qRepo, pRepo)

	_, err := svc.Create(ctx, &identityV1.CreateTenantQuotaRequest{
		Data: &identityV1.TenantQuota{
			TenantId:   trans.Ptr(int64(1)),
			QuotaType:  identityV1.TenantQuota_USER_LIMIT.Enum(),
			QuotaValue: trans.Ptr(uint64(10)),
		},
	})
	require.NoError(t, err)

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())
	id := listResp.GetItems()[0].GetId()

	got, err := svc.Get(ctx, &identityV1.GetTenantQuotaRequest{QueryBy: &identityV1.GetTenantQuotaRequest_Id{Id: id}})
	require.NoError(t, err)
	require.Equal(t, uint64(10), got.GetQuotaValue())

	_, err = svc.Update(ctx, &identityV1.UpdateTenantQuotaRequest{
		Id:         id,
		Data:       &identityV1.TenantQuota{QuotaValue: trans.Ptr(uint64(50))},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"quota_value"}},
	})
	require.NoError(t, err)

	_, err = svc.Delete(ctx, &identityV1.DeleteTenantQuotaRequest{Id: id})
	require.NoError(t, err)
}
