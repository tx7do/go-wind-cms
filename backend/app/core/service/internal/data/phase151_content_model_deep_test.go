package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestContentModelDeep_Phase151(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	sysCtx := enttest.NewSystemContext(context.Background())
	t5Ctx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(1, 5, 0, "", identityV1.DataScope_ALL))
	t9Ctx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(1, 9, 0, "", identityV1.DataScope_ALL))

	repo := NewContentModelRepo(bctx, entClient)

	// Nil guards
	_, err := repo.Create(t5Ctx, nil)
	require.Error(t, err)
	_, err = repo.Update(t5Ctx, nil)
	require.Error(t, err)
	require.Error(t, repo.Delete(t5Ctx, nil))

	// Create in tenant 5 with fields & translations
	created, err := repo.Create(t5Ctx, &contentV1.CreateContentModelRequest{
		Data: &contentV1.ContentModel{
			Name:        trans.Ptr("Product 151"),
			Code:        trans.Ptr("product_151"),
			Description: trans.Ptr("desc"),
			SortOrder:   trans.Ptr(uint32(1)),
			Fields: []*contentV1.FieldDefinition{
				{
					Name:       trans.Ptr("sku"),
					Label:      trans.Ptr("SKU"),
					Type:       contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum(),
					IsRequired: trans.Ptr(true),
					SortOrder:  trans.Ptr(uint32(1)),
				},
			},
			Translations: []*contentV1.ContentModelTranslation{
				{
					LanguageCode: trans.Ptr("zh-CN"),
					Name:         trans.Ptr("产品"),
					Description:  trans.Ptr("产品模型"),
				},
			},
		},
	})
	require.NoError(t, err)
	mid := created.GetId()

	// Cross-tenant Get/Update/Delete must return NotFound
	_, err = repo.Get(t9Ctx, &contentV1.GetContentModelRequest{QueryBy: &contentV1.GetContentModelRequest_Id{Id: mid}})
	require.Error(t, err)
	_, err = repo.Update(t9Ctx, &contentV1.UpdateContentModelRequest{Id: mid, Data: &contentV1.ContentModel{Name: trans.Ptr("hack")}})
	require.Error(t, err)
	require.Error(t, repo.Delete(t9Ctx, &contentV1.DeleteContentModelRequest{QueryBy: &contentV1.DeleteContentModelRequest_Id{Id: mid}}))

	// Same-tenant Get by id & code
	got, err := repo.Get(t5Ctx, &contentV1.GetContentModelRequest{QueryBy: &contentV1.GetContentModelRequest_Id{Id: mid}})
	require.NoError(t, err)
	require.Equal(t, "Product 151", got.GetName())

	gotCode, err := repo.Get(t5Ctx, &contentV1.GetContentModelRequest{QueryBy: &contentV1.GetContentModelRequest_Code{Code: "product_151"}})
	require.NoError(t, err)
	require.Equal(t, mid, gotCode.GetId())

	// Same-tenant Update replacing fields & translations
	updated, err := repo.Update(t5Ctx, &contentV1.UpdateContentModelRequest{
		Id: mid,
		Data: &contentV1.ContentModel{
			Name: trans.Ptr("Product 151 Updated"),
			Fields: []*contentV1.FieldDefinition{
				{
					Name:      trans.Ptr("price"),
					Label:     trans.Ptr("Price"),
					Type:      contentV1.FieldDefinition_FIELD_TYPE_NUMBER.Enum(),
					SortOrder: trans.Ptr(uint32(2)),
				},
			},
			Translations: []*contentV1.ContentModelTranslation{
				{
					LanguageCode: trans.Ptr("en-US"),
					Name:         trans.Ptr("Product"),
				},
			},
		},
	})
	require.NoError(t, err)
	require.Equal(t, "Product 151 Updated", updated.GetName())

	// Same-tenant cascade Delete
	require.NoError(t, repo.Delete(t5Ctx, &contentV1.DeleteContentModelRequest{QueryBy: &contentV1.DeleteContentModelRequest_Id{Id: mid}}))

	// Platform context Delete missing
	require.Error(t, repo.Delete(sysCtx, &contentV1.DeleteContentModelRequest{QueryBy: &contentV1.DeleteContentModelRequest_Id{Id: 99999}}))
}
