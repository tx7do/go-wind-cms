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

func TestContentModelRepoSqlite_CRUDComponentsAndValidation(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewContentModelRepo(testBootstrapContext(), entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// Create content model with fields & translations
	created, err := repo.Create(ctx, &contentV1.CreateContentModelRequest{
		Data: &contentV1.ContentModel{
			Name:        trans.Ptr("Article"),
			Code:        trans.Ptr("article"),
			Description: trans.Ptr("Long-form article"),
			Fields: []*contentV1.FieldDefinition{
				{
					Name:       trans.Ptr("subtitle"),
					Type:       contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum(),
					Label:      trans.Ptr("Subtitle"),
					IsRequired: trans.Ptr(true),
				},
				{
					Name:       trans.Ptr("rating"),
					Type:       contentV1.FieldDefinition_FIELD_TYPE_NUMBER.Enum(),
					Label:      trans.Ptr("Rating"),
					IsRequired: trans.Ptr(false),
				},
			},
			Translations: []*contentV1.ContentModelTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("文章")},
			},
		},
	})
	require.NoError(t, err)
	modelID := created.GetId()
	require.NotZero(t, modelID)

	got, err := repo.Get(ctx, &contentV1.GetContentModelRequest{
		QueryBy: &contentV1.GetContentModelRequest_Id{Id: modelID},
	})
	require.NoError(t, err)
	require.Equal(t, "article", got.GetCode())
	require.Len(t, got.GetFields(), 2)

	cnt, err := repo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, 1, cnt)

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	fds, err := repo.ListFieldDefinitions(ctx, &contentV1.ListFieldDefinitionsRequest{
		ContentModelId: modelID,
	})
	require.NoError(t, err)
	require.Len(t, fds.GetItems(), 2)

	// ValidateValues: missing required fails, valid passes, invalid number fails
	require.Error(t, repo.ValidateValues(ctx, modelID, map[string]string{}, 0))
	require.NoError(t, repo.ValidateValues(ctx, modelID, map[string]string{"subtitle": "Hello", "rating": "5"}, 0))
	require.Error(t, repo.ValidateValues(ctx, modelID, map[string]string{"subtitle": "Hello", "rating": "not-a-num"}, 0))

	// Update model
	_, err = repo.Update(ctx, &contentV1.UpdateContentModelRequest{
		Id: modelID,
		Data: &contentV1.ContentModel{
			Name: trans.Ptr("Article v2"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	// ComponentDefinition CRUD
	comp, err := repo.CreateComponentDefinition(ctx, &contentV1.ComponentDefinition{
		Name: trans.Ptr("SEO Block"),
		Code: trans.Ptr("seo_block"),
	})
	require.NoError(t, err)
	compID := comp.GetId()
	require.NotZero(t, compID)

	gotComp, err := repo.GetComponentDefinition(ctx, compID)
	require.NoError(t, err)
	require.Equal(t, "seo_block", gotComp.GetCode())

	comps, err := repo.ListComponentDefinitions(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, comps.GetTotal(), int64(1))

	savedFields, err := repo.SaveComponentFieldDefinitions(ctx, compID, []*contentV1.FieldDefinition{
		{
			Name:  trans.Ptr("meta_title"),
			Type:  contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum(),
			Label: trans.Ptr("Meta Title"),
		},
	})
	require.NoError(t, err)
	require.Len(t, savedFields.GetItems(), 1)

	_, err = repo.UpdateComponentDefinition(ctx, compID, &contentV1.ComponentDefinition{
		Name: trans.Ptr("SEO Block v2"),
		Code: trans.Ptr("seo_block"),
	})
	require.NoError(t, err)

	require.NoError(t, repo.DeleteComponentDefinition(ctx, compID))

	// ResolveModelIDByCategories with empty slice
	require.Zero(t, repo.ResolveModelIDByCategories(ctx, nil))

	// Delete model
	require.NoError(t, repo.Delete(ctx, &contentV1.DeleteContentModelRequest{
		QueryBy: &contentV1.DeleteContentModelRequest_Id{Id: modelID},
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
