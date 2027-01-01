package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestTenantQuotaService_PlansAndLimits_WaveJ(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	qRepo := data.NewTenantQuotaRepo(bctx, entClient)
	qpRepo := data.NewQuotaPlanRepo(bctx, entClient)
	svc := NewTenantQuotaService(bctx, qRepo, qpRepo)

	// QuotaPlan CRUD
	plan, err := svc.CreateQuotaPlan(ctx, &identityV1.CreateQuotaPlanRequest{
		Data: &identityV1.QuotaPlan{
			Name:        "Starter Plan",
			Description: trans.Ptr("Basic starter quotas"),
			Items: []*identityV1.QuotaPlanItem{
				{
					QuotaType: identityV1.TenantQuota_USER_LIMIT,
					Limit:     10,
				},
			},
		},
	})
	require.NoError(t, err)
	planID := plan.GetId()
	require.NotZero(t, planID)

	plans, err := svc.ListQuotaPlans(ctx, &identityV1.ListQuotaPlansRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, plans.GetItems())

	// Create tenant quota & list to retrieve ID
	_, err = svc.Create(ctx, &identityV1.CreateTenantQuotaRequest{
		Data: &identityV1.TenantQuota{
			TenantId:   trans.Ptr(int64(99)),
			QuotaType:  identityV1.TenantQuota_STORAGE.Enum(),
			QuotaValue: trans.Ptr(uint64(100)),
		},
	})
	require.NoError(t, err)

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.NotEmpty(t, listResp.GetItems())
	var qID int64
	for _, it := range listResp.GetItems() {
		if it.GetTenantId() == 99 {
			qID = it.GetId()
			break
		}
	}
	require.NotZero(t, qID)

	// Under limit -> ok
	_, err = svc.CheckQuota(ctx, &identityV1.CheckQuotaRequest{
		TenantId:   99,
		QuotaType:  identityV1.TenantQuota_STORAGE,
		Additional: trans.Ptr(uint64(50)),
	})
	require.NoError(t, err)

	// Over limit -> error!
	_, err = svc.CheckQuota(ctx, &identityV1.CheckQuotaRequest{
		TenantId:   99,
		QuotaType:  identityV1.TenantQuota_STORAGE,
		Additional: trans.Ptr(uint64(200)),
	})
	require.Error(t, err)

	// Get / Update / Delete tenant quota
	_, err = svc.Get(ctx, &identityV1.GetTenantQuotaRequest{QueryBy: &identityV1.GetTenantQuotaRequest_Id{Id: qID}})
	require.NoError(t, err)
	_, err = svc.Update(ctx, &identityV1.UpdateTenantQuotaRequest{
		Id:         qID,
		Data:       &identityV1.TenantQuota{QuotaValue: trans.Ptr(uint64(500))},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"quota_value"}},
	})
	require.NoError(t, err)
	_, err = svc.Delete(ctx, &identityV1.DeleteTenantQuotaRequest{Id: qID})
	require.NoError(t, err)

	_, err = svc.DeleteQuotaPlan(ctx, &identityV1.DeleteQuotaPlanRequest{Id: planID})
	require.NoError(t, err)
}
