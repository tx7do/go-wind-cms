package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestMenuApiTenantAndNavigationServicesNativeSqlite(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. MenuService
	menuRepo := data.NewMenuRepo(bctx, entClient)
	menuSvc := NewMenuService(bctx, menuRepo)
	_, err := menuSvc.Create(ctx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Name:   trans.Ptr("Dashboard"),
			Path:   trans.Ptr("/dashboard"),
			Type:   permissionV1.Menu_MENU.Enum(),
			Status: permissionV1.Menu_ON.Enum(),
		},
	})
	require.NoError(t, err)

	mList, err := menuSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(20))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, mList.GetTotal(), int64(1))
	menuID := mList.GetItems()[0].GetId()

	_, err = menuSvc.Get(ctx, &permissionV1.GetMenuRequest{QueryBy: &permissionV1.GetMenuRequest_Id{Id: menuID}})
	require.NoError(t, err)

	_, err = menuSvc.Update(ctx, &permissionV1.UpdateMenuRequest{
		Id:         menuID,
		Data:       &permissionV1.Menu{Name: trans.Ptr("Dashboard v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = menuSvc.Delete(ctx, &permissionV1.DeleteMenuRequest{QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: menuID}})
	require.NoError(t, err)

	// 2. ApiService
	apiRepo := data.NewApiRepo(bctx, entClient)
	apiSvc := NewApiService(bctx, apiRepo)
	_, err = apiSvc.Create(ctx, &permissionV1.CreateApiRequest{
		Data: &permissionV1.Api{
			Operation: trans.Ptr("PostService.List"),
			Path:      trans.Ptr("/admin/v1/posts"),
			Method:    trans.Ptr("GET"),
			Module:    trans.Ptr("content"),
			Scope:     permissionV1.Api_ADMIN.Enum(),
			Status:    permissionV1.Api_ON.Enum(),
		},
	})
	require.NoError(t, err)

	aList, err := apiSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(20))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, aList.GetTotal(), int64(1))
	apiID := aList.GetItems()[0].GetId()

	_, err = apiSvc.Get(ctx, &permissionV1.GetApiRequest{QueryBy: &permissionV1.GetApiRequest_Id{Id: apiID}})
	require.NoError(t, err)

	_, err = apiSvc.Update(ctx, &permissionV1.UpdateApiRequest{
		Id:         apiID,
		Data:       &permissionV1.Api{Description: trans.Ptr("List posts")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"description"}},
	})
	require.NoError(t, err)

	// Note: GetWalkRouteData is implemented in the admin BFF layer, not core.

	_, err = apiSvc.Delete(ctx, &permissionV1.DeleteApiRequest{QueryBy: &permissionV1.DeleteApiRequest_Id{Id: apiID}})
	require.NoError(t, err)

	// 3. TenantService
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uouRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	mRepo := data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), rpRepo)
	roleRepo := data.NewRoleRepo(bctx, entClient, rpRepo, permRepo, data.NewRoleMetadataRepo(bctx, entClient), urRepo)
	cfgRepo := data.NewConfigRepoForTest(entClient)
	credRepo := data.NewUserCredentialRepo(bctx, entClient, password.NewBCryptCrypto(), cfgRepo)
	tenantRepo := data.NewTenantRepo(bctx, entClient)
	tenantSvc := NewTenantService(bctx, tenantRepo, userRepo, credRepo, roleRepo)

	tCreated, err := tenantSvc.Create(ctx, &identityV1.CreateTenantRequest{
		Data: &identityV1.Tenant{
			Name:   trans.Ptr("Acme"),
			Code:   trans.Ptr("acme"),
			Status: identityV1.Tenant_ON.Enum(),
		},
	})
	require.NoError(t, err)
	tid := tCreated.GetId()

	_, err = tenantSvc.Get(ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Id{Id: tid}})
	require.NoError(t, err)

	tList, err := tenantSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, tList.GetTotal(), int64(1))

	_, err = tenantSvc.Update(ctx, &identityV1.UpdateTenantRequest{
		Id:         tid,
		Data:       &identityV1.Tenant{Name: trans.Ptr("Acme Corp")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = tenantSvc.Delete(ctx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: tid}})
	require.NoError(t, err)

	// 4. NavigationService
	navRepo := data.NewNavigationRepo(bctx, entClient, data.NewNavigationItemRepo(bctx, entClient))
	navSvc := NewNavigationService(bctx, navRepo)

	nCreated, err := navSvc.Create(ctx, &siteV1.CreateNavigationRequest{
		Data: &siteV1.Navigation{Name: trans.Ptr("Header"), Locale: trans.Ptr("zh-CN"), IsActive: trans.Ptr(true)},
	})
	require.NoError(t, err)
	nid := nCreated.GetId()

	_, err = navSvc.Get(ctx, &siteV1.GetNavigationRequest{QueryBy: &siteV1.GetNavigationRequest_Id{Id: nid}})
	require.NoError(t, err)

	nList, err := navSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), nList.GetTotal())

	_, err = navSvc.Update(ctx, &siteV1.UpdateNavigationRequest{
		Id:         nid,
		Data:       &siteV1.Navigation{Name: trans.Ptr("Header v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = navSvc.Delete(ctx, &siteV1.DeleteNavigationRequest{QueryBy: &siteV1.DeleteNavigationRequest_Id{Id: nid}})
	require.NoError(t, err)
}
