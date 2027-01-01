package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/genproto/protobuf/field_mask"

	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestSiteSettingRepoNative_FullCRUD(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	repo := NewSiteSettingRepo(bctx, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &siteV1.CreateSiteSettingRequest{
		Data: &siteV1.SiteSetting{
			SiteId: trans.Ptr(int64(1)),
			Key:    trans.Ptr("site_title"),
			Value:  trans.Ptr("GoWind CMS"),
		},
	})
	require.NoError(t, err)
	id := created.GetId()
	require.NotZero(t, id)

	exists, err := repo.IsExist(ctx, id)
	require.NoError(t, err)
	require.True(t, exists)

	got, err := repo.Get(ctx, &siteV1.GetSiteSettingRequest{
		Id: id,
	})
	require.NoError(t, err)
	require.Equal(t, "site_title", got.GetKey())

	list, err := repo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, list.GetTotal(), int64(1))

	updated, err := repo.Update(ctx, &siteV1.UpdateSiteSettingRequest{
		Id:         id,
		Data:       &siteV1.SiteSetting{Value: trans.Ptr("GoWind CMS v2")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"value"}},
	})
	require.NoError(t, err)
	require.Equal(t, "GoWind CMS v2", updated.GetValue())

	deleted, err := repo.Delete(ctx, &siteV1.DeleteSiteSettingRequest{
		QueryBy: &siteV1.DeleteSiteSettingRequest_Id{Id: id},
	})
	require.NoError(t, err)
	require.True(t, deleted)

	exists, err = repo.IsExist(ctx, id)
	require.NoError(t, err)
	require.False(t, exists)
}

func TestPostCategoryAndTagReposNative_Full(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// PostCategoryRepo
	pcRepo := NewPostCategoryRepo(bctx, entClient)
	require.NoError(t, pcRepo.Create(ctx, 10, 20))
	require.NoError(t, pcRepo.Create(ctx, 10, 21))
	require.NoError(t, pcRepo.Create(ctx, 11, 20))

	exists, err := pcRepo.IsExist(ctx, 10, 20)
	require.NoError(t, err)
	require.True(t, exists)

	catIDs, err := pcRepo.ListCategoryIDs(ctx, 10)
	require.NoError(t, err)
	require.Len(t, catIDs, 2)

	catIDsMulti, err := pcRepo.ListCategoryIDsByPostIDs(ctx, []int64{10, 11})
	require.NoError(t, err)
	require.NotEmpty(t, catIDsMulti)

	postIDs, err := pcRepo.ListPostIDs(ctx, 20)
	require.NoError(t, err)
	require.Len(t, postIDs, 2)

	postIDsMulti, err := pcRepo.ListPostIDsByCategoryIDs(ctx, []int64{20, 21})
	require.NoError(t, err)
	require.NotEmpty(t, postIDsMulti)

	cntP, err := pcRepo.CountPosts(ctx, 20)
	require.NoError(t, err)
	require.Equal(t, 2, cntP)

	cntC, err := pcRepo.CountCategories(ctx, 10)
	require.NoError(t, err)
	require.Equal(t, 2, cntC)

	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, pcRepo.CleanCategories(ctx, tx, 10))
	require.NoError(t, pcRepo.CleanPosts(ctx, tx, 20))
	require.NoError(t, tx.Commit())

	// PostTagRepo
	ptRepo := NewPostTagRepo(bctx, entClient)
	require.NoError(t, ptRepo.Create(ctx, 30, 40))
	require.NoError(t, ptRepo.Create(ctx, 30, 41))
	require.NoError(t, ptRepo.Create(ctx, 31, 40))

	exists, err = ptRepo.IsExist(ctx, 30, 40)
	require.NoError(t, err)
	require.True(t, exists)

	tagIDs, err := ptRepo.ListTagIDs(ctx, 30)
	require.NoError(t, err)
	require.Len(t, tagIDs, 2)

	tagIDsMulti, err := ptRepo.ListTagIDsByPostIDs(ctx, []int64{30, 31})
	require.NoError(t, err)
	require.NotEmpty(t, tagIDsMulti)

	tPostIDs, err := ptRepo.ListPostIDs(ctx, 40)
	require.NoError(t, err)
	require.Len(t, tPostIDs, 2)

	tPostIDsMulti, err := ptRepo.ListPostIDsByTagIDs(ctx, []int64{40, 41})
	require.NoError(t, err)
	require.NotEmpty(t, tPostIDsMulti)

	cntTP, err := ptRepo.CountPosts(ctx, 40)
	require.NoError(t, err)
	require.Equal(t, 2, cntTP)

	cntTT, err := ptRepo.CountTags(ctx, 30)
	require.NoError(t, err)
	require.Equal(t, 2, cntTT)

	tx2, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, ptRepo.CleanTags(ctx, tx2, 30))
	require.NoError(t, ptRepo.CleanPosts(ctx, tx2, 40))
	require.NoError(t, tx2.Commit())
}

func TestAiUsageLogAndRoleFieldPermReposNative(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// AiUsageLogRepo
	uRepo := NewAiUsageLogRepo(bctx, entClient)
	err := uRepo.Create(ctx, &UsageRecord{
		ProviderID:       1,
		UserID:           2,
		TenantID:         3,
		ModelName:        "gpt-4o-mini",
		PromptTokens:     100,
		CompletionTokens: 50,
		TotalTokens:      150,
		DurationMs:       250,
	})
	require.NoError(t, err)

	uList, err := uRepo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))}, 0)
	require.NoError(t, err)
	require.GreaterOrEqual(t, uList.GetTotal(), int64(1))

	uCnt, err := uRepo.Count(ctx, &paginationV1.PagingRequest{}, 0)
	require.NoError(t, err)
	require.GreaterOrEqual(t, uCnt.GetCount(), int64(1))

	// RoleFieldPermissionRepo
	rfpRepo := NewRoleFieldPermissionRepo(bctx, entClient)
	groups, err := rfpRepo.ListHiddenFieldGroupsByRoleIDs(ctx, []int64{1, 2})
	require.NoError(t, err)
	require.Empty(t, groups)

	// Pure helpers
	require.NotNil(t, nillableUint32(uint32(5)))
	require.Nil(t, nillableUint32(uint32(0)))
	require.NotNil(t, nillableString("hi"))
	require.Nil(t, nillableString(""))
}
