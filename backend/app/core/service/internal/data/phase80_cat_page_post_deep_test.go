package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestCatPagePostDeep_Phase80(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. CategoryRepo deep: Create + Get(by id, by code, with mask) + Update + UpdateTranslation + Delete
	catRepo := NewCategoryRepo(bctx, entClient, NewCategoryTranslationRepo(bctx, entClient))
	cat, err := catRepo.Create(ctx, &contentV1.CreateCategoryRequest{
		Data: &contentV1.Category{
			Code:   trans.Ptr("cat-80"),
			Status: contentV1.Category_CATEGORY_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Cat 80"), Slug: trans.Ptr("cat-80")},
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, cat)

	_, err = catRepo.Get(ctx, &contentV1.GetCategoryRequest{
		QueryBy:  &contentV1.GetCategoryRequest_Id{Id: cat.GetId()},
		ViewMask: &fieldmaskpb.FieldMask{Paths: []string{"id", "code", "translations.name"}},
	})
	require.NoError(t, err)
	_, err = catRepo.Get(ctx, &contentV1.GetCategoryRequest{
		QueryBy: &contentV1.GetCategoryRequest_Code{Code: "cat-80"},
	})
	require.NoError(t, err)
	_, err = catRepo.Get(ctx, nil)
	require.Error(t, err)

	_, err = catRepo.Update(ctx, &contentV1.UpdateCategoryRequest{
		Id: cat.GetId(),
		Data: &contentV1.Category{
			Code: trans.Ptr("cat-80-u"),
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Cat 80 Upd"), Slug: trans.Ptr("cat-80-u")},
			},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"code", "translations"}},
	})
	require.NoError(t, err)

	catTrEnt, err := entClient.Client().CategoryTranslation.Query().First(ctx)
	require.NoError(t, err)
	_, err = catRepo.UpdateTranslation(ctx, &contentV1.UpdateCategoryTranslationRequest{
		Id:         catTrEnt.ID,
		Data:       &contentV1.CategoryTranslation{CategoryId: trans.Ptr(cat.GetId()), LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Cat 80 TrUpd")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	// 2. PageRepo deep: Create + Get(with mask, by slug) + Update + UpdateTranslation + List(with mask)
	secTrRepo := NewSectionTranslationRepo(bctx, entClient)
	pageRepo := NewPageRepo(bctx, entClient, NewPageTranslationRepo(bctx, entClient), NewSectionRepo(bctx, entClient, secTrRepo))
	pg, err := pageRepo.Create(ctx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Slug:   trans.Ptr("pg-80"),
			Status: contentV1.Page_PAGE_STATUS_PUBLISHED.Enum(),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Page 80"), Slug: trans.Ptr("pg-80")},
			},
			Sections: []*contentV1.Section{
				{
					Type:      contentV1.SectionType_SECTION_TYPE_RICH_TEXT.Enum(),
					SortOrder: trans.Ptr(uint32(1)),
					Translations: []*contentV1.SectionTranslation{
						{LanguageCode: trans.Ptr("en"), Content: map[string]string{"html": "<p>hi</p>"}},
					},
				},
			},
		},
	})
	require.NoError(t, err)
	_, _ = pageRepo.List(ctx, &paginationV1.PagingRequest{
		Page:      trans.Ptr(uint32(1)),
		PageSize:  trans.Ptr(uint32(10)),
		FieldMask: &fieldmaskpb.FieldMask{Paths: []string{"id", "translations.title"}},
	})
	_, err = pageRepo.Update(ctx, &contentV1.UpdatePageRequest{
		Id: pg.GetId(),
		Data: &contentV1.Page{
			Slug: trans.Ptr("pg-80-u"),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Page 80 Upd"), Slug: trans.Ptr("pg-80-u")},
			},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"slug", "translations"}},
	})
	require.NoError(t, err)
	pgTrEnt, err := entClient.Client().PageTranslation.Query().First(ctx)
	require.NoError(t, err)
	_, err = pageRepo.UpdateTranslation(ctx, &contentV1.UpdatePageTranslationRequest{
		Id:         pgTrEnt.ID,
		Data:       &contentV1.PageTranslation{PageId: trans.Ptr(pg.GetId()), LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Page 80 TrUpd")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	})
	require.NoError(t, err)

	// 3. PostRepo deep: Create + List(mask) + Update(cats+tags+translations) + UpdateTranslation + GetReindexDocuments
	tagRepo := NewTagRepo(bctx, entClient, NewTagTranslationRepo(bctx, entClient))
	tg, err := tagRepo.Create(ctx, &contentV1.CreateTagRequest{
		Data: &contentV1.Tag{
			Status: contentV1.Tag_TAG_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.TagTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Tag 80"), Slug: trans.Ptr("tag-80")},
			},
		},
	})
	require.NoError(t, err)

	postRepo := NewPostRepo(bctx, entClient, NewPostTranslationRepo(bctx, entClient), NewPostCategoryRepo(bctx, entClient), NewPostTagRepo(bctx, entClient))
	p, err := postRepo.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Status:      contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
			CategoryIds: []int64{cat.GetId()},
			TagIds:      []int64{tg.GetId()},
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Post 80"), Slug: trans.Ptr("post-80"), Content: trans.Ptr("Body 80")},
			},
		},
	})
	require.NoError(t, err)

	_, _ = postRepo.List(ctx, &paginationV1.PagingRequest{
		Page:      trans.Ptr(uint32(1)),
		PageSize:  trans.Ptr(uint32(10)),
		FieldMask: &fieldmaskpb.FieldMask{Paths: []string{"id", "translations.title"}},
	})
	_, err = postRepo.Update(ctx, &contentV1.UpdatePostRequest{
		Id: p.GetId(),
		Data: &contentV1.Post{
			CategoryIds: []int64{cat.GetId()},
			TagIds:      []int64{tg.GetId()},
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Post 80 Upd"), Slug: trans.Ptr("post-80-u"), Content: trans.Ptr("Body 80 Upd")},
			},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"category_ids", "tag_ids", "translations"}},
	})
	require.NoError(t, err)
	postTrEnt, err := entClient.Client().PostTranslation.Query().First(ctx)
	require.NoError(t, err)
	_, err = postRepo.UpdateTranslation(ctx, &contentV1.UpdatePostTranslationRequest{
		Id:         postTrEnt.ID,
		Data:       &contentV1.PostTranslation{PostId: trans.Ptr(p.GetId()), LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Post 80 TrUpd")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	})
	require.NoError(t, err)
	docs, err := postRepo.GetReindexDocuments(ctx, p.GetId())
	require.NoError(t, err)
	_ = docs
}
