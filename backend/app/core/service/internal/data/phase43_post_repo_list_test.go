package data

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestPostRepo_Phase43ListFilters(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	ptRepo := NewPostTranslationRepo(bctx, entClient)
	pcRepo := NewPostCategoryRepo(bctx, entClient)
	ptagRepo := NewPostTagRepo(bctx, entClient)
	postRepo := NewPostRepo(bctx, entClient, ptRepo, pcRepo, ptagRepo)

	catEnt, err := entClient.Client().Category.Create().Save(ctx)
	require.NoError(t, err)
	tagEnt, err := entClient.Client().Tag.Create().Save(ctx)
	require.NoError(t, err)

	created, err := postRepo.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Status:      contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
			CategoryIds: []int64{catEnt.ID},
			TagIds:      []int64{tagEnt.ID},
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Alpha Unique Post"), Slug: trans.Ptr("alpha-unique-43")},
			},
		},
	})
	require.NoError(t, err)
	require.NotZero(t, created.GetId())

	// Filter by title keyword
	resp, err := postRepo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{Field: "title", Op: paginationV1.Operator_CONTAINS, Values: []string{"Alpha Unique"}},
				},
			},
		},
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), resp.GetTotal())

	// Filter by tag_ids
	resp, err = postRepo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{Field: "tag_ids", Op: paginationV1.Operator_IN, Values: []string{strconv.FormatInt(tagEnt.ID, 10), "bad-id"}},
				},
			},
		},
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), resp.GetTotal())

	// Filter by category_ids
	resp, err = postRepo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{Field: "category_ids", Op: paginationV1.Operator_IN, Values: []string{strconv.FormatInt(catEnt.ID, 10), "bad-id"}},
				},
			},
		},
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), resp.GetTotal())

	// Filter by BOTH tag_ids AND category_ids (regression for duplicate SQL alias "t1")
	resp, err = postRepo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{Field: "tag_ids", Op: paginationV1.Operator_IN, Values: []string{strconv.FormatInt(tagEnt.ID, 10)}},
					{Field: "category_ids", Op: paginationV1.Operator_IN, Values: []string{strconv.FormatInt(catEnt.ID, 10)}},
				},
			},
		},
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), resp.GetTotal())

	// Non-matching tag_ids -> empty
	resp, err = postRepo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{Field: "tag_ids", Op: paginationV1.Operator_IN, Values: []string{"999999"}},
				},
			},
		},
	})
	require.NoError(t, err)
	require.Equal(t, int64(0), resp.GetTotal())

	// Nil req guard
	_, err = postRepo.List(ctx, nil)
	require.Error(t, err)

	// IsExist & GetTenantID
	exists, err := postRepo.IsExist(ctx, created.GetId())
	require.NoError(t, err)
	require.True(t, exists)
	_, err = postRepo.GetTenantID(ctx, created.GetId())
	require.NoError(t, err)
}
