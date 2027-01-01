package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestPostServiceNativeSqlite_CRUDVersionsAndTranslations(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	cmRepo := data.NewContentModelRepo(bctx, entClient)
	pvRepo := data.NewPostVersionRepo(bctx, entClient)
	rlRepo := data.NewReviewLogRepo(bctx, entClient)
	svc := NewPostService(bctx, postRepo, nil, nil, cmRepo, pvRepo, nil, nil, nil, nil, nil, rlRepo, nil)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := svc.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Code:       trans.Ptr("svc-post-1"),
			Status:     contentV1.Post_POST_STATUS_DRAFT.Enum(),
			EditorType: contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("服务文章"), Slug: trans.Ptr("svc-post-1"), Content: trans.Ptr("正文")},
			},
		},
	})
	require.NoError(t, err)
	postID := created.GetId()
	require.NotZero(t, postID)

	got, err := svc.Get(ctx, &contentV1.GetPostRequest{
		QueryBy: &contentV1.GetPostRequest_Id{Id: postID},
		Locale:  trans.Ptr("zh-CN"),
	})
	require.NoError(t, err)
	require.Equal(t, "svc-post-1", got.GetCode())

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	_, err = svc.Update(ctx, &contentV1.UpdatePostRequest{
		Id:         postID,
		Data:       &contentV1.Post{Code: trans.Ptr("svc-post-1-v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"code"}},
	})
	require.NoError(t, err)

	// Translations
	trEx, err := svc.TranslationExists(ctx, &contentV1.PostTranslationExistsRequest{PostId: postID, LanguageCode: "en-US"})
	require.NoError(t, err)
	require.False(t, trEx.GetExists())

	tr, err := svc.CreateTranslation(ctx, &contentV1.CreatePostTranslationRequest{
		PostId: postID,
		Data:   &contentV1.PostTranslation{LanguageCode: trans.Ptr("en-US"), Title: trans.Ptr("Svc Post"), Slug: trans.Ptr("svc-post-en")},
	})
	require.NoError(t, err)

	_, err = svc.GetTranslation(ctx, &contentV1.GetPostRequest{QueryBy: &contentV1.GetPostRequest_Id{Id: postID}, Locale: trans.Ptr("en-US")})
	require.NoError(t, err)

	_, err = svc.UpdateTranslation(ctx, &contentV1.UpdatePostTranslationRequest{
		Id:         tr.GetId(),
		Data:       &contentV1.PostTranslation{PostId: trans.Ptr(postID), LanguageCode: trans.Ptr("en-US"), Title: trans.Ptr("Svc Post v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	})
	require.NoError(t, err)

	_, err = svc.DeleteTranslation(ctx, &contentV1.DeletePostTranslationRequest{QueryBy: &contentV1.DeletePostTranslationRequest_Id{Id: tr.GetId()}})
	require.NoError(t, err)

	// Versions
	versions, err := svc.ListVersions(ctx, &contentV1.ListPostVersionsRequest{PostId: postID})
	require.NoError(t, err)
	if len(versions.GetItems()) > 0 {
		vID := versions.GetItems()[0].GetId()
		vGot, err := svc.GetVersion(ctx, &contentV1.GetPostVersionRequest{Id: vID})
		require.NoError(t, err)
		require.Equal(t, vID, vGot.GetId())
	}

	// Delete
	_, err = svc.Delete(ctx, &contentV1.DeletePostRequest{QueryBy: &contentV1.DeletePostRequest_Id{Id: postID}})
	require.NoError(t, err)
}

func TestPageServiceNativeSqlite_CRUDVersionsAndTranslations(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	pageRepo := data.NewPageRepo(bctx, entClient, data.NewPageTranslationRepo(bctx, entClient), data.NewSectionRepo(bctx, entClient, data.NewSectionTranslationRepo(bctx, entClient)))
	cmRepo := data.NewContentModelRepo(bctx, entClient)
	pgvRepo := data.NewPageVersionRepo(bctx, entClient)
	rlRepo := data.NewReviewLogRepo(bctx, entClient)
	svc := NewPageService(bctx, pageRepo, cmRepo, pgvRepo, nil, nil, nil, nil, nil, rlRepo, nil)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := svc.Create(ctx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Slug:       trans.Ptr("svc-page"),
			Status:     contentV1.Page_PAGE_STATUS_DRAFT.Enum(),
			Type:       contentV1.Page_PAGE_TYPE_CUSTOM.Enum(),
			EditorType: contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("服务页面"), Slug: trans.Ptr("svc-page")},
			},
		},
	})
	require.NoError(t, err)
	pageID := created.GetId()

	got, err := svc.Get(ctx, &contentV1.GetPageRequest{QueryBy: &contentV1.GetPageRequest_Id{Id: pageID}, Locale: trans.Ptr("zh-CN")})
	require.NoError(t, err)
	require.Equal(t, "svc-page", got.GetSlug())

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	_, err = svc.Update(ctx, &contentV1.UpdatePageRequest{
		Id:         pageID,
		Data:       &contentV1.Page{Slug: trans.Ptr("svc-page-v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"slug"}},
	})
	require.NoError(t, err)

	// Translations
	trEx, err := svc.TranslationExists(ctx, &contentV1.PageTranslationExistsRequest{PageId: pageID, LanguageCode: "en-US"})
	require.NoError(t, err)
	require.False(t, trEx.GetExists())

	tr, err := svc.CreateTranslation(ctx, &contentV1.CreatePageTranslationRequest{
		PageId: pageID,
		Data:   &contentV1.PageTranslation{LanguageCode: trans.Ptr("en-US"), Title: trans.Ptr("Svc Page"), Slug: trans.Ptr("svc-page-en")},
	})
	require.NoError(t, err)

	_, err = svc.GetTranslation(ctx, &contentV1.GetPageRequest{QueryBy: &contentV1.GetPageRequest_Id{Id: pageID}, Locale: trans.Ptr("en-US")})
	require.NoError(t, err)

	_, err = svc.UpdateTranslation(ctx, &contentV1.UpdatePageTranslationRequest{
		Id:         tr.GetId(),
		Data:       &contentV1.PageTranslation{PageId: trans.Ptr(pageID), LanguageCode: trans.Ptr("en-US"), Title: trans.Ptr("Svc Page v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	})
	require.NoError(t, err)

	_, err = svc.DeleteTranslation(ctx, &contentV1.DeletePageTranslationRequest{QueryBy: &contentV1.DeletePageTranslationRequest_Id{Id: tr.GetId()}})
	require.NoError(t, err)

	// Versions
	versions, err := svc.ListVersions(ctx, &contentV1.ListPageVersionsRequest{PageId: pageID})
	require.NoError(t, err)
	if len(versions.GetItems()) > 0 {
		vID := versions.GetItems()[0].GetId()
		vGot, err := svc.GetVersion(ctx, &contentV1.GetPageVersionRequest{Id: vID})
		require.NoError(t, err)
		require.Equal(t, vID, vGot.GetId())
	}

	_, err = svc.Delete(ctx, &contentV1.DeletePageRequest{QueryBy: &contentV1.DeletePageRequest_Id{Id: pageID}})
	require.NoError(t, err)
}

func TestContentModelServiceNativeSqlite_CRUDAndComponents(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	cmRepo := data.NewContentModelRepo(bctx, entClient)
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	pageRepo := data.NewPageRepo(bctx, entClient, data.NewPageTranslationRepo(bctx, entClient), data.NewSectionRepo(bctx, entClient, data.NewSectionTranslationRepo(bctx, entClient)))
	svc := NewContentModelService(bctx, cmRepo, postRepo, pageRepo)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := svc.Create(ctx, &contentV1.CreateContentModelRequest{
		Data: &contentV1.ContentModel{
			Name: trans.Ptr("Product"),
			Code: trans.Ptr("product"),
			Fields: []*contentV1.FieldDefinition{
				{Name: trans.Ptr("sku"), Type: contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum(), Label: trans.Ptr("SKU")},
			},
		},
	})
	require.NoError(t, err)
	id := created.GetId()

	got, err := svc.Get(ctx, &contentV1.GetContentModelRequest{QueryBy: &contentV1.GetContentModelRequest_Id{Id: id}})
	require.NoError(t, err)
	require.Equal(t, "product", got.GetCode())

	cnt, err := svc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), cnt.GetCount())

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	fds, err := svc.ListFieldDefinitions(ctx, &contentV1.ListFieldDefinitionsRequest{ContentModelId: id})
	require.NoError(t, err)
	require.Len(t, fds.GetItems(), 1)

	_, err = svc.Update(ctx, &contentV1.UpdateContentModelRequest{
		Id:         id,
		Data:       &contentV1.ContentModel{Name: trans.Ptr("Product v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	comp, err := svc.CreateComponentDefinition(ctx, &contentV1.CreateComponentDefinitionRequest{
		Data: &contentV1.ComponentDefinition{Name: trans.Ptr("Banner"), Code: trans.Ptr("banner")},
	})
	require.NoError(t, err)
	compID := comp.GetId()

	_, err = svc.GetComponentDefinition(ctx, &contentV1.GetComponentDefinitionRequest{Id: compID})
	require.NoError(t, err)

	_, err = svc.ListComponentDefinitions(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)

	_, err = svc.SaveComponentFieldDefinitions(ctx, &contentV1.SaveComponentFieldDefinitionsRequest{
		ComponentId: compID,
		Fields:      []*contentV1.FieldDefinition{{Name: trans.Ptr("heading"), Type: contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum()}},
	})
	require.NoError(t, err)

	_, err = svc.UpdateComponentDefinition(ctx, &contentV1.UpdateComponentDefinitionRequest{
		Id:   compID,
		Data: &contentV1.ComponentDefinition{Name: trans.Ptr("Banner v2"), Code: trans.Ptr("banner")},
	})
	require.NoError(t, err)

	_, err = svc.DeleteComponentDefinition(ctx, &contentV1.DeleteComponentDefinitionRequest{Id: compID})
	require.NoError(t, err)

	_, err = svc.Delete(ctx, &contentV1.DeleteContentModelRequest{QueryBy: &contentV1.DeleteContentModelRequest_Id{Id: id}})
	require.NoError(t, err)
}

func TestMediaAssetServiceNativeSqlite_CRUD(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	maRepo := data.NewMediaAssetRepo(bctx, entClient, data.NewMediaVariantRepo(bctx, entClient))
	refRepo := data.NewContentReferenceRepo(bctx, entClient)
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	pageRepo := data.NewPageRepo(bctx, entClient, data.NewPageTranslationRepo(bctx, entClient), data.NewSectionRepo(bctx, entClient, data.NewSectionTranslationRepo(bctx, entClient)))
	svc := NewMediaAssetService(bctx, maRepo, refRepo, postRepo, pageRepo, nil)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := svc.Create(ctx, &mediaV1.CreateMediaAssetRequest{
		Data: &mediaV1.MediaAsset{
			Type:        mediaV1.MediaAsset_ASSET_TYPE_IMAGE.Enum(),
			Filename:    trans.Ptr("logo.png"),
			MimeType:    trans.Ptr("image/png"),
			Size:        trans.Ptr(uint64(1024)),
			StoragePath: trans.Ptr("images/logo.png"),
			FileHash:    trans.Ptr("sha256:logo"),
		},
	})
	require.NoError(t, err)
	id := created.GetId()

	got, err := svc.Get(ctx, &mediaV1.GetMediaAssetRequest{Id: id})
	require.NoError(t, err)
	require.Equal(t, "logo.png", got.GetFilename())

	byHash, err := svc.FindByHash(ctx, &mediaV1.FindMediaAssetByHashRequest{FileHash: trans.Ptr("sha256:logo")})
	require.NoError(t, err)
	require.NotNil(t, byHash.GetAsset())

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	_, err = svc.ListDuplicatedMediaAssets(ctx, &mediaV1.ListDuplicatedMediaAssetsRequest{Limit: trans.Ptr(uint32(10))})
	require.NoError(t, err)

	_, err = svc.ListMediaAssetReferences(ctx, &mediaV1.ListMediaAssetReferencesRequest{MediaAssetId: id})
	require.NoError(t, err)

	_, err = svc.Update(ctx, &mediaV1.UpdateMediaAssetRequest{
		Id:         id,
		Data:       &mediaV1.MediaAsset{AltText: trans.Ptr("Brand logo")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"alt_text"}},
	})
	require.NoError(t, err)

	_, err = svc.Delete(ctx, &mediaV1.DeleteMediaAssetRequest{QueryBy: &mediaV1.DeleteMediaAssetRequest_Id{Id: id}})
	require.NoError(t, err)
}
