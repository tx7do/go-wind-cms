package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestContentModelComponents_Phase108(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	repo := NewContentModelRepo(bctx, entClient)

	// Component guards
	_, err := repo.CreateComponentDefinition(ctx, &contentV1.ComponentDefinition{})
	require.Error(t, err)
	_, err = repo.GetComponentDefinition(ctx, 99999)
	require.Error(t, err)
	_, err = repo.UpdateComponentDefinition(ctx, 99999, &contentV1.ComponentDefinition{Name: trans.Ptr("x")})
	require.Error(t, err)
	require.Error(t, repo.DeleteComponentDefinition(ctx, 99999))
	_, err = repo.SaveComponentFieldDefinitions(ctx, 99999, nil)
	require.Error(t, err)

	// Create component
	comp, err := repo.CreateComponentDefinition(ctx, &contentV1.ComponentDefinition{
		Code:        trans.Ptr("hero_108"),
		Name:        trans.Ptr("Hero 108"),
		Description: trans.Ptr("hero banner"),
	})
	require.NoError(t, err)
	require.NotNil(t, comp)

	// Duplicate code rejected
	_, err = repo.CreateComponentDefinition(ctx, &contentV1.ComponentDefinition{
		Code: trans.Ptr("hero_108"),
		Name: trans.Ptr("Hero Dup"),
	})
	require.Error(t, err)

	// Update immutable code rejected + blank name rejected + valid update
	_, err = repo.UpdateComponentDefinition(ctx, comp.GetId(), &contentV1.ComponentDefinition{Code: trans.Ptr("other")})
	require.Error(t, err)
	_, err = repo.UpdateComponentDefinition(ctx, comp.GetId(), &contentV1.ComponentDefinition{Name: trans.Ptr("   ")})
	require.Error(t, err)
	updComp, err := repo.UpdateComponentDefinition(ctx, comp.GetId(), &contentV1.ComponentDefinition{
		Name:        trans.Ptr("Hero 108 Updated"),
		Description: trans.Ptr("hero banner updated"),
	})
	require.NoError(t, err)
	require.Equal(t, "Hero 108 Updated", updComp.GetName())

	// SaveComponentFieldDefinitions validation errors
	_, err = repo.SaveComponentFieldDefinitions(ctx, comp.GetId(), []*contentV1.FieldDefinition{{}})
	require.Error(t, err)
	_, err = repo.SaveComponentFieldDefinitions(ctx, comp.GetId(), []*contentV1.FieldDefinition{
		{Name: trans.Ptr("nested"), Type: contentV1.FieldDefinition_FIELD_TYPE_COMPONENT.Enum()},
	})
	require.Error(t, err)

	// Save valid fields (replace twice to cover oldIDs cleanup)
	savedFields, err := repo.SaveComponentFieldDefinitions(ctx, comp.GetId(), []*contentV1.FieldDefinition{
		{
			Name: trans.Ptr("heading"),
			Type: contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum(),
			Translations: []*contentV1.FieldDefinitionTranslation{
				{LanguageCode: trans.Ptr("en"), Label: trans.Ptr("Heading")},
			},
		},
	})
	require.NoError(t, err)
	require.Len(t, savedFields.GetItems(), 1)

	savedFields, err = repo.SaveComponentFieldDefinitions(ctx, comp.GetId(), []*contentV1.FieldDefinition{
		{Name: trans.Ptr("title"), Type: contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum()},
		{Name: trans.Ptr("cta"), Type: contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum()},
	})
	require.NoError(t, err)
	require.Len(t, savedFields.GetItems(), 2)

	// List & Get with field counts
	listResp, err := repo.ListComponentDefinitions(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.GetItems(), 1)
	require.Equal(t, uint32(2), listResp.GetItems()[0].GetFieldCount())
	gotComp, err := repo.GetComponentDefinition(ctx, comp.GetId())
	require.NoError(t, err)
	require.Equal(t, uint32(2), gotComp.GetFieldCount())

	// Create content model referencing component
	model, err := repo.Create(ctx, &contentV1.CreateContentModelRequest{
		Data: &contentV1.ContentModel{
			Code: trans.Ptr("landing_108"),
			Translations: []*contentV1.ContentModelTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Landing 108")},
			},
			Fields: []*contentV1.FieldDefinition{
				{
					Name: trans.Ptr("hero"),
					Type: contentV1.FieldDefinition_FIELD_TYPE_COMPONENT.Enum(),
					ComponentConfig: &contentV1.ComponentConfig{
						ComponentCode: trans.Ptr("hero_108"),
					},
				},
			},
		},
	})
	require.NoError(t, err)

	// Reload model with fields, then FillModelComponents
	model, err = repo.Get(ctx, &contentV1.GetContentModelRequest{QueryBy: &contentV1.GetContentModelRequest_Id{Id: model.GetId()}})
	require.NoError(t, err)
	require.NoError(t, repo.FillModelComponents(ctx, model))
	require.NotEmpty(t, model.GetComponents())

	// Delete component while referenced -> conflict error
	require.Error(t, repo.DeleteComponentDefinition(ctx, comp.GetId()))

	// Update model (replaceFields + replaceModelTranslations) to unbind component
	_, err = repo.Update(ctx, &contentV1.UpdateContentModelRequest{
		Id: model.GetId(),
		Data: &contentV1.ContentModel{
			Code: trans.Ptr("landing_108"),
			Translations: []*contentV1.ContentModelTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Landing 108 U")},
			},
			Fields: []*contentV1.FieldDefinition{
				{Name: trans.Ptr("plain"), Type: contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum()},
			},
		},
	})
	require.NoError(t, err)

	// Now delete component succeeds (also deletes component's fields)
	require.NoError(t, repo.DeleteComponentDefinition(ctx, comp.GetId()))

	// Delete model
	require.NoError(t, repo.Delete(ctx, &contentV1.DeleteContentModelRequest{QueryBy: &contentV1.DeleteContentModelRequest_Id{Id: model.GetId()}}))
}
