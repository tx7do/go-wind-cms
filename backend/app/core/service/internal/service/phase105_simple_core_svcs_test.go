package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	commentV1 "go-wind-cms/api/gen/go/comment/service/v1"
	configV1 "go-wind-cms/api/gen/go/config/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	dictV1 "go-wind-cms/api/gen/go/dict/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestSimpleCoreServices_Phase105(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. ConfigService (seeds defaults on NewConfigService)
	cfgRepo := data.NewConfigRepo(bctx, entClient, nil)
	cfgSvc := NewConfigService(bctx, cfgRepo)
	_, err := cfgSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = cfgSvc.Create(ctx, &configV1.CreateConfigRequest{Data: &configV1.Config{Key: trans.Ptr("   ")}})
	require.Error(t, err)
	_, err = cfgSvc.Update(ctx, nil)
	require.Error(t, err)
	_, err = cfgSvc.Delete(ctx, nil)
	require.Error(t, err)
	_, err = cfgSvc.Create(ctx, &configV1.CreateConfigRequest{
		Data: &configV1.Config{Key: trans.Ptr("k.phase105"), Value: trans.Ptr("v1")},
	})
	require.NoError(t, err)
	cfgList, err := cfgSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.NotEmpty(t, cfgList.GetItems())

	// 2. CategoryService
	ctRepo := data.NewCategoryTranslationRepo(bctx, entClient)
	catRepo := data.NewCategoryRepo(bctx, entClient, ctRepo)
	cmRepo := data.NewContentModelRepo(bctx, entClient)
	catSvc := NewCategoryService(bctx, catRepo, cmRepo)
	cat, err := catSvc.Create(ctx, &contentV1.CreateCategoryRequest{
		Data: &contentV1.Category{
			Code:   trans.Ptr("cat-svc-105"),
			Status: contentV1.Category_CATEGORY_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Cat Svc 105")},
			},
		},
	})
	require.NoError(t, err)
	_, err = catSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = catSvc.Get(ctx, &contentV1.GetCategoryRequest{QueryBy: &contentV1.GetCategoryRequest_Id{Id: cat.GetId()}})
	require.NoError(t, err)
	_, err = catSvc.Update(ctx, &contentV1.UpdateCategoryRequest{
		Id:   cat.GetId(),
		Data: &contentV1.Category{Code: trans.Ptr("cat-svc-105-u"), CustomFields: map[string]string{"a": "b"}},
	})
	require.Error(t, err)
	_, err = catSvc.Update(ctx, &contentV1.UpdateCategoryRequest{
		Id:   cat.GetId(),
		Data: &contentV1.Category{Code: trans.Ptr("cat-svc-105-u")},
	})
	require.NoError(t, err)
	ex, err := catSvc.TranslationExists(ctx, &contentV1.CategoryTranslationExistsRequest{CategoryId: cat.GetId(), LanguageCode: "en"})
	require.NoError(t, err)
	require.True(t, ex.GetExists())
	_, err = catSvc.GetTranslation(ctx, &contentV1.GetCategoryRequest{QueryBy: &contentV1.GetCategoryRequest_Id{Id: cat.GetId()}, Locale: trans.Ptr("en")})
	require.NoError(t, err)
	catTr, err := catSvc.CreateTranslation(ctx, &contentV1.CreateCategoryTranslationRequest{
		CategoryId: cat.GetId(),
		Data:       &contentV1.CategoryTranslation{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("分类 105")},
	})
	require.NoError(t, err)
	_, err = catSvc.UpdateTranslation(ctx, &contentV1.UpdateCategoryTranslationRequest{
		Id:   catTr.GetId(),
		Data: &contentV1.CategoryTranslation{CategoryId: trans.Ptr(cat.GetId()), LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("分类 105 u")},
	})
	require.NoError(t, err)
	_, err = catSvc.DeleteTranslation(ctx, &contentV1.DeleteCategoryTranslationRequest{
		QueryBy: &contentV1.DeleteCategoryTranslationRequest_Identifier{Identifier: &contentV1.CategoryTranslationIdentifier{CategoryId: cat.GetId(), LanguageCode: "zh-CN"}},
	})
	require.NoError(t, err)
	_, err = catSvc.Delete(ctx, &contentV1.DeleteCategoryRequest{QueryBy: &contentV1.DeleteCategoryRequest_Id{Id: cat.GetId()}})
	require.NoError(t, err)

	// 3. TagService
	ttRepo := data.NewTagTranslationRepo(bctx, entClient)
	tagRepo := data.NewTagRepo(bctx, entClient, ttRepo)
	tagSvc := NewTagService(bctx, tagRepo)
	tag, err := tagSvc.Create(ctx, &contentV1.CreateTagRequest{
		Data: &contentV1.Tag{
			Code:   trans.Ptr("tag-svc-105"),
			Status: contentV1.Tag_TAG_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.TagTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Tag Svc 105")},
			},
		},
	})
	require.NoError(t, err)
	_, err = tagSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = tagSvc.Get(ctx, &contentV1.GetTagRequest{QueryBy: &contentV1.GetTagRequest_Id{Id: tag.GetId()}})
	require.NoError(t, err)
	_, err = tagSvc.Update(ctx, &contentV1.UpdateTagRequest{Id: tag.GetId(), Data: &contentV1.Tag{Code: trans.Ptr("tag-svc-105-u")}})
	require.NoError(t, err)
	tex, err := tagSvc.TranslationExists(ctx, &contentV1.TagTranslationExistsRequest{TagId: tag.GetId(), LanguageCode: "en"})
	require.NoError(t, err)
	require.True(t, tex.GetExists())
	_, err = tagSvc.GetTranslation(ctx, &contentV1.GetTagRequest{QueryBy: &contentV1.GetTagRequest_Id{Id: tag.GetId()}, Locale: trans.Ptr("en")})
	require.NoError(t, err)
	_, err = tagSvc.CreateTranslation(ctx, &contentV1.CreateTagTranslationRequest{
		TagId: tag.GetId(),
		Data:  &contentV1.TagTranslation{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("标签 105")},
	})
	require.NoError(t, err)
	_, err = tagSvc.DeleteTranslation(ctx, &contentV1.DeleteTagTranslationRequest{
		QueryBy: &contentV1.DeleteTagTranslationRequest_Identifier{Identifier: &contentV1.TagTranslationIdentifier{TagId: tag.GetId(), LanguageCode: "zh-CN"}},
	})
	require.NoError(t, err)
	_, err = tagSvc.Delete(ctx, &contentV1.DeleteTagRequest{QueryBy: &contentV1.DeleteTagRequest_Id{Id: tag.GetId()}})
	require.NoError(t, err)

	// 4. CommentService
	cmtRepo := data.NewCommentRepo(bctx, entClient)
	cmtSvc := NewCommentService(bctx, cmtRepo, nil, cfgRepo, nil)
	cmt, err := cmtSvc.Create(ctx, &commentV1.CreateCommentRequest{
		Data: &commentV1.Comment{
			Content:     trans.Ptr("Nice post!"),
			ContentType: commentV1.Comment_CONTENT_TYPE_POST.Enum(),
			ObjectId:    trans.Ptr(int64(1)),
		},
	})
	require.NoError(t, err)
	_, err = cmtSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = cmtSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = cmtSvc.Get(ctx, &commentV1.GetCommentRequest{Id: cmt.GetId()})
	require.NoError(t, err)
	_, err = cmtSvc.Update(ctx, &commentV1.UpdateCommentRequest{Id: cmt.GetId(), Data: &commentV1.Comment{Content: trans.Ptr("Edited")}})
	require.NoError(t, err)
	_, err = cmtSvc.Delete(ctx, &commentV1.DeleteCommentRequest{QueryBy: &commentV1.DeleteCommentRequest_Id{Id: cmt.GetId()}})
	require.NoError(t, err)

	// 5. DictTypeService & DictEntryService & LanguageService
	dtRepo := data.NewDictTypeRepo(bctx, entClient, nil)
	dtSvc := NewDictTypeService(bctx, dtRepo)
	_, err = dtSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = dtSvc.Update(ctx, nil)
	require.Error(t, err)
	_, err = dtSvc.Create(ctx, &dictV1.CreateDictTypeRequest{Data: &dictV1.DictType{TypeCode: trans.Ptr("dt-105")}})
	require.NoError(t, err)
	_, err = dtSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = dtSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)

	deRepo := data.NewDictEntryRepo(bctx, entClient, nil)
	deSvc := NewDictEntryService(bctx, deRepo)
	_, err = deSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = deSvc.Update(ctx, nil)
	require.Error(t, err)
	_, err = deSvc.ListByTypeCode(ctx, &dictV1.ListDictEntryByTypeCodeRequest{})
	require.Error(t, err)
	_, err = deSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = deSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)

	langRepo := data.NewLanguageRepo(bctx, entClient)
	langSvc := NewLanguageService(bctx, langRepo)
	_, err = langSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = langSvc.Update(ctx, nil)
	require.Error(t, err)
	_, err = langSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = langSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
}
