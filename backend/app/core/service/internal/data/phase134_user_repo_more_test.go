package data

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestUserRepoMore_Phase134(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	sysCtx := enttest.NewSystemContext(context.Background())

	urRepo := NewUserRoleRepo(bctx, entClient)
	uoRepo := NewUserOrgUnitRepo(bctx, entClient)
	upRepo := NewUserPositionRepo(bctx, entClient)
	memRepo := NewMembershipRepo(bctx, entClient, NewMembershipRoleRepo(bctx, entClient), NewMembershipPositionRepo(bctx, entClient), NewMembershipOrgUnitRepo(bctx, entClient))
	uRepo := NewUserRepo(bctx, entClient, urRepo, uoRepo, upRepo, memRepo).(*userRepo)

	// FinishTx with nil & with error (rollback)
	uRepo.FinishTx(nil, nil)
	tx, err := uRepo.BeginTx(sysCtx)
	require.NoError(t, err)
	uRepo.FinishTx(tx, errors.New("rollback me"))

	// Delete missing user & nil
	require.Error(t, uRepo.Delete(sysCtx, nil))
	require.Error(t, uRepo.Delete(sysCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: 99999}}))

	// Create user in tenant 5 and test Delete by username (platform blocked, tenant succeeds)
	u1, err := uRepo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username:    trans.Ptr("deluser134"),
			TenantId:    trans.Ptr(int64(5)),
			RoleIds:     []int64{1},
			OrgUnitIds:  []int64{2},
			PositionIds: []int64{3},
		},
	})
	require.NoError(t, err)
	require.Error(t, uRepo.Delete(sysCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Username{Username: "deluser134"}}))

	tCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(1, 5, 0, "", identityV1.DataScope_ALL))

	// removeMembershipRelations directly (create membership row first so clean paths execute)
	_, err = entClient.Client().Membership.Create().SetUserID(u1.GetId()).SetTenantID(5).Save(tCtx)
	require.NoError(t, err)
	tx2, err := uRepo.BeginTx(tCtx)
	require.NoError(t, err)
	require.NoError(t, uRepo.removeMembershipRelations(tCtx, tx2, u1.GetId()))
	uRepo.FinishTx(tx2, nil)

	require.NoError(t, uRepo.Delete(tCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Username{Username: "deluser134"}}))

	// Create user & delete by id
	u2, err := uRepo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username:    trans.Ptr("delbyid134"),
			RoleIds:     []int64{4},
			OrgUnitIds:  []int64{5},
			PositionIds: []int64{6},
		},
	})
	require.NoError(t, err)

	// Relation getters
	_, err = uRepo.ListRoleIDsByUserID(sysCtx, u2.GetId())
	require.NoError(t, err)
	_, err = uRepo.ListPositionIDsByUserID(sysCtx, u2.GetId())
	require.NoError(t, err)
	_, err = uRepo.ListOrgUnitIDsByUserID(sysCtx, u2.GetId())
	require.NoError(t, err)

	// Relation assign wrappers
	require.NoError(t, uRepo.AssignUserRoles(sysCtx, u2.GetId(), []*permissionV1.UserRole{{UserId: trans.Ptr(u2.GetId()), RoleId: trans.Ptr(int64(7))}}))
	require.NoError(t, uRepo.AssignUserOrgUnit(sysCtx, &identityV1.UserOrgUnit{UserId: trans.Ptr(u2.GetId()), OrgUnitId: trans.Ptr(int64(8))}))
	require.NoError(t, uRepo.AssignUserOrgUnits(sysCtx, u2.GetId(), []*identityV1.UserOrgUnit{{UserId: trans.Ptr(u2.GetId()), OrgUnitId: trans.Ptr(int64(8))}}))
	require.NoError(t, uRepo.AssignUserPositions(sysCtx, u2.GetId(), []*identityV1.UserPosition{{UserId: trans.Ptr(u2.GetId()), PositionId: trans.Ptr(int64(9))}}))

	// UserExists by email / username / id
	_, err = uRepo.UserExists(sysCtx, &identityV1.UserExistsRequest{QueryBy: &identityV1.UserExistsRequest_Id{Id: u2.GetId()}})
	require.NoError(t, err)
	_, err = uRepo.UserExists(sysCtx, &identityV1.UserExistsRequest{QueryBy: &identityV1.UserExistsRequest_Username{Username: "delbyid134"}})
	require.NoError(t, err)

	require.NoError(t, uRepo.Delete(sysCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: u2.GetId()}}))
}
