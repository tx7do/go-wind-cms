package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	accesskeyV1 "go-wind-cms/api/gen/go/access_key/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestAccessKeyRepoNativeSqlite_CRUD(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewAccessKeyRepo(testBootstrapContext(), entClient)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &accesskeyV1.AccessKey{
		Name:     trans.Ptr("CI Bot"),
		Status:   accesskeyV1.AccessKey_ON.Enum(),
		TenantId: trans.Ptr(int64(0)),
	}, "ak_test_001", "sha256:secret_hash_1", 1)
	require.NoError(t, err)
	akID := created.ID
	require.NotZero(t, akID)

	got, err := repo.Get(ctx, &accesskeyV1.GetAccessKeyRequest{QueryBy: &accesskeyV1.GetAccessKeyRequest_Id{Id: akID}})
	require.NoError(t, err)
	require.Equal(t, "CI Bot", got.GetName())

	byAK, err := repo.GetByAccessKeyBySystem(ctx, "ak_test_001")
	require.NoError(t, err)
	require.Equal(t, akID, byAK.ID)

	repo.TouchLastUsedBySystem(ctx, akID)

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	require.NoError(t, repo.UpdateSecretHash(ctx, akID, "sha256:secret_hash_2"))

	err = repo.Update(ctx, &accesskeyV1.UpdateAccessKeyRequest{
		Id:         akID,
		Data:       &accesskeyV1.AccessKey{Name: trans.Ptr("CI Bot v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}, 1)
	require.NoError(t, err)

	err = repo.Delete(ctx, &accesskeyV1.DeleteAccessKeyRequest{Id: akID})
	require.NoError(t, err)

	_, err = repo.Get(ctx, &accesskeyV1.GetAccessKeyRequest{QueryBy: &accesskeyV1.GetAccessKeyRequest_Id{Id: akID}})
	require.Error(t, err)
}
