package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestRoleAndPermissionRepoNativeSqlite(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	paRepo := NewPermissionApiRepo(bctx, entClient)
	pmRepo := NewPermissionMenuRepo(bctx, entClient)
	rpRepo := NewRolePermissionRepo(bctx, entClient)
	permRepo := NewPermissionRepo(bctx, entClient, paRepo, pmRepo, rpRepo)
	rmRepo := NewRoleMetadataRepo(bctx, entClient)
	urRepo := NewUserRoleRepo(bctx, entClient)
	roleRepo := NewRoleRepo(bctx, entClient, rpRepo, permRepo, rmRepo, urRepo)

	// Permission CRUD
	err := permRepo.Create(ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Name:   trans.Ptr("Post Read"),
			Code:   trans.Ptr("post:read"),
			Status: permissionV1.Permission_ON.Enum(),
		},
	})
	require.NoError(t, err)

	pCnt, err := permRepo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), pCnt.GetCount())

	pList, err := permRepo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	}, nil)
	require.NoError(t, err)
	require.Equal(t, int64(1), pList.GetTotal())
	permID := pList.GetItems()[0].GetId()

	pCodes, err := permRepo.GetPermissionCodesByIDs(ctx, []int64{permID})
	require.NoError(t, err)
	require.Equal(t, []string{"post:read"}, pCodes)

	pIDs, err := permRepo.GetPermissionIDsByCodes(ctx, []string{"post:read"})
	require.NoError(t, err)
	require.Equal(t, []int64{permID}, pIDs)

	// Role CRUD
	createdRole, err := roleRepo.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:        trans.Ptr("Editor"),
			Code:        trans.Ptr("editor"),
			Status:      permissionV1.Role_ON.Enum(),
			Permissions: []int64{permID},
		},
	})
	require.NoError(t, err)
	roleID := createdRole.GetId()
	require.NotZero(t, roleID)

	exists, err := roleRepo.IsExist(ctx, roleID)
	require.NoError(t, err)
	require.True(t, exists)

	rCnt, err := roleRepo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, 1, rCnt)

	gotRole, err := roleRepo.Get(ctx, &permissionV1.GetRoleRequest{
		QueryBy: &permissionV1.GetRoleRequest_Id{Id: roleID},
	})
	require.NoError(t, err)
	require.Equal(t, "editor", gotRole.GetCode())

	rList, err := roleRepo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), rList.GetTotal())

	codes, err := roleRepo.ListRoleCodesByIds(ctx, []int64{roleID})
	require.NoError(t, err)
	require.Equal(t, []string{"editor"}, codes)

	// ListRolesByRoleCodes / ListRoleIDsByRoleCodes / ListPermissionIDsByRoleCodes require tenant scope (tid>0).
	tenantCtx := newTenantViewerContext(1, 1)
	_, err = roleRepo.ListRolesByRoleCodes(tenantCtx, []string{"editor"})
	require.NoError(t, err)

	byIDs, err := roleRepo.ListRolesByRoleIds(ctx, []int64{roleID})
	require.NoError(t, err)
	require.Len(t, byIDs, 1)

	_, err = roleRepo.ListRoleIDsByRoleCodes(tenantCtx, []string{"editor"})
	require.NoError(t, err)

	_, err = roleRepo.ListPermissionIDsByRoleIDs(ctx, []int64{roleID})
	require.NoError(t, err)
	_, err = roleRepo.ListPermissionIDsByRoleCodes(tenantCtx, []string{"editor"})
	require.NoError(t, err)
	_, err = roleRepo.GetRolePermissionApiIDs(ctx, roleID)
	require.NoError(t, err)
	_, err = roleRepo.GetRolePermissionMenuIDs(ctx, roleID)
	require.NoError(t, err)
	_, err = roleRepo.GetRolesPermissionMenuIDs(ctx, []int64{roleID})
	require.NoError(t, err)

	canAssign, err := roleRepo.CanAssignRole(ctx, roleID)
	require.NoError(t, err)
	_ = canAssign

	err = roleRepo.Update(ctx, &permissionV1.UpdateRoleRequest{
		Id:         roleID,
		Data:       &permissionV1.Role{Name: trans.Ptr("Senior Editor")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	err = roleRepo.Delete(ctx, &permissionV1.DeleteRoleRequest{
		QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: roleID},
	})
	require.NoError(t, err)
}

func TestNavigationRepoNativeSqlite_CRUD(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())
	itemRepo := NewNavigationItemRepo(bctx, entClient)
	repo := NewNavigationRepo(bctx, entClient, itemRepo)

	created, err := repo.Create(ctx, &siteV1.CreateNavigationRequest{
		Data: &siteV1.Navigation{
			Name:   trans.Ptr("Main Menu"),
			Locale: trans.Ptr("zh-CN"),
			IsActive: trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	id := created.GetId()
	require.NotZero(t, id)

	exists, err := repo.IsExist(ctx, id)
	require.NoError(t, err)
	require.True(t, exists)

	got, err := repo.Get(ctx, &siteV1.GetNavigationRequest{
		QueryBy: &siteV1.GetNavigationRequest_Id{Id: id},
	})
	require.NoError(t, err)
	require.Equal(t, "Main Menu", got.GetName())

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	_, err = repo.Update(ctx, &siteV1.UpdateNavigationRequest{
		Id:         id,
		Data:       &siteV1.Navigation{Name: trans.Ptr("Main Menu v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	err = repo.Delete(ctx, &siteV1.DeleteNavigationRequest{
		QueryBy: &siteV1.DeleteNavigationRequest_Id{Id: id},
	})
	require.NoError(t, err)
}
