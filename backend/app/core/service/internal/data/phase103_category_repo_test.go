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

func TestCategoryAndTranslationRepos_Phase103(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	ctRepo := NewCategoryTranslationRepo(bctx, entClient)
	catRepo := NewCategoryRepo(bctx, entClient, ctRepo)

	// Guards
	_, err := catRepo.List(ctx, nil)
	require.Error(t, err)
	_, err = catRepo.Get(ctx, nil)
	require.Error(t, err)
	_, err = catRepo.Get(ctx, &contentV1.GetCategoryRequest{})
	require.Error(t, err)
	_, err = catRepo.Get(ctx, &contentV1.GetCategoryRequest{QueryBy: &contentV1.GetCategoryRequest_Id{Id: 99999}})
	require.Error(t, err)
	_, err = catRepo.Get(ctx, &contentV1.GetCategoryRequest{
		QueryBy:  &contentV1.GetCategoryRequest_Code{Code: "nope"},
		ViewMask: &fieldmaskpb.FieldMask{Paths: []string{"children"}},
	})
	require.Error(t, err)
	_, err = catRepo.Get(ctx, &contentV1.GetCategoryRequest{
		ViewMask: &fieldmaskpb.FieldMask{Paths: []string{"children"}},
	})
	require.Error(t, err)
	_, err = catRepo.Create(ctx, nil)
	require.Error(t, err)
	_, err = catRepo.Update(ctx, nil)
	require.Error(t, err)
	require.Error(t, catRepo.Delete(ctx, nil))
	_, err = catRepo.CreateTranslation(ctx, nil)
	require.Error(t, err)
	_, err = catRepo.CreateTranslation(ctx, &contentV1.CreateCategoryTranslationRequest{Data: &contentV1.CategoryTranslation{}})
	require.Error(t, err)
	_, err = catRepo.CreateTranslation(ctx, &contentV1.CreateCategoryTranslationRequest{Data: &contentV1.CategoryTranslation{LanguageCode: trans.Ptr("en")}})
	require.Error(t, err)
	_, err = catRepo.UpdateTranslation(ctx, nil)
	require.Error(t, err)
	_, err = catRepo.UpdateTranslation(ctx, &contentV1.UpdateCategoryTranslationRequest{Data: &contentV1.CategoryTranslation{}})
	require.Error(t, err)
	_, err = catRepo.UpdateTranslation(ctx, &contentV1.UpdateCategoryTranslationRequest{Data: &contentV1.CategoryTranslation{LanguageCode: trans.Ptr("en")}})
	require.Error(t, err)
	_, err = catRepo.GetTranslation(ctx, nil)
	require.Error(t, err)

	// FilterViewMask edge cases
	require.Nil(t, FilterViewMask(nil, nil))
	m := &fieldmaskpb.FieldMask{Paths: []string{"a", "b"}}
	require.Equal(t, m, FilterViewMask(nil, m))
	require.Nil(t, FilterViewMask([]string{"a", "b"}, m))

	// Update with AllowMissing -> creates root category
	_, err = catRepo.Update(ctx, &contentV1.UpdateCategoryRequest{
		Id:           7777,
		AllowMissing: trans.Ptr(true),
		Data: &contentV1.Category{
			Code:   trans.Ptr("cat-am"),
			Status: contentV1.Category_CATEGORY_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Root AM")},
			},
		},
	})
	require.NoError(t, err)

	// Create root + child categories
	root, err := catRepo.Create(ctx, &contentV1.CreateCategoryRequest{
		Data: &contentV1.Category{
			Code:         trans.Ptr("cat-root"),
			Status:       contentV1.Category_CATEGORY_STATUS_ACTIVE.Enum(),
			CustomFields: map[string]string{"k": "v"},
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Root 103")},
			},
		},
	})
	require.NoError(t, err)

	child, err := catRepo.Create(ctx, &contentV1.CreateCategoryRequest{
		Data: &contentV1.Category{
			Code:     trans.Ptr("cat-child"),
			ParentId: trans.Ptr(root.GetId()),
			Status:   contentV1.Category_CATEGORY_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Child 103")},
			},
		},
	})
	require.NoError(t, err)

	exist, err := catRepo.IsExist(ctx, root.GetId())
	require.NoError(t, err)
	require.True(t, exist)

	cnt, err := catRepo.count(ctx, nil)
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt, 3)

	// List with children tree + translations mask + locale fallback
	treeList, err := catRepo.List(ctx, &paginationV1.PagingRequest{
		Page:      trans.Ptr(uint32(1)),
		PageSize:  trans.Ptr(uint32(20)),
		FieldMask: &fieldmaskpb.FieldMask{Paths: []string{"id", "parent_id", "code", "children", "translations.name"}},
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{Field: "locale", Op: paginationV1.Operator_EQ, ValueOneof: &paginationV1.FilterCondition_Value{Value: "fr"}},
				},
			},
		},
	})
	require.NoError(t, err)
	require.NotEmpty(t, treeList.GetItems())

	// Get with children tree by id and by code
	gotTree, err := catRepo.Get(ctx, &contentV1.GetCategoryRequest{
		QueryBy:  &contentV1.GetCategoryRequest_Id{Id: root.GetId()},
		Locale:   trans.Ptr("fr"),
		ViewMask: &fieldmaskpb.FieldMask{Paths: []string{"children", "translations.name"}},
	})
	require.NoError(t, err)
	require.Len(t, gotTree.GetChildren(), 1)

	gotTreeByCode, err := catRepo.Get(ctx, &contentV1.GetCategoryRequest{
		QueryBy:  &contentV1.GetCategoryRequest_Code{Code: "cat-root"},
		ViewMask: &fieldmaskpb.FieldMask{Paths: []string{"children"}},
	})
	require.NoError(t, err)
	require.Equal(t, root.GetId(), gotTreeByCode.GetId())

	// Translation operations + duplicate cleanup
	_, err = catRepo.UpdateTranslation(ctx, &contentV1.UpdateCategoryTranslationRequest{
		Data: &contentV1.CategoryTranslation{CategoryId: trans.Ptr(root.GetId()), LanguageCode: trans.Ptr("de"), Name: trans.Ptr("DE")},
	})
	require.Error(t, err)

	trDe, err := catRepo.UpdateTranslation(ctx, &contentV1.UpdateCategoryTranslationRequest{
		AllowMissing: trans.Ptr(true),
		Data:         &contentV1.CategoryTranslation{CategoryId: trans.Ptr(root.GetId()), LanguageCode: trans.Ptr("de"), Name: trans.Ptr("DE")},
	})
	require.NoError(t, err)
	require.NotNil(t, trDe)

	trMiss, err := catRepo.GetTranslation(ctx, &contentV1.GetCategoryRequest{
		QueryBy: &contentV1.GetCategoryRequest_Id{Id: root.GetId()},
		Locale:  trans.Ptr("jp"),
	})
	require.NoError(t, err)
	require.Nil(t, trMiss)

	allTr, err := catRepo.ListTranslations(ctx, root.GetId())
	require.NoError(t, err)
	require.NotEmpty(t, allTr)

	// Duplicate row rejected by UNIQUE(category_id, language_code)
	_, err = ctRepo.CreateTranslation(ctx, &contentV1.CategoryTranslation{
		CategoryId:   trans.Ptr(root.GetId()),
		LanguageCode: trans.Ptr("de"),
		Name:         trans.Ptr("DE dup"),
		Slug:         trans.Ptr("de-dup"),
	})
	require.Error(t, err)
	cSlug, err := ctRepo.CountByBaseSlug(ctx, "de")
	require.NoError(t, err)
	require.GreaterOrEqual(t, cSlug, int64(1))

	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, ctRepo.UpsertTranslations(ctx, tx, root.GetId(), nil))
	require.Error(t, ctRepo.UpsertTranslations(ctx, tx, root.GetId(), []*contentV1.CategoryTranslation{{}}))
	require.NoError(t, ctRepo.UpsertTranslations(ctx, tx, root.GetId(), []*contentV1.CategoryTranslation{
		{LanguageCode: trans.Ptr("de"), Name: trans.Ptr("DE renamed")},
		{LanguageCode: trans.Ptr("es"), Name: trans.Ptr("ES")},
	}))
	require.NoError(t, tx.Commit())

	_, err = ctRepo.UpdateTranslation(ctx, trDe.GetId(), nil, nil)
	require.NoError(t, err)

	// DeleteTranslation branches
	require.NoError(t, catRepo.DeleteTranslation(ctx, nil))
	require.Error(t, catRepo.DeleteTranslation(ctx, &contentV1.DeleteCategoryTranslationRequest{}))
	require.Error(t, catRepo.DeleteTranslation(ctx, &contentV1.DeleteCategoryTranslationRequest{
		QueryBy: &contentV1.DeleteCategoryTranslationRequest_Id{Id: 0},
	}))
	require.NoError(t, catRepo.DeleteTranslation(ctx, &contentV1.DeleteCategoryTranslationRequest{
		QueryBy: &contentV1.DeleteCategoryTranslationRequest_Id{Id: trDe.GetId()},
	}))
	require.NoError(t, catRepo.DeleteTranslation(ctx, &contentV1.DeleteCategoryTranslationRequest{
		QueryBy: &contentV1.DeleteCategoryTranslationRequest_Identifier{Identifier: &contentV1.CategoryTranslationIdentifier{
			CategoryId:   root.GetId(),
			LanguageCode: "es",
		}},
	}))

	// Delete child & root
	require.NoError(t, catRepo.Delete(ctx, &contentV1.DeleteCategoryRequest{QueryBy: &contentV1.DeleteCategoryRequest_Id{Id: child.GetId()}}))
	require.NoError(t, catRepo.Delete(ctx, &contentV1.DeleteCategoryRequest{QueryBy: &contentV1.DeleteCategoryRequest_Id{Id: root.GetId()}}))
}
