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

func TestTagRepoSqlite_CRUDAndTranslations(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	repo := NewTagRepo(bctx, entClient, NewTagTranslationRepo(bctx, entClient))
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &contentV1.CreateTagRequest{
		Data: &contentV1.Tag{
			Code:   trans.Ptr("cms"),
			Status: contentV1.Tag_TAG_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.TagTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("内容管理"), Slug: trans.Ptr("cms")},
			},
		},
	})
	require.NoError(t, err)
	tagID := created.GetId()
	require.NotZero(t, tagID)

	exists, err := repo.IsExist(ctx, tagID)
	require.NoError(t, err)
	require.True(t, exists)
	exists, err = repo.IsExist(ctx, 999999)
	require.NoError(t, err)
	require.False(t, exists)

	got, err := repo.Get(ctx, &contentV1.GetTagRequest{
		QueryBy: &contentV1.GetTagRequest_Id{Id: tagID},
		Locale:  trans.Ptr("zh-CN"),
	})
	require.NoError(t, err)
	require.Equal(t, "cms", got.GetCode())

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	_, err = repo.Update(ctx, &contentV1.UpdateTagRequest{
		Id: tagID,
		Data: &contentV1.Tag{
			Code: trans.Ptr("cms-updated"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"code"}},
	})
	require.NoError(t, err)

	// Translations
	trExists, err := repo.TranslationExists(ctx, tagID, "en-US")
	require.NoError(t, err)
	require.False(t, trExists)

	tr, err := repo.CreateTranslation(ctx, &contentV1.CreateTagTranslationRequest{
		TagId: tagID,
		Data: &contentV1.TagTranslation{
			LanguageCode: trans.Ptr("en-US"),
			Name:         trans.Ptr("CMS"),
			Slug:         trans.Ptr("cms-en"),
		},
	})
	require.NoError(t, err)
	require.NotZero(t, tr.GetId())

	trExists, err = repo.TranslationExists(ctx, tagID, "en-US")
	require.NoError(t, err)
	require.True(t, trExists)

	gotTr, err := repo.GetTranslation(ctx, &contentV1.GetTagRequest{
		QueryBy: &contentV1.GetTagRequest_Id{Id: tagID},
		Locale:  trans.Ptr("en-US"),
	})
	require.NoError(t, err)
	require.Equal(t, "CMS", gotTr.GetName())

	_, err = repo.UpdateTranslation(ctx, &contentV1.UpdateTagTranslationRequest{
		Id: tr.GetId(),
		Data: &contentV1.TagTranslation{
			TagId:        trans.Ptr(tagID),
			LanguageCode: trans.Ptr("en-US"),
			Name:         trans.Ptr("Headless CMS"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	trs, err := repo.ListTranslations(ctx, tagID)
	require.NoError(t, err)
	require.Len(t, trs, 2)

	require.NoError(t, repo.DeleteTranslation(ctx, &contentV1.DeleteTagTranslationRequest{
		QueryBy: &contentV1.DeleteTagTranslationRequest_Id{Id: tr.GetId()},
	}))

	// Delete
	require.NoError(t, repo.Delete(ctx, &contentV1.DeleteTagRequest{
		QueryBy: &contentV1.DeleteTagRequest_Id{Id: tagID},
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
