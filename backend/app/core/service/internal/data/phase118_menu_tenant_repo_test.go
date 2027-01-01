package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/genproto/protobuf/field_mask"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestMenuAndTenantRepos_Phase118(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. MenuRepo
	mRepo := NewMenuRepo(bctx, entClient)
	_, err := mRepo.List(ctx, nil, false)
	require.Error(t, err)
	_, err = mRepo.Get(ctx, nil)
	require.Error(t, err)
	require.Error(t, mRepo.Create(ctx, nil))
	require.Error(t, mRepo.Update(ctx, nil))
	require.Error(t, mRepo.Delete(ctx, nil))

	// Update with AllowMissing -> creates
	require.NoError(t, mRepo.Update(ctx, &permissionV1.UpdateMenuRequest{
		Id:           1001,
		AllowMissing: trans.Ptr(true),
		Data: &permissionV1.Menu{
			Id:     trans.Ptr(int64(1001)),
			Name:   trans.Ptr("RootMenu118"),
			Path:   trans.Ptr("/root-118"),
			Type:   permissionV1.Menu_CATALOG.Enum(),
			Status: permissionV1.Menu_ON.Enum(),
			Meta:   &permissionV1.MenuMeta{Title: trans.Ptr("Root")},
		},
	}))
	require.NoError(t, mRepo.Create(ctx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Id:       trans.Ptr(int64(1002)),
			ParentId: trans.Ptr(int64(1001)),
			Name:     trans.Ptr("ChildMenu118"),
			Path:     trans.Ptr("/child-118"),
			Type:     permissionV1.Menu_MENU.Enum(),
			Status:   permissionV1.Menu_ON.Enum(),
		},
	}))
	cnt, err := mRepo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt, 2)

	listResp, err := mRepo.List(ctx, &paginationV1.PagingRequest{}, true)
	require.NoError(t, err)
	require.NotEmpty(t, listResp.GetItems())

	// buildMenuTree helper
	tree := mRepo.buildMenuTree([]*permissionV1.Menu{
		{Id: trans.Ptr(int64(1)), ParentId: trans.Ptr(int64(0))},
		{Id: trans.Ptr(int64(2)), ParentId: trans.Ptr(int64(1))},
	}, 0)
	require.Len(t, tree, 1)
	require.Len(t, tree[0].GetChildren(), 1)

	got, err := mRepo.Get(ctx, &permissionV1.GetMenuRequest{QueryBy: &permissionV1.GetMenuRequest_Id{Id: 1001}})
	require.NoError(t, err)
	require.Equal(t, "RootMenu118", got.GetName())

	// Update top-level fields (meta.* jsonb patch uses Postgres syntax; test direct update here)
	require.NoError(t, mRepo.Update(ctx, &permissionV1.UpdateMenuRequest{
		Id:         1001,
		Data:       &permissionV1.Menu{Name: trans.Ptr("RootMenu118U"), Path: trans.Ptr("/root-118-u")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"name", "path"}},
	}))

	// 2. TenantRepo
	tRepo := NewTenantRepo(bctx, entClient)
	_, err = tRepo.List(ctx, nil)
	require.Error(t, err)
	_, err = tRepo.Get(ctx, nil)
	require.Error(t, err)
	_, err = tRepo.Create(ctx, nil)
	require.Error(t, err)
	require.Error(t, tRepo.Update(ctx, nil))
	require.Error(t, tRepo.Delete(ctx, nil))
	require.Error(t, tRepo.Delete(ctx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: 99999}}))

	// GetTenantIdByDomain empty + miss
	tid, err := tRepo.GetTenantIdByDomain(ctx, "")
	require.NoError(t, err)
	require.Equal(t, int64(0), tid)
	tid, err = tRepo.GetTenantIdByDomain(ctx, "nope.local")
	require.NoError(t, err)
	require.Equal(t, int64(0), tid)

	// Update AllowMissing -> creates
	require.NoError(t, tRepo.Update(ctx, &identityV1.UpdateTenantRequest{
		Id:           2001,
		AllowMissing: trans.Ptr(true),
		Data: &identityV1.Tenant{
			Id:     trans.Ptr(int64(2001)),
			Name:   trans.Ptr("Tenant 118"),
			Code:   trans.Ptr("t-118"),
			Domain: trans.Ptr("t118.local"),
			Status: identityV1.Tenant_ON.Enum(),
		},
	}))

	// Get by id / code / name
	_, err = tRepo.Get(ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Id{Id: 2001}})
	require.NoError(t, err)
	_, err = tRepo.Get(ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Code{Code: "t-118"}})
	require.NoError(t, err)
	_, err = tRepo.Get(ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Name{Name: "Tenant 118"}})
	require.NoError(t, err)

	// GetTenantIdByDomain exact + host:port fallback
	tid, err = tRepo.GetTenantIdByDomain(ctx, "t118.local")
	require.NoError(t, err)
	require.Equal(t, int64(2001), tid)
	tid, err = tRepo.GetTenantIdByDomain(ctx, "t118.local:15001")
	require.NoError(t, err)
	require.Equal(t, int64(2001), tid)

	// TenantExists / Count / List / ListTenantsByIds
	ex, err := tRepo.TenantExists(ctx, &identityV1.TenantExistsRequest{Code: "t-118", Name: "Tenant 118"})
	require.NoError(t, err)
	require.True(t, ex.GetExist())
	tCnt, err := tRepo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, tCnt, 1)
	_, err = tRepo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	emptyByIDs, err := tRepo.ListTenantsByIds(ctx, nil)
	require.NoError(t, err)
	require.Empty(t, emptyByIDs)
	byIDs, err := tRepo.ListTenantsByIds(ctx, []int64{2001})
	require.NoError(t, err)
	require.Len(t, byIDs, 1)

	// Update + Delete
	require.NoError(t, tRepo.Update(ctx, &identityV1.UpdateTenantRequest{
		Id:         2001,
		Data:       &identityV1.Tenant{Name: trans.Ptr("Tenant 118 U")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"name"}},
	}))
	require.NoError(t, tRepo.Delete(ctx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: 2001}}))
}
