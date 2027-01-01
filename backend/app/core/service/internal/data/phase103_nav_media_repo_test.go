package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestNavigationRepo_Phase103(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	itemRepo := NewNavigationItemRepo(bctx, entClient)
	repo := NewNavigationRepo(bctx, entClient, itemRepo)

	// Guards
	_, err := repo.List(ctx, nil)
	require.Error(t, err)
	_, err = repo.Get(ctx, nil)
	require.Error(t, err)
	_, err = repo.Get(ctx, &siteV1.GetNavigationRequest{})
	require.Error(t, err)
	_, err = repo.Get(ctx, &siteV1.GetNavigationRequest{QueryBy: &siteV1.GetNavigationRequest_Id{Id: 99999}})
	require.Error(t, err)
	_, err = repo.Create(ctx, nil)
	require.Error(t, err)
	_, err = repo.Update(ctx, nil)
	require.Error(t, err)
	require.Error(t, repo.Delete(ctx, nil))

	// Update with AllowMissing -> creates
	_, err = repo.Update(ctx, &siteV1.UpdateNavigationRequest{
		Id:           8888,
		AllowMissing: trans.Ptr(true),
		Data: &siteV1.Navigation{
			Name:     trans.Ptr("nav-am"),
			Location: siteV1.Navigation_HEADER.Enum(),
			IsActive: trans.Ptr(true),
		},
	})
	require.NoError(t, err)

	// Create normal navigation
	created, err := repo.Create(ctx, &siteV1.CreateNavigationRequest{
		Data: &siteV1.Navigation{
			Name:     trans.Ptr("nav-main"),
			Location: siteV1.Navigation_HEADER.Enum(),
			IsActive: trans.Ptr(true),
			Locale:   trans.Ptr("en"),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, created)

	exist, err := repo.IsExist(ctx, created.GetId())
	require.NoError(t, err)
	require.True(t, exist)

	cnt, err := repo.count(ctx, nil)
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt, 2)

	// List
	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, listResp.GetTotal(), int64(2))

	// Get by id and name
	got, err := repo.Get(ctx, &siteV1.GetNavigationRequest{
		QueryBy: &siteV1.GetNavigationRequest_Id{Id: created.GetId()},
	})
	require.NoError(t, err)
	require.Equal(t, "nav-main", got.GetName())

	gotByName, err := repo.Get(ctx, &siteV1.GetNavigationRequest{
		QueryBy: &siteV1.GetNavigationRequest_Name{Name: "nav-main"},
	})
	require.NoError(t, err)
	require.Equal(t, created.GetId(), gotByName.GetId())

	// Update
	_, err = repo.Update(ctx, &siteV1.UpdateNavigationRequest{
		Id: created.GetId(),
		Data: &siteV1.Navigation{
			Name:     trans.Ptr("nav-main-upd"),
			IsActive: trans.Ptr(false),
			Items: []*siteV1.NavigationItem{
				{
					NavigationId: trans.Ptr(created.GetId()),
					Title:        trans.Ptr("Home"),
					Url:          trans.Ptr("/"),
				},
			},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name", "is_active"}},
	})
	require.NoError(t, err)

	// Delete
	require.NoError(t, repo.Delete(ctx, &siteV1.DeleteNavigationRequest{
		QueryBy: &siteV1.DeleteNavigationRequest_Id{Id: created.GetId()},
	}))
}

func TestMediaAssetRepo_Phase103(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	variantRepo := NewMediaVariantRepo(bctx, entClient)
	repo := NewMediaAssetRepo(bctx, entClient, variantRepo)

	// Guards
	_, err := repo.List(ctx, nil)
	require.Error(t, err)
	_, err = repo.Get(ctx, nil)
	require.Error(t, err)
	_, err = repo.Get(ctx, &mediaV1.GetMediaAssetRequest{Id: 99999})
	require.Error(t, err)
	_, err = repo.Create(ctx, nil)
	require.Error(t, err)
	_, err = repo.Update(ctx, nil)
	require.Error(t, err)

	// Empty FindByHash / FindByPathCandidates / ListDuplicatedGroups
	emptyAsset, err := repo.FindByHash(ctx, "no-such-hash")
	require.NoError(t, err)
	require.Equal(t, int64(0), emptyAsset.GetId())

	pm, um, err := repo.FindByPathCandidates(ctx, nil, nil)
	require.NoError(t, err)
	require.Empty(t, pm)
	require.Empty(t, um)

	groups, err := repo.ListDuplicatedGroups(ctx, 0)
	require.NoError(t, err)
	require.Empty(t, groups)

	// Update with AllowMissing -> creates
	_, err = repo.Update(ctx, &mediaV1.UpdateMediaAssetRequest{
		Id:           7777,
		AllowMissing: trans.Ptr(true),
		Data: &mediaV1.MediaAsset{
			Filename:    trans.Ptr("am.png"),
			StoragePath: trans.Ptr("/uploads/am.png"),
			Url:         trans.Ptr("https://cdn.local/am.png"),
			FileHash:    trans.Ptr("hash-dup"),
			Type:        mediaV1.MediaAsset_ASSET_TYPE_IMAGE.Enum(),
		},
	})
	require.NoError(t, err)

	// Create duplicate hash asset
	a2, err := repo.Create(ctx, &mediaV1.CreateMediaAssetRequest{
		Data: &mediaV1.MediaAsset{
			Filename:    trans.Ptr("dup2.png"),
			StoragePath: trans.Ptr("/uploads/dup2.png"),
			Url:         trans.Ptr("https://cdn.local/dup2.png"),
			FileHash:    trans.Ptr("hash-dup"),
			Type:        mediaV1.MediaAsset_ASSET_TYPE_IMAGE.Enum(),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, a2)

	exist, err := repo.IsExist(ctx, a2.GetId())
	require.NoError(t, err)
	require.True(t, exist)

	cnt, err := repo.count(ctx, nil)
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt, 2)

	// List & Get
	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, listResp.GetTotal(), int64(2))

	got, err := repo.Get(ctx, &mediaV1.GetMediaAssetRequest{Id: a2.GetId()})
	require.NoError(t, err)
	require.Equal(t, "dup2.png", got.GetFilename())

	// FindByHash hit
	hit, err := repo.FindByHash(ctx, "hash-dup")
	require.NoError(t, err)
	require.NotEqual(t, int64(0), hit.GetId())

	// ListDuplicatedGroups hit
	groups, err = repo.ListDuplicatedGroups(ctx, 500)
	require.NoError(t, err)
	require.Len(t, groups, 1)
	require.Equal(t, uint32(2), groups[0].GetCount())

	// FindByPathCandidates (both, paths only, urls only)
	pm, um, err = repo.FindByPathCandidates(ctx, []string{"/uploads/dup2.png"}, []string{"https://cdn.local/am.png"})
	require.NoError(t, err)
	require.Equal(t, a2.GetId(), pm["/uploads/dup2.png"])
	require.NotZero(t, um["https://cdn.local/am.png"])

	pm, _, err = repo.FindByPathCandidates(ctx, []string{"/uploads/dup2.png"}, nil)
	require.NoError(t, err)
	require.Equal(t, a2.GetId(), pm["/uploads/dup2.png"])

	_, um, err = repo.FindByPathCandidates(ctx, nil, []string{"https://cdn.local/am.png"})
	require.NoError(t, err)
	require.NotZero(t, um["https://cdn.local/am.png"])

	// UpdateReferenceCounts (existing + missing)
	require.NoError(t, repo.UpdateReferenceCounts(ctx, map[int64]int{
		a2.GetId(): 5,
		999999:     1,
	}))

	// Update
	_, err = repo.Update(ctx, &mediaV1.UpdateMediaAssetRequest{
		Id: a2.GetId(),
		Data: &mediaV1.MediaAsset{
			Title: trans.Ptr("Updated Title"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	})
	require.NoError(t, err)

	// Delete
	ok, err := repo.Delete(ctx, &mediaV1.DeleteMediaAssetRequest{
		QueryBy: &mediaV1.DeleteMediaAssetRequest_Id{Id: a2.GetId()},
	})
	require.NoError(t, err)
	require.True(t, ok)
}
