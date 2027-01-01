package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data/ent/fielddefinition"
	"go-wind-cms/app/core/service/internal/data/ent/schema"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestContentModelValidateDeep_Phase93(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())
	repo := NewContentModelRepo(bctx, entClient)

	// Unbound model guards
	require.NoError(t, repo.ValidateValues(ctx, 0, nil, 0))
	require.Error(t, repo.ValidateValues(ctx, 0, map[string]string{"x": "1"}, 0))

	// Create content model + component definition + field via SaveComponentFieldDefinitions
	cmEnt, err := entClient.Client().ContentModel.Create().SetCode("cm93").SetTenantID(0).Save(ctx)
	require.NoError(t, err)
	compEnt, err := entClient.Client().ComponentDefinition.Create().SetCode("hero93").SetName("Hero 93").Save(ctx)
	require.NoError(t, err)
	_, err = repo.SaveComponentFieldDefinitions(ctx, compEnt.ID, []*contentV1.FieldDefinition{
		{
			Name:       trans.Ptr("heading"),
			Type:       contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum(),
			IsRequired: trans.Ptr(true),
		},
	})
	require.NoError(t, err)

	// Seed fields of all key types
	_, err = entClient.Client().FieldDefinition.Create().
		SetContentModelID(cmEnt.ID).SetName("title").SetType(fielddefinition.TypeFIELD_TYPE_TEXT).
		SetIsRequired(true).SetValidationRegex("^[A-Z]").Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().FieldDefinition.Create().
		SetContentModelID(cmEnt.ID).SetName("count").SetType(fielddefinition.TypeFIELD_TYPE_NUMBER).Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().FieldDefinition.Create().
		SetContentModelID(cmEnt.ID).SetName("body").SetType(fielddefinition.TypeFIELD_TYPE_RICHTEXT).Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().FieldDefinition.Create().
		SetContentModelID(cmEnt.ID).SetName("hero").SetType(fielddefinition.TypeFIELD_TYPE_COMPONENT).
		SetComponentConfig(&schema.ComponentConfig{ComponentCode: "hero93"}).Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().FieldDefinition.Create().
		SetContentModelID(cmEnt.ID).SetName("heroes").SetType(fielddefinition.TypeFIELD_TYPE_COMPONENT).
		SetComponentConfig(&schema.ComponentConfig{ComponentCode: "hero93", Repeatable: true}).Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().FieldDefinition.Create().
		SetContentModelID(cmEnt.ID).SetName("zone").SetType(fielddefinition.TypeFIELD_TYPE_DYNAMIC_ZONE).
		SetComponentConfig(&schema.ComponentConfig{AllowedComponentCodes: []string{"hero93"}}).Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().FieldDefinition.Create().
		SetContentModelID(cmEnt.ID).SetName("badcomp").SetType(fielddefinition.TypeFIELD_TYPE_COMPONENT).Save(ctx)
	require.NoError(t, err)

	// Undefined key & missing required
	require.Error(t, repo.ValidateValues(ctx, cmEnt.ID, map[string]string{"unknown": "1"}, 0))
	require.Error(t, repo.ValidateValues(ctx, cmEnt.ID, map[string]string{}, 0))

	// Invalid TEXT regex mismatch / NUMBER
	require.Error(t, repo.ValidateValues(ctx, cmEnt.ID, map[string]string{"title": "lowercase"}, 0))
	require.Error(t, repo.ValidateValues(ctx, cmEnt.ID, map[string]string{"title": "Ok", "count": "abc"}, 0))

	// Component & DynamicZone guards
	require.Error(t, repo.ValidateValues(ctx, cmEnt.ID, map[string]string{"title": "Ok", "badcomp": "{}"}, 0))
	require.Error(t, repo.ValidateValues(ctx, cmEnt.ID, map[string]string{"title": "Ok", "hero": "not-json"}, 0))
	require.Error(t, repo.ValidateValues(ctx, cmEnt.ID, map[string]string{"title": "Ok", "heroes": "not-array"}, 0))
	require.Error(t, repo.ValidateValues(ctx, cmEnt.ID, map[string]string{"title": "Ok", "zone": `[{"_component":"nope"}]`}, 0))
	require.Error(t, repo.ValidateValues(ctx, cmEnt.ID, map[string]string{"title": "Ok", "zone": "not-array"}, 0))

	// Full valid payload across all field types!
	require.NoError(t, repo.ValidateValues(ctx, cmEnt.ID, map[string]string{
		"title":  "ValidTitle",
		"count":  "42.5",
		"body":   "<p>Hello</p>",
		"hero":   `{"heading":"Hello"}`,
		"heroes": `[{"heading":"One"},{"heading":"Two"}]`,
		"zone":   `[{"_component":"hero93","heading":"ZoneHero"}]`,
	}, 0))
}
