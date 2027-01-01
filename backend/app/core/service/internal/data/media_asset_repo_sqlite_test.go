package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestMediaAssetRepoSqlite_CRUDAndQueries(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	repo := NewMediaAssetRepo(bctx, entClient, NewMediaVariantRepo(bctx, entClient))
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &mediaV1.CreateMediaAssetRequest{
		Data: &mediaV1.MediaAsset{
			Type:        mediaV1.MediaAsset_ASSET_TYPE_IMAGE.Enum(),
			Filename:    trans.Ptr("cover.png"),
			MimeType:    trans.Ptr("image/png"),
			Size:        trans.Ptr(uint64(12345)),
			StoragePath: trans.Ptr("assets/2027/cover.png"),
			Url:         trans.Ptr("https://cdn.example.com/assets/2027/cover.png"),
			AltText:     trans.Ptr("Cover image"),
			FileHash:    trans.Ptr("sha256:abc123"),
		},
	})
	require.NoError(t, err)
	assetID := created.GetId()
	require.NotZero(t, assetID)

	exists, err := repo.IsExist(ctx, assetID)
	require.NoError(t, err)
	require.True(t, exists)
	exists, err = repo.IsExist(ctx, 999999)
	require.NoError(t, err)
	require.False(t, exists)

	got, err := repo.Get(ctx, &mediaV1.GetMediaAssetRequest{
		Id: assetID,
	})
	require.NoError(t, err)
	require.Equal(t, "cover.png", got.GetFilename())

	byHash, err := repo.FindByHash(ctx, "sha256:abc123")
	require.NoError(t, err)
	require.Equal(t, assetID, byHash.GetId())

	byPaths, byURLs, err := repo.FindByPathCandidates(ctx, []string{"assets/2027/cover.png"}, []string{"https://cdn.example.com/assets/2027/cover.png"})
	require.NoError(t, err)
	require.Equal(t, assetID, byPaths["assets/2027/cover.png"])
	require.Equal(t, assetID, byURLs["https://cdn.example.com/assets/2027/cover.png"])

	require.NoError(t, repo.UpdateReferenceCounts(ctx, map[int64]int{assetID: 3}))

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	_, err = repo.ListDuplicatedGroups(ctx, 10)
	require.NoError(t, err)

	_, err = repo.Update(ctx, &mediaV1.UpdateMediaAssetRequest{
		Id: assetID,
		Data: &mediaV1.MediaAsset{
			AltText: trans.Ptr("Updated alt"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"alt_text"}},
	})
	require.NoError(t, err)

	deleted, err := repo.Delete(ctx, &mediaV1.DeleteMediaAssetRequest{
		QueryBy: &mediaV1.DeleteMediaAssetRequest_Id{Id: assetID},
	})
	require.NoError(t, err)
	require.True(t, deleted)

	// Nil guards
	_, err = repo.Create(ctx, nil)
	require.Error(t, err)
	_, err = repo.Update(ctx, nil)
	require.Error(t, err)
}
