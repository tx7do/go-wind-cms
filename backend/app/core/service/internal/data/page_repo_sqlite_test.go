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

func TestPageRepoSqlite_CRUDTreeAndTranslations(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	repo := NewPageRepo(bctx, entClient, NewPageTranslationRepo(bctx, entClient), NewSectionRepo(bctx, entClient, NewSectionTranslationRepo(bctx, entClient)))
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Slug:       trans.Ptr("about"),
			Status:     contentV1.Page_PAGE_STATUS_PUBLISHED.Enum(),
			Type:       contentV1.Page_PAGE_TYPE_CUSTOM.Enum(),
			EditorType: contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("关于我们"), Slug: trans.Ptr("about")},
			},
		},
	})
	require.NoError(t, err)
	pageID := created.GetId()
	require.NotZero(t, pageID)

	exists, err := repo.IsExist(ctx, pageID)
	require.NoError(t, err)
	require.True(t, exists)
	exists, err = repo.IsExist(ctx, 999999)
	require.NoError(t, err)
	require.False(t, exists)

	tid, err := repo.GetTenantID(ctx, pageID)
	require.NoError(t, err)
	require.Equal(t, int64(0), tid)

	got, err := repo.Get(ctx, &contentV1.GetPageRequest{
		QueryBy: &contentV1.GetPageRequest_Id{Id: pageID},
		Locale:  trans.Ptr("zh-CN"),
	})
	require.NoError(t, err)
	require.Equal(t, "about", got.GetSlug())

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	_, err = repo.Update(ctx, &contentV1.UpdatePageRequest{
		Id: pageID,
		Data: &contentV1.Page{
			Slug: trans.Ptr("about-us"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"slug"}},
	})
	require.NoError(t, err)

	// Translations
	trExists, err := repo.TranslationExists(ctx, pageID, "en-US")
	require.NoError(t, err)
	require.False(t, trExists)

	tr, err := repo.CreateTranslation(ctx, &contentV1.CreatePageTranslationRequest{
		PageId: pageID,
		Data: &contentV1.PageTranslation{
			LanguageCode: trans.Ptr("en-US"),
			Title:        trans.Ptr("About Us"),
			Slug:         trans.Ptr("about-en"),
		},
	})
	require.NoError(t, err)
	require.NotZero(t, tr.GetId())

	trExists, err = repo.TranslationExists(ctx, pageID, "en-US")
	require.NoError(t, err)
	require.True(t, trExists)

	gotTr, err := repo.GetTranslation(ctx, &contentV1.GetPageRequest{
		QueryBy: &contentV1.GetPageRequest_Id{Id: pageID},
		Locale:  trans.Ptr("en-US"),
	})
	require.NoError(t, err)
	require.Equal(t, "About Us", gotTr.GetTitle())

	_, err = repo.UpdateTranslation(ctx, &contentV1.UpdatePageTranslationRequest{
		Id: tr.GetId(),
		Data: &contentV1.PageTranslation{
			PageId:       trans.Ptr(pageID),
			LanguageCode: trans.Ptr("en-US"),
			Title:        trans.Ptr("About Our Team"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	})
	require.NoError(t, err)

	trs, err := repo.ListTranslations(ctx, pageID, "", nil)
	require.NoError(t, err)
	require.Len(t, trs, 2)

	require.NoError(t, repo.DeleteTranslation(ctx, &contentV1.DeletePageTranslationRequest{
		QueryBy: &contentV1.DeletePageTranslationRequest_Id{Id: tr.GetId()},
	}))

	// Delete
	require.NoError(t, repo.Delete(ctx, &contentV1.DeletePageRequest{
		QueryBy: &contentV1.DeletePageRequest_Id{Id: pageID},
	}))

	// Nil guards
	_, err = repo.Create(ctx, nil)
	require.Error(t, err)
	_, err = repo.Update(ctx, nil)
	require.Error(t, err)
	require.Error(t, repo.Delete(ctx, nil))
	_, err = repo.Get(ctx, nil)
	require.Error(t, err)
}
