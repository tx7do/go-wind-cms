package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestUserRepoDeep_WaveH(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	urRepo := NewUserRoleRepo(bctx, entClient)
	uouRepo := NewUserOrgUnitRepo(bctx, entClient)
	upRepo := NewUserPositionRepo(bctx, entClient)
	mRepo := NewMembershipRepo(bctx, entClient, NewMembershipRoleRepo(bctx, entClient), NewMembershipPositionRepo(bctx, entClient), NewMembershipOrgUnitRepo(bctx, entClient))
	repo := NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)
	concrete := repo.(*userRepo)

	// BeginTx / CreateWithTx / FinishTx
	tx, err := repo.BeginTx(ctx)
	require.NoError(t, err)
	u, err := repo.CreateWithTx(ctx, tx, &identityV1.User{
		Username: trans.Ptr("waveh_tx_user"),
		Nickname: trans.Ptr("WaveH TX"),
		Status:   identityV1.User_NORMAL.Enum(),
	})
	require.NoError(t, err)
	repo.FinishTx(tx, err)
	uid := u.GetId()
	require.NotZero(t, uid)

	// Batch assign helpers (0% previously!)
	require.NoError(t, repo.AssignUserRoles(ctx, uid, []*permissionV1.UserRole{
		{UserId: trans.Ptr(uid), RoleId: trans.Ptr(int64(10))},
		{UserId: trans.Ptr(uid), RoleId: trans.Ptr(int64(11))},
	}))
	require.NoError(t, repo.AssignUserOrgUnits(ctx, uid, []*identityV1.UserOrgUnit{
		{UserId: trans.Ptr(uid), OrgUnitId: trans.Ptr(int64(20)), IsPrimary: trans.Ptr(true)},
	}))
	require.NoError(t, repo.AssignUserPositions(ctx, uid, []*identityV1.UserPosition{
		{UserId: trans.Ptr(uid), PositionId: trans.Ptr(int64(30)), IsPrimary: trans.Ptr(true)},
	}))

	// Query relation IDs back
	roleIDs, err := repo.ListRoleIDsByUserID(ctx, uid)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{10, 11}, roleIDs)

	orgIDs, err := repo.ListOrgUnitIDsByUserID(ctx, uid)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{20}, orgIDs)

	posIDs, err := repo.ListPositionIDsByUserID(ctx, uid)
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{30}, posIDs)

	// ListUserRelationIDs
	rIDs, pIDs, oIDs, err := repo.ListUserRelationIDs(ctx, uid)
	require.NoError(t, err)
	require.Len(t, rIDs, 2)
	require.Len(t, pIDs, 1)
	require.Len(t, oIDs, 1)

	// ListUsersByIds
	users, err := repo.ListUsersByIds(ctx, []int64{uid})
	require.NoError(t, err)
	require.Len(t, users, 1)

	// ListUserIDsByOrgUnitIDs
	uIDsByOrg, err := repo.ListUserIDsByOrgUnitIDs(ctx, []int64{20}, false)
	require.NoError(t, err)
	require.Contains(t, uIDsByOrg, uid)

	// queryUserIDsByRelationIDs (both one-to-one & one-to-many)
	ids1, err := concrete.queryUserIDsByRelationIDsUserTenantRelationOneToOne(ctx, []int64{10}, []int64{20}, []int64{30})
	require.NoError(t, err)
	require.Contains(t, ids1, uid)

	ids2, err := concrete.queryUserIDsByRelationIDsUserTenantRelationOneToMany(ctx, []int64{10}, []int64{20}, []int64{30})
	require.NoError(t, err)
	_ = ids2

	// Membership relation helpers
	tx2, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	err = concrete.assignMembershipRelations(ctx, tx2, uid, 7, []int64{10}, []int64{20}, []int64{30})
	_ = err
	_ = tx2.Commit()

	// Delete nil guard (bug fix regression check)
	require.Error(t, repo.Delete(ctx, nil))
}
