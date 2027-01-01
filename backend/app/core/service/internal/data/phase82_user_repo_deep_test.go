package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestUserRepoDeep_Phase82(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	urRepo := NewUserRoleRepo(bctx, entClient)
	uouRepo := NewUserOrgUnitRepo(bctx, entClient)
	upRepo := NewUserPositionRepo(bctx, entClient)
	mRepo := NewMembershipRepo(bctx, entClient, NewMembershipRoleRepo(bctx, entClient), NewMembershipPositionRepo(bctx, entClient), NewMembershipOrgUnitRepo(bctx, entClient))
	repo := NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)

	// Seed user, role, orgUnit, position
	u, err := repo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("u82"),
			Nickname: trans.Ptr("User 82"),
			TenantId: trans.Ptr(int64(0)),
			Status:   identityV1.User_NORMAL.Enum(),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, u)

	roleEnt, err := entClient.Client().Role.Create().SetName("R82").SetCode("r82").Save(ctx)
	require.NoError(t, err)
	ouEnt, err := entClient.Client().OrgUnit.Create().SetName("OU82").Save(ctx)
	require.NoError(t, err)
	posEnt, err := entClient.Client().Position.Create().SetName("P82").SetCode("p82").SetOrgUnitID(ouEnt.ID).Save(ctx)
	require.NoError(t, err)

	// Assign relations via UserRepo wrappers (both single and batch)
	require.NoError(t, repo.AssignUserRole(ctx, &permissionV1.UserRole{UserId: trans.Ptr(u.GetId()), RoleId: trans.Ptr(roleEnt.ID)}))
	require.NoError(t, repo.AssignUserOrgUnit(ctx, &identityV1.UserOrgUnit{UserId: trans.Ptr(u.GetId()), OrgUnitId: trans.Ptr(ouEnt.ID)}))
	require.NoError(t, repo.AssignUserPosition(ctx, &identityV1.UserPosition{UserId: trans.Ptr(u.GetId()), PositionId: trans.Ptr(posEnt.ID)}))

	require.NoError(t, repo.AssignUserRoles(ctx, u.GetId(), []*permissionV1.UserRole{{UserId: trans.Ptr(u.GetId()), RoleId: trans.Ptr(roleEnt.ID)}}))
	require.NoError(t, repo.AssignUserOrgUnits(ctx, u.GetId(), []*identityV1.UserOrgUnit{{UserId: trans.Ptr(u.GetId()), OrgUnitId: trans.Ptr(ouEnt.ID)}}))
	require.NoError(t, repo.AssignUserPositions(ctx, u.GetId(), []*identityV1.UserPosition{{UserId: trans.Ptr(u.GetId()), PositionId: trans.Ptr(posEnt.ID)}}))

	// Query relation IDs both directions
	rIDs, err := repo.ListRoleIDsByUserID(ctx, u.GetId())
	require.NoError(t, err)
	require.Contains(t, rIDs, roleEnt.ID)
	oIDs, err := repo.ListOrgUnitIDsByUserID(ctx, u.GetId())
	require.NoError(t, err)
	require.Contains(t, oIDs, ouEnt.ID)
	pIDs, err := repo.ListPositionIDsByUserID(ctx, u.GetId())
	require.NoError(t, err)
	require.Contains(t, pIDs, posEnt.ID)

	uByR, err := repo.ListUserIDsByRoleIDs(ctx, []int64{roleEnt.ID}, false)
	require.NoError(t, err)
	require.Contains(t, uByR, u.GetId())
	uByO, err := repo.ListUserIDsByOrgUnitIDs(ctx, []int64{ouEnt.ID}, false)
	require.NoError(t, err)
	require.Contains(t, uByO, u.GetId())
	uByP, err := repo.ListUserIDsByPositionIDs(ctx, []int64{posEnt.ID}, false)
	require.NoError(t, err)
	require.Contains(t, uByP, u.GetId())

	// BeginTx / FinishTx
	tx, err := repo.BeginTx(ctx)
	require.NoError(t, err)
	repo.FinishTx(tx, nil)

	// List with query filter & without
	lst, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
		FilteringType: &paginationV1.PagingRequest_Query{
			Query: `{"role_ids":[0]}`,
		},
	})
	require.NoError(t, err)
	_ = lst
	lst2, err := repo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.NotEmpty(t, lst2.GetItems())

	// ListUsersByIds & UserExists
	byIds, err := repo.ListUsersByIds(ctx, []int64{u.GetId()})
	require.NoError(t, err)
	require.Len(t, byIds, 1)
	ex, err := repo.UserExists(ctx, &identityV1.UserExistsRequest{QueryBy: &identityV1.UserExistsRequest_Username{Username: "u82"}})
	require.NoError(t, err)
	require.True(t, ex.GetExist())

	// Update & Delete (exercises removeUserRelations)
	err = repo.Update(ctx, &identityV1.UpdateUserRequest{
		Id:         u.GetId(),
		Data:       &identityV1.User{Nickname: trans.Ptr("User 82 Upd")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname"}},
	})
	require.NoError(t, err)
	require.NoError(t, repo.Delete(ctx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: u.GetId()}}))
}
