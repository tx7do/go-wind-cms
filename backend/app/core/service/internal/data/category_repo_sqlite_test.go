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

func TestCategoryRepoSqlite_CRUDTreeAndTranslations(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	repo := NewCategoryRepo(bctx, entClient, NewCategoryTranslationRepo(bctx, entClient))
	ctx := enttest.NewSystemContext(context.Background())

	root, err := repo.Create(ctx, &contentV1.CreateCategoryRequest{
		Data: &contentV1.Category{
			Code:      trans.Ptr("tech"),
			Status:    contentV1.Category_CATEGORY_STATUS_ACTIVE.Enum(),
			SortOrder: trans.Ptr(uint32(1)),
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("技术"), Slug: trans.Ptr("tech")},
			},
		},
	})
	require.NoError(t, err)
	rootID := root.GetId()
	require.NotZero(t, rootID)

	child, err := repo.Create(ctx, &contentV1.CreateCategoryRequest{
		Data: &contentV1.Category{
			Code:     trans.Ptr("go"),
			ParentId: trans.Ptr(rootID),
			Status:   contentV1.Category_CATEGORY_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("Go"), Slug: trans.Ptr("go")},
			},
		},
	})
	require.NoError(t, err)
	childID := child.GetId()
	require.NotZero(t, childID)

	// IsExist
	exists, err := repo.IsExist(ctx, rootID)
	require.NoError(t, err)
	require.True(t, exists)
	exists, err = repo.IsExist(ctx, 999999)
	require.NoError(t, err)
	require.False(t, exists)

	// Get with children
	got, err := repo.Get(ctx, &contentV1.GetCategoryRequest{
		QueryBy: &contentV1.GetCategoryRequest_Id{Id: rootID},
		Locale:  trans.Ptr("zh-CN"),
	})
	require.NoError(t, err)
	require.Equal(t, "tech", got.GetCode())

	// List
	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(20)),
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, listResp.GetTotal(), int64(1))

	// Update
	_, err = repo.Update(ctx, &contentV1.UpdateCategoryRequest{
		Id: rootID,
		Data: &contentV1.Category{
			Code: trans.Ptr("tech-updated"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"code"}},
	})
	require.NoError(t, err)

	// Translation CRUD
	trExists, err := repo.TranslationExists(ctx, rootID, "en-US")
	require.NoError(t, err)
	require.False(t, trExists)

	tr, err := repo.CreateTranslation(ctx, &contentV1.CreateCategoryTranslationRequest{
		CategoryId: rootID,
		Data: &contentV1.CategoryTranslation{
			LanguageCode: trans.Ptr("en-US"),
			Name:         trans.Ptr("Tech"),
			Slug:         trans.Ptr("tech-en"),
		},
	})
	require.NoError(t, err)
	require.NotZero(t, tr.GetId())

	trExists, err = repo.TranslationExists(ctx, rootID, "en-US")
	require.NoError(t, err)
	require.True(t, trExists)

	gotTr, err := repo.GetTranslation(ctx, &contentV1.GetCategoryRequest{
		QueryBy: &contentV1.GetCategoryRequest_Id{Id: rootID},
		Locale:  trans.Ptr("en-US"),
	})
	require.NoError(t, err)
	require.Equal(t, "Tech", gotTr.GetName())

	_, err = repo.UpdateTranslation(ctx, &contentV1.UpdateCategoryTranslationRequest{
		Id: tr.GetId(),
		Data: &contentV1.CategoryTranslation{
			CategoryId:   trans.Ptr(rootID),
			LanguageCode: trans.Ptr("en-US"),
			Name:         trans.Ptr("Technology"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	trs, err := repo.ListTranslations(ctx, rootID)
	require.NoError(t, err)
	require.Len(t, trs, 2)

	require.NoError(t, repo.DeleteTranslation(ctx, &contentV1.DeleteCategoryTranslationRequest{
		QueryBy: &contentV1.DeleteCategoryTranslationRequest_Id{Id: tr.GetId()},
	}))

	// Delete child then root
	require.NoError(t, repo.Delete(ctx, &contentV1.DeleteCategoryRequest{
		QueryBy: &contentV1.DeleteCategoryRequest_Id{Id: childID},
	}))
	require.NoError(t, repo.Delete(ctx, &contentV1.DeleteCategoryRequest{
		QueryBy: &contentV1.DeleteCategoryRequest_Id{Id: rootID},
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
