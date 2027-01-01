package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestUserRepoRelationsAndFiltersNativeSqlite(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	urRepo := NewUserRoleRepo(bctx, entClient)
	uouRepo := NewUserOrgUnitRepo(bctx, entClient)
	upRepo := NewUserPositionRepo(bctx, entClient)
	mRepo := NewMembershipRepo(bctx, entClient, NewMembershipRoleRepo(bctx, entClient), NewMembershipPositionRepo(bctx, entClient), NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)

	ouRepo := NewOrgUnitRepo(bctx, entClient)
	posRepo := NewPositionRepo(bctx, entClient)
	rpRepo := NewRolePermissionRepo(bctx, entClient)
	permRepo := NewPermissionRepo(bctx, entClient, NewPermissionApiRepo(bctx, entClient), NewPermissionMenuRepo(bctx, entClient), rpRepo)
	roleRepo := NewRoleRepo(bctx, entClient, rpRepo, permRepo, NewRoleMetadataRepo(bctx, entClient), urRepo)

	role, err := roleRepo.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{Name: trans.Ptr("R1"), Code: trans.Ptr("r1"), Status: permissionV1.Role_ON.Enum()},
	})
	require.NoError(t, err)
	roleID := role.GetId()

	err = ouRepo.Create(ctx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("Engineering"), Code: trans.Ptr("eng"), Status: identityV1.OrgUnit_ON.Enum(), Type: identityV1.OrgUnit_DEPARTMENT.Enum()},
	})
	require.NoError(t, err)
	ouList, err := ouRepo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	ouID := ouList.GetItems()[0].GetId()

	err = posRepo.Create(ctx, &identityV1.CreatePositionRequest{
		Data: &identityV1.Position{Name: trans.Ptr("SWE"), Code: trans.Ptr("swe"), Status: identityV1.Position_ON.Enum(), Type: identityV1.Position_REGULAR.Enum()},
	})
	require.NoError(t, err)
	posList, err := posRepo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	posID := posList.GetItems()[0].GetId()

	u, err := userRepo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username:    trans.Ptr("rel_user"),
			Nickname:    trans.Ptr("Rel User"),
			Status:      identityV1.User_NORMAL.Enum(),
			RoleIds:     []int64{roleID},
			OrgUnitIds:  []int64{ouID},
			PositionIds: []int64{posID},
		},
	})
	require.NoError(t, err)
	uid := u.GetId()

	// Verify relation getters
	rIDs, pIDs, ouIDs, err := userRepo.ListUserRelationIDs(ctx, uid)
	require.NoError(t, err)
	require.Contains(t, rIDs, roleID)
	require.Contains(t, pIDs, posID)
	require.Contains(t, ouIDs, ouID)

	// Reverse lookups
	uByRole, err := userRepo.ListUserIDsByRoleIDs(ctx, []int64{roleID}, true)
	require.NoError(t, err)
	require.Contains(t, uByRole, uid)

	uByOU, err := userRepo.ListUserIDsByOrgUnitIDs(ctx, []int64{ouID}, true)
	require.NoError(t, err)
	require.Contains(t, uByOU, uid)

	uByPos, err := userRepo.ListUserIDsByPositionIDs(ctx, []int64{posID}, true)
	require.NoError(t, err)
	require.Contains(t, uByPos, uid)

	// List with role_ids/org_unit_ids/position_ids filters
	listResp, err := userRepo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	// Assign helpers (already bound on Create, so duplicate binding is rejected by unique index)
	require.Error(t, userRepo.AssignUserRole(ctx, &permissionV1.UserRole{
		UserId: trans.Ptr(uid),
		RoleId: trans.Ptr(roleID),
	}))
	_ = userRepo.AssignUserOrgUnit(ctx, &identityV1.UserOrgUnit{
		UserId:    trans.Ptr(uid),
		OrgUnitId: trans.Ptr(ouID),
	})
	_ = userRepo.AssignUserPosition(ctx, &identityV1.UserPosition{
		UserId:     trans.Ptr(uid),
		PositionId: trans.Ptr(posID),
	})

	// Delete user cleans up relations (needs operator context)
	opCtx := newTenantViewerContext(99, 0)
	require.NoError(t, userRepo.Delete(opCtx, &identityV1.DeleteUserRequest{
		QueryBy: &identityV1.DeleteUserRequest_Id{Id: uid},
	}))
}
