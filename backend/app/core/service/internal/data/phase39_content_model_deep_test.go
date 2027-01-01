package data

import (
	"context"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestContentModelRepo_Phase39DeepValidationAndComponents(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	repo := NewContentModelRepo(bctx, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// parseStringRef
	id, ok := parseStringRef("media:42", "media:")
	require.True(t, ok)
	require.Equal(t, int64(42), id)
	_, ok = parseStringRef("file:42", "media:")
	require.False(t, ok)
	_, ok = parseStringRef("media:abc", "media:")
	require.False(t, ok)
	_, ok = parseStringRef("media:0", "media:")
	require.False(t, ok)

	// parseEntityRef
	et, eid, ok := parseEntityRef(" Post : 7 ")
	require.True(t, ok)
	require.Equal(t, "post", et)
	require.Equal(t, int64(7), eid)
	_, _, ok = parseEntityRef("post-7")
	require.False(t, ok)
	_, _, ok = parseEntityRef("post:0")
	require.False(t, ok)
	_, _, ok = parseEntityRef("post:xyz")
	require.False(t, ok)

	// containsString
	require.True(t, containsString([]string{"a", "b"}, "b"))
	require.False(t, containsString([]string{"a", "b"}, "c"))

	// Seed entities for queryEntityTenant
	postEnt, err := entClient.Client().Post.Create().SetTenantID(10).Save(ctx)
	require.NoError(t, err)
	pageEnt, err := entClient.Client().Page.Create().SetTenantID(10).SetSlug("p39").Save(ctx)
	require.NoError(t, err)
	catEnt, err := entClient.Client().Category.Create().SetTenantID(10).Save(ctx)
	require.NoError(t, err)
	tagEnt, err := entClient.Client().Tag.Create().SetTenantID(10).Save(ctx)
	require.NoError(t, err)
	mediaEnt, err := entClient.Client().MediaAsset.Create().SetTenantID(10).SetFilename("img.png").Save(ctx)
	require.NoError(t, err)

	for _, tc := range []struct {
		et string
		id int64
	}{
		{"post", postEnt.ID},
		{"page", pageEnt.ID},
		{"category", catEnt.ID},
		{"tag", tagEnt.ID},
	} {
		tid, qErr := repo.queryEntityTenant(ctx, tc.et, tc.id)
		require.NoError(t, qErr)
		require.Equal(t, int64(10), tid)
	}
	_, err = repo.queryEntityTenant(ctx, "unknown", 1)
	require.Error(t, err)
	_, err = repo.queryEntityTenant(ctx, "post", 999999)
	require.Error(t, err)

	// SaveComponentFieldDefinitions error branches
	_, err = repo.SaveComponentFieldDefinitions(ctx, 999999, nil)
	require.Error(t, err)

	comp, err := repo.CreateComponentDefinition(ctx, &contentV1.ComponentDefinition{
		Code: trans.Ptr("card_p39"),
		Name: trans.Ptr("Card"),
	})
	require.NoError(t, err)

	_, err = repo.SaveComponentFieldDefinitions(ctx, comp.GetId(), []*contentV1.FieldDefinition{
		{Name: trans.Ptr("")},
	})
	require.Error(t, err)

	_, err = repo.SaveComponentFieldDefinitions(ctx, comp.GetId(), []*contentV1.FieldDefinition{
		{Name: trans.Ptr("nested"), Type: contentV1.FieldDefinition_FIELD_TYPE_COMPONENT.Enum()},
	})
	require.Error(t, err)

	// Save with translations then overwrite
	_, err = repo.SaveComponentFieldDefinitions(ctx, comp.GetId(), []*contentV1.FieldDefinition{
		{
			Name: trans.Ptr("title"),
			Type: contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum(),
			Translations: []*contentV1.FieldDefinitionTranslation{
				nil,
				{LanguageCode: trans.Ptr("en"), Label: trans.Ptr("Title")},
			},
		},
		{Name: trans.Ptr("num"), Type: contentV1.FieldDefinition_FIELD_TYPE_NUMBER.Enum()},
		{Name: trans.Ptr("img"), Type: contentV1.FieldDefinition_FIELD_TYPE_IMAGE.Enum()},
		{Name: trans.Ptr("rel"), Type: contentV1.FieldDefinition_FIELD_TYPE_RELATION.Enum()},
	})
	require.NoError(t, err)

	// Re-save triggers delete old fields + translations path
	fds, err := repo.SaveComponentFieldDefinitions(ctx, comp.GetId(), []*contentV1.FieldDefinition{
		{Name: trans.Ptr("num"), Type: contentV1.FieldDefinition_FIELD_TYPE_NUMBER.Enum()},
		{Name: trans.Ptr("img"), Type: contentV1.FieldDefinition_FIELD_TYPE_IMAGE.Enum()},
		{Name: trans.Ptr("rel"), Type: contentV1.FieldDefinition_FIELD_TYPE_RELATION.Enum()},
	})
	require.NoError(t, err)
	require.Len(t, fds.GetItems(), 3)

	// Fetch ent FieldDefinitions for validateComponentLeafValue
	entFds, err := entClient.Client().FieldDefinition.Query().All(ctx)
	require.NoError(t, err)
	for _, fd := range entFds {
		if fd.Name == nil {
			continue
		}
		switch *fd.Name {
		case "num":
			require.NoError(t, repo.validateComponentLeafValue(ctx, fd, "c.num", "3.14", 10))
			require.Error(t, repo.validateComponentLeafValue(ctx, fd, "c.num", "nan-x", 10))
		case "img":
			require.Error(t, repo.validateComponentLeafValue(ctx, fd, "c.img", "badref", 10))
			require.Error(t, repo.validateComponentLeafValue(ctx, fd, "c.img", mediaRefPrefix+"999999", 10))
			require.Error(t, repo.validateComponentLeafValue(ctx, fd, "c.img", mediaRefPrefix+strconv.FormatInt(mediaEnt.ID, 10), 99))
			require.NoError(t, repo.validateComponentLeafValue(ctx, fd, "c.img", mediaRefPrefix+strconv.FormatInt(mediaEnt.ID, 10), 10))
		case "rel":
			require.Error(t, repo.validateComponentLeafValue(ctx, fd, "c.rel", "bad", 10))
			require.Error(t, repo.validateComponentLeafValue(ctx, fd, "c.rel", "user:1", 10))
			require.Error(t, repo.validateComponentLeafValue(ctx, fd, "c.rel", "post:999999", 10))
			require.Error(t, repo.validateComponentLeafValue(ctx, fd, "c.rel", "post:"+strconv.FormatInt(postEnt.ID, 10), 99))
			require.NoError(t, repo.validateComponentLeafValue(ctx, fd, "c.rel", "post:"+strconv.FormatInt(postEnt.ID, 10), 10))
		}
	}

	// FillModelComponents
	emptyModel := &contentV1.ContentModel{}
	require.NoError(t, repo.FillModelComponents(ctx, emptyModel))
	require.Empty(t, emptyModel.GetComponents())

	modelDTO := &contentV1.ContentModel{
		Fields: []*contentV1.FieldDefinition{
			{
				Name: trans.Ptr("card"),
				ComponentConfig: &contentV1.ComponentConfig{
					ComponentCode: trans.Ptr("card_p39"),
				},
			},
			{
				Name: trans.Ptr("zone"),
				ComponentConfig: &contentV1.ComponentConfig{
					AllowedComponentCodes: []string{"card_p39"},
				},
			},
		},
	}
	require.NoError(t, repo.FillModelComponents(ctx, modelDTO))
	require.Len(t, modelDTO.GetComponents(), 1)
	require.Equal(t, "card_p39", modelDTO.GetComponents()[0].GetDefinition().GetCode())
}
