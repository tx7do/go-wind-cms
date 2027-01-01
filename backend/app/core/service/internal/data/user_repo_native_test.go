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

func newNativeUserRepo(t *testing.T) (UserRepo, *MembershipRepo) {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	urRepo := NewUserRoleRepo(bctx, entClient)
	uouRepo := NewUserOrgUnitRepo(bctx, entClient)
	upRepo := NewUserPositionRepo(bctx, entClient)
	mRepo := NewMembershipRepo(bctx, entClient, NewMembershipRoleRepo(bctx, entClient), NewMembershipPositionRepo(bctx, entClient), NewMembershipOrgUnitRepo(bctx, entClient))
	return NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo), mRepo
}

func TestUserRepoNativeSqlite_FullCRUDAndRelations(t *testing.T) {
	repo, _ := newNativeUserRepo(t)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("alice_native"),
			Nickname: trans.Ptr("Alice"),
			Email:    trans.Ptr("alice@example.com"),
			Status:   identityV1.User_NORMAL.Enum(),
			Gender:   identityV1.User_FEMALE.Enum(),
		},
	})
	require.NoError(t, err)
	uid := created.GetId()
	require.NotZero(t, uid)

	// Exists
	ex, err := repo.UserExists(ctx, &identityV1.UserExistsRequest{
		QueryBy: &identityV1.UserExistsRequest_Username{Username: "alice_native"},
	})
	require.NoError(t, err)
	require.True(t, ex.GetExist())

	ex2, err := repo.UserExists(ctx, &identityV1.UserExistsRequest{
		QueryBy: &identityV1.UserExistsRequest_Username{Username: "nobody_here"},
	})
	require.NoError(t, err)
	require.False(t, ex2.GetExist())

	// Get by ID & username
	got, err := repo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{Id: uid},
	})
	require.NoError(t, err)
	require.Equal(t, "alice_native", got.GetUsername())

	// Get by username requires tenant scope (tid>0); platform scope returns BadRequest.
	_, err = repo.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Username{Username: "alice_native"},
	})
	require.Error(t, err)

	// Count & List & ListUsersByIds
	cnt, err := repo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, 1, cnt)

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	byIDs, err := repo.ListUsersByIds(ctx, []int64{uid})
	require.NoError(t, err)
	require.Len(t, byIDs, 1)

	// Relations (empty)
	rIDs, pIDs, ouIDs, err := repo.ListUserRelationIDs(ctx, uid)
	require.NoError(t, err)
	require.Empty(t, rIDs)
	require.Empty(t, pIDs)
	require.Empty(t, ouIDs)

	_, err = repo.ListRoleIDsByUserID(ctx, uid)
	require.NoError(t, err)
	_, err = repo.ListPositionIDsByUserID(ctx, uid)
	require.NoError(t, err)
	_, err = repo.ListOrgUnitIDsByUserID(ctx, uid)
	require.NoError(t, err)

	// Reverse relation lookups
	_, err = repo.ListUserIDsByRoleIDs(ctx, []int64{1}, false)
	require.NoError(t, err)
	_, err = repo.ListUserIDsByOrgUnitIDs(ctx, []int64{1}, false)
	require.NoError(t, err)
	_, err = repo.ListUserIDsByPositionIDs(ctx, []int64{1}, false)
	require.NoError(t, err)

	// Update
	err = repo.Update(ctx, &identityV1.UpdateUserRequest{
		Id:         uid,
		Data:       &identityV1.User{Nickname: trans.Ptr("Alice Updated")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname"}},
	})
	require.NoError(t, err)

	// Delete
	err = repo.Delete(ctx, &identityV1.DeleteUserRequest{
		QueryBy: &identityV1.DeleteUserRequest_Id{Id: uid},
	})
	require.NoError(t, err)

	// Nil guards
	_, err = repo.Create(ctx, nil)
	require.Error(t, err)
	require.Error(t, repo.Update(ctx, nil))
	require.Error(t, repo.Delete(ctx, nil))
	_, err = repo.Get(ctx, nil)
	require.Error(t, err)

	// Assign helpers nil check
	_ = permissionV1.UserRole{}
}
