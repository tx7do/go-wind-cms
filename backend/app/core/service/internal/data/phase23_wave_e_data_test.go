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

func TestContentModelRepo_ComponentDefinitionsAndValidation(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	repo := NewContentModelRepo(bctx, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// Create component definition
	comp, err := repo.CreateComponentDefinition(ctx, &contentV1.ComponentDefinition{
		Code:        trans.Ptr("hero_banner"),
		Name:        trans.Ptr("Hero Banner"),
		Description: trans.Ptr("Reusable hero block"),
	})
	require.NoError(t, err)
	compID := comp.GetId()
	require.NotZero(t, compID)

	// List & Get
	cList, err := repo.ListComponentDefinitions(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, cList.GetTotal(), int64(1))

	gotC, err := repo.GetComponentDefinition(ctx, compID)
	require.NoError(t, err)
	require.Equal(t, "hero_banner", gotC.GetCode())

	// Update
	updC, err := repo.UpdateComponentDefinition(ctx, compID, &contentV1.ComponentDefinition{
		Name:        trans.Ptr("Hero Banner v2"),
		Description: trans.Ptr("Updated hero block"),
	})
	require.NoError(t, err)
	require.Equal(t, "Hero Banner v2", updC.GetName())

	// SaveComponentFieldDefinitions
	fds, err := repo.SaveComponentFieldDefinitions(ctx, compID, []*contentV1.FieldDefinition{
		{
			Name:       trans.Ptr("headline"),
			Type:       contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum(),
			IsRequired: trans.Ptr(true),
			SortOrder:  trans.Ptr(uint32(1)),
		},
		{
			Name:      trans.Ptr("count"),
			Type:      contentV1.FieldDefinition_FIELD_TYPE_NUMBER.Enum(),
			SortOrder: trans.Ptr(uint32(2)),
		},
		{
			Name:      trans.Ptr("body"),
			Type:      contentV1.FieldDefinition_FIELD_TYPE_RICHTEXT.Enum(),
			SortOrder: trans.Ptr(uint32(3)),
		},
	})
	require.NoError(t, err)
	require.Len(t, fds.GetItems(), 3)

	// Field counts & lookup by code
	counts, err := repo.componentFieldCounts(ctx)
	require.NoError(t, err)
	require.Equal(t, uint32(3), counts[compID])

	byCode, err := repo.componentFieldsByCode(ctx, []string{"hero_banner"})
	require.NoError(t, err)
	require.Len(t, byCode["hero_banner"], 3)

	// Create content model referencing component
	cm, err := repo.Create(ctx, &contentV1.CreateContentModelRequest{
		Data: &contentV1.ContentModel{
			Name: trans.Ptr("Landing Model"),
			Code: trans.Ptr("landing_model"),
			Translations: []*contentV1.ContentModelTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("落地页模型")},
			},
			Fields: []*contentV1.FieldDefinition{
				{
					Name:       trans.Ptr("title_extra"),
					Type:       contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum(),
					IsRequired: trans.Ptr(true),
				},
				{
					Name: trans.Ptr("hero"),
					Type: contentV1.FieldDefinition_FIELD_TYPE_COMPONENT.Enum(),
					ComponentConfig: &contentV1.ComponentConfig{
						ComponentCode: trans.Ptr("hero_banner"),
					},
				},
			},
		},
	})
	require.NoError(t, err)
	cmID := cm.GetId()

	// FillModelComponents
	require.NoError(t, repo.FillModelComponents(ctx, cm))

	// ValidateValues — valid
	err = repo.ValidateValues(ctx, cmID, map[string]string{
		"title_extra": "Hello World",
		"hero":        `{"headline":"Welcome","count":"5","body":"<p>hi</p>"}`,
	}, 0)
	require.NoError(t, err)

	// ValidateValues — missing required field
	err = repo.ValidateValues(ctx, cmID, map[string]string{}, 0)
	require.Error(t, err)

	// ValidateValues — invalid component JSON
	err = repo.ValidateValues(ctx, cmID, map[string]string{
		"title_extra": "Hello",
		"hero":        `not-json`,
	}, 0)
	require.Error(t, err)

	// ValidateValues — missing required component subfield
	err = repo.ValidateValues(ctx, cmID, map[string]string{
		"title_extra": "Hello",
		"hero":        `[{"count":"5"}]`,
	}, 0)
	require.Error(t, err)

	// ResolveModelIDByCategories (no binding -> 0)
	require.Equal(t, int64(0), repo.ResolveModelIDByCategories(ctx, []int64{999}))

	// Delete component definition fails while still referenced by model
	require.Error(t, repo.DeleteComponentDefinition(ctx, compID))
	// Unbind by deleting model, then delete component definition succeeds
	require.NoError(t, repo.Delete(ctx, &contentV1.DeleteContentModelRequest{QueryBy: &contentV1.DeleteContentModelRequest_Id{Id: cmID}}))
	require.NoError(t, repo.DeleteComponentDefinition(ctx, compID))
}

func TestFormSubmissionAndSearchSynonymReposNative(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// FormSubmissionRepo
	fsRepo := NewFormSubmissionRepo(bctx, entClient)
	sub, err := fsRepo.Create(ctx, 10, 20, map[string]string{"name": "Alice", "email": "alice@example.com"}, 1)
	require.NoError(t, err)
	require.NotZero(t, sub.GetId())

	fsItems, fsTotal, err := fsRepo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, fsTotal, 1)
	require.NotEmpty(t, fsItems)

	gotFS, err := fsRepo.Get(ctx, sub.GetId())
	require.NoError(t, err)
	require.Equal(t, int64(10), gotFS.GetPageId())

	require.NoError(t, fsRepo.Delete(ctx, sub.GetId()))

	// SearchSynonymRepo
	synRepo := NewSearchSynonymRepo(bctx, entClient)
	syn, err := synRepo.Create(ctx, 0, &contentV1.SearchSynonym{
		Term:     "CMS",
		Synonyms: []string{"内容管理", "建站"},
		Enabled:  trans.Ptr(true),
	})
	require.NoError(t, err)
	require.NotZero(t, syn.GetId())

	sList, err := synRepo.List(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, sList)

	termMap := synRepo.EnabledTermMap(ctx, 0)
	require.NotEmpty(t, termMap)

	expanded := synRepo.ExpandQuery(ctx, 0, "CMS")
	require.NotEmpty(t, expanded)

	require.NoError(t, synRepo.Delete(ctx, syn.GetId()))
}
