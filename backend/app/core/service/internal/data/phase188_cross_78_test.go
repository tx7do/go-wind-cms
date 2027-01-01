package data

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data/ent/fielddefinition"
	"go-wind-cms/app/core/service/internal/data/ent/schema"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestContentModelComponentFieldsAndDelete_Phase188(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	repo := NewContentModelRepo(bctx, entClient)

	// Missing component on SaveComponentFieldDefinitions & DeleteComponentDefinition
	_, err := repo.SaveComponentFieldDefinitions(ctx, 999999, nil)
	require.Error(t, err)
	require.Error(t, repo.DeleteComponentDefinition(ctx, 999999))

	// Create a component definition
	comp, err := entClient.Client().ComponentDefinition.Create().
		SetTenantID(1).
		SetCode("hero_banner_188").
		SetName("Hero Banner").
		Save(ctx)
	require.NoError(t, err)

	// Validation errors: empty name & nested component & dynamic zone
	_, err = repo.SaveComponentFieldDefinitions(ctx, comp.ID, []*contentV1.FieldDefinition{
		{Name: trans.Ptr("")},
	})
	require.Error(t, err)

	_, err = repo.SaveComponentFieldDefinitions(ctx, comp.ID, []*contentV1.FieldDefinition{
		{Name: trans.Ptr("nested"), Type: contentV1.FieldDefinition_FIELD_TYPE_COMPONENT.Enum()},
	})
	require.Error(t, err)

	_, err = repo.SaveComponentFieldDefinitions(ctx, comp.ID, []*contentV1.FieldDefinition{
		{Name: trans.Ptr("dz"), Type: contentV1.FieldDefinition_FIELD_TYPE_DYNAMIC_ZONE.Enum()},
	})
	require.Error(t, err)

	// Save valid fields with translations
	resp, err := repo.SaveComponentFieldDefinitions(ctx, comp.ID, []*contentV1.FieldDefinition{
		{
			Name:  trans.Ptr("title"),
			Label: trans.Ptr("Title"),
			Type:  contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum(),
			Translations: []*contentV1.FieldDefinitionTranslation{
				nil,
				{
					LanguageCode: trans.Ptr("en-US"),
					Label:        trans.Ptr("Title EN"),
					Description:  trans.Ptr("Desc"),
					Placeholder:  trans.Ptr("Enter title"),
				},
			},
		},
	})
	require.NoError(t, err)
	require.Len(t, resp.GetItems(), 1)

	// Replace existing fields (exercises oldIDs > 0 deletion path)
	resp, err = repo.SaveComponentFieldDefinitions(ctx, comp.ID, []*contentV1.FieldDefinition{
		{
			Name:  trans.Ptr("subtitle"),
			Label: trans.Ptr("Subtitle"),
			Type:  contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum(),
		},
	})
	require.NoError(t, err)
	require.Len(t, resp.GetItems(), 1)
	require.Equal(t, "subtitle", resp.GetItems()[0].GetName())

	// Create a content model referencing the component to test DeleteComponentDefinition conflict
	model, err := entClient.Client().ContentModel.Create().
		SetTenantID(1).
		SetCode("page_188").
		SetName("Page 188").
		Save(ctx)
	require.NoError(t, err)

	refField, err := entClient.Client().FieldDefinition.Create().
		SetTenantID(1).
		SetContentModelID(model.ID).
		SetName("hero").
		SetLabel("Hero").
		SetType(fielddefinition.TypeFIELD_TYPE_COMPONENT).
		SetComponentConfig(&schema.ComponentConfig{
			ComponentCode: "hero_banner_188",
		}).
		Save(ctx)
	require.NoError(t, err)

	err = repo.DeleteComponentDefinition(ctx, comp.ID)
	require.Error(t, err)

	// Also test referenced via AllowedComponentCodes
	_, err = entClient.Client().FieldDefinition.UpdateOneID(refField.ID).
		SetType(fielddefinition.TypeFIELD_TYPE_DYNAMIC_ZONE).
		SetComponentConfig(&schema.ComponentConfig{
			AllowedComponentCodes: []string{"hero_banner_188"},
		}).
		Save(ctx)
	require.NoError(t, err)
	err = repo.DeleteComponentDefinition(ctx, comp.ID)
	require.Error(t, err)

	// Remove referencing field and delete component (cleans up component's own fields + translations)
	require.NoError(t, entClient.Client().FieldDefinition.DeleteOneID(refField.ID).Exec(ctx))
	require.NoError(t, repo.DeleteComponentDefinition(ctx, comp.ID))

	// Exercise error-client branches on Save/DeleteComponentDefinition
	errClient := newErrEntClient152(t, "phase188_cm")
	errRepo := NewContentModelRepo(bctx, errClient)
	_, err = errRepo.SaveComponentFieldDefinitions(ctx, 1, nil)
	require.Error(t, err)
	require.Error(t, errRepo.DeleteComponentDefinition(ctx, 1))
}

func TestContentModelCreateUpdateReplaceAssociations_Phase188(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	repo := NewContentModelRepo(bctx, entClient)

	created, err := repo.Create(ctx, &contentV1.CreateContentModelRequest{
		Data: &contentV1.ContentModel{
			Code: trans.Ptr("article_188"),
			Name: trans.Ptr("Article 188"),
			Translations: []*contentV1.ContentModelTranslation{
				nil,
				{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("文章")},
			},
			Fields: []*contentV1.FieldDefinition{
				{
					Name:  trans.Ptr("headline"),
					Label: trans.Ptr("Headline"),
					Type:  contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum(),
					Translations: []*contentV1.FieldDefinitionTranslation{
						{LanguageCode: trans.Ptr("zh-CN"), Label: trans.Ptr("标题")},
					},
				},
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, created)

	// Replace fields & model translations via Update
	_, err = repo.Update(ctx, &contentV1.UpdateContentModelRequest{
		Id: created.GetId(),
		Data: &contentV1.ContentModel{
			Name: trans.Ptr("Article 188 Updated"),
			Translations: []*contentV1.ContentModelTranslation{
				{LanguageCode: trans.Ptr("en-US"), Name: trans.Ptr("Article EN")},
			},
			Fields: []*contentV1.FieldDefinition{
				{
					Name:  trans.Ptr("summary"),
					Label: trans.Ptr("Summary"),
					Type:  contentV1.FieldDefinition_FIELD_TYPE_RICHTEXT.Enum(),
				},
			},
		},
	})
	require.NoError(t, err)

	// Delete model (cleans fields + translations)
	require.NoError(t, repo.Delete(ctx, &contentV1.DeleteContentModelRequest{
		QueryBy: &contentV1.DeleteContentModelRequest_Id{Id: created.GetId()},
	}))
}
