package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestRoleAndPermissionReposDeep_Phase134(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	sysCtx := enttest.NewSystemContext(context.Background())

	paRepo := NewPermissionApiRepo(bctx, entClient)
	pmRepo := NewPermissionMenuRepo(bctx, entClient)
	rpRepo := NewRolePermissionRepo(bctx, entClient)
	pRepo := NewPermissionRepo(bctx, entClient, paRepo, pmRepo, rpRepo)
	rmRepo := NewRoleMetadataRepo(bctx, entClient)
	urRepo := NewUserRoleRepo(bctx, entClient)
	rRepo := NewRoleRepo(bctx, entClient, rpRepo, pRepo, rmRepo, urRepo)

	// PermissionRepo guards & helpers
	_, err := pRepo.List(sysCtx, nil, nil)
	require.Error(t, err)
	require.Error(t, pRepo.Create(sysCtx, nil))
	require.Error(t, pRepo.Update(sysCtx, nil))
	require.Error(t, pRepo.Delete(sysCtx, nil))

	codes, err := pRepo.GetPermissionCodesByIDs(sysCtx, nil)
	require.NoError(t, err)
	require.Empty(t, codes)
	codes, err = pRepo.ListPermissionCodesByIds(sysCtx, nil)
	require.NoError(t, err)
	require.Empty(t, codes)

	require.NoError(t, pRepo.Create(sysCtx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Name:   trans.Ptr("Perm 134"),
			Code:   trans.Ptr("perm:134"),
			Status: permissionV1.Permission_ON.Enum(),
		},
	}))

	cnt, err := pRepo.Count(sysCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt.GetCount(), int64(1))

	pList, err := pRepo.List(sysCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))}, nil)
	require.NoError(t, err)
	require.NotEmpty(t, pList.GetItems())
	pid := pList.GetItems()[0].GetId()

	ex, err := pRepo.IsExist(sysCtx, pid)
	require.NoError(t, err)
	require.True(t, ex)

	codes, err = pRepo.GetPermissionCodesByIDs(sysCtx, []int64{pid})
	require.NoError(t, err)
	require.Contains(t, codes, "perm:134")
	codes, err = pRepo.ListPermissionCodesByIds(sysCtx, []int64{pid})
	require.NoError(t, err)
	require.Contains(t, codes, "perm:134")

	require.NoError(t, pRepo.Update(sysCtx, &permissionV1.UpdatePermissionRequest{
		Id:         pid,
		Data:       &permissionV1.Permission{Name: trans.Ptr("Perm 134 U")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))

	// UpdateForSync + AssignSyncBindings
	require.NoError(t, pRepo.UpdateForSync(sysCtx, pid, &permissionV1.Permission{
		Name: trans.Ptr("Perm 134 Sync"),
		Code: trans.Ptr("perm:134"),
	}))
	require.NoError(t, pRepo.AssignSyncBindings(sysCtx, pid, []int64{1}, []int64{2}))

	// RoleRepo
	_, err = rRepo.Count(sysCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = rRepo.Create(sysCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:        trans.Ptr("Role 134"),
			Code:        trans.Ptr("role:134"),
			TenantId:    trans.Ptr(int64(5)),
			Status:      permissionV1.Role_ON.Enum(),
			Permissions: []int64{pid},
		},
	})
	require.NoError(t, err)
	_, err = rRepo.GetTenantRoleByCode(sysCtx, 0, "role:134")
	require.Error(t, err)
	rGot, err := rRepo.GetTenantRoleByCode(sysCtx, 5, "role:134")
	require.NoError(t, err)
	require.NotNil(t, rGot)
	exR, err := rRepo.IsExist(sysCtx, rGot.GetId())
	require.NoError(t, err)
	require.True(t, exR)
	_, err = rRepo.Get(sysCtx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Id{Id: rGot.GetId()}})
	require.NoError(t, err)
	require.NoError(t, rRepo.Update(sysCtx, &permissionV1.UpdateRoleRequest{
		Id:         rGot.GetId(),
		Data:       &permissionV1.Role{Name: trans.Ptr("Role 134 U")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))
	require.NoError(t, rRepo.Delete(sysCtx, &permissionV1.DeleteRoleRequest{QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: rGot.GetId()}}))

	// DeleteByIDs / CleanPermissionsByCodes / Truncate
	require.NoError(t, pRepo.DeleteByIDs(sysCtx, []int64{pid}))
	require.NoError(t, pRepo.CleanPermissionsByCodes(sysCtx, []string{"perm:134"}))
	require.NoError(t, pRepo.Truncate(sysCtx))
}
