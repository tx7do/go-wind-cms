package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	webhookV1 "go-wind-cms/api/gen/go/webhook/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func testSvcBootstrapCtx() *bootstrap.Context {
	return bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
}

func TestCategoryServiceSqlite_CRUDAndTranslations(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	catRepo := data.NewCategoryRepo(bctx, entClient, data.NewCategoryTranslationRepo(bctx, entClient))
	cmRepo := data.NewContentModelRepo(bctx, entClient)
	svc := NewCategoryService(bctx, catRepo, cmRepo)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := svc.Create(ctx, &contentV1.CreateCategoryRequest{
		Data: &contentV1.Category{
			Code:   trans.Ptr("svc-cat"),
			Status: contentV1.Category_CATEGORY_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("服务分类"), Slug: trans.Ptr("svc-cat")},
			},
		},
	})
	require.NoError(t, err)
	id := created.GetId()

	got, err := svc.Get(ctx, &contentV1.GetCategoryRequest{
		QueryBy: &contentV1.GetCategoryRequest_Id{Id: id},
		Locale:  trans.Ptr("zh-CN"),
	})
	require.NoError(t, err)
	require.Equal(t, "svc-cat", got.GetCode())

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	_, err = svc.Update(ctx, &contentV1.UpdateCategoryRequest{
		Id:         id,
		Data:       &contentV1.Category{Code: trans.Ptr("svc-cat-2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"code"}},
	})
	require.NoError(t, err)

	trExists, err := svc.TranslationExists(ctx, &contentV1.CategoryTranslationExistsRequest{
		CategoryId:   id,
		LanguageCode: "en-US",
	})
	require.NoError(t, err)
	require.False(t, trExists.GetExists())

	tr, err := svc.CreateTranslation(ctx, &contentV1.CreateCategoryTranslationRequest{
		CategoryId: id,
		Data:       &contentV1.CategoryTranslation{LanguageCode: trans.Ptr("en-US"), Name: trans.Ptr("Svc Cat"), Slug: trans.Ptr("svc-cat-en")},
	})
	require.NoError(t, err)

	_, err = svc.GetTranslation(ctx, &contentV1.GetCategoryRequest{
		QueryBy: &contentV1.GetCategoryRequest_Id{Id: id},
		Locale:  trans.Ptr("en-US"),
	})
	require.NoError(t, err)

	_, err = svc.UpdateTranslation(ctx, &contentV1.UpdateCategoryTranslationRequest{
		Id:         tr.GetId(),
		Data:       &contentV1.CategoryTranslation{CategoryId: trans.Ptr(id), LanguageCode: trans.Ptr("en-US"), Name: trans.Ptr("Svc Cat v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = svc.DeleteTranslation(ctx, &contentV1.DeleteCategoryTranslationRequest{
		QueryBy: &contentV1.DeleteCategoryTranslationRequest_Id{Id: tr.GetId()},
	})
	require.NoError(t, err)

	_, err = svc.Delete(ctx, &contentV1.DeleteCategoryRequest{
		QueryBy: &contentV1.DeleteCategoryRequest_Id{Id: id},
	})
	require.NoError(t, err)
}

func TestTagServiceSqlite_CRUDAndTranslations(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	tagRepo := data.NewTagRepo(bctx, entClient, data.NewTagTranslationRepo(bctx, entClient))
	svc := NewTagService(bctx, tagRepo)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := svc.Create(ctx, &contentV1.CreateTagRequest{
		Data: &contentV1.Tag{
			Code:   trans.Ptr("svc-tag"),
			Status: contentV1.Tag_TAG_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.TagTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("服务标签"), Slug: trans.Ptr("svc-tag")},
			},
		},
	})
	require.NoError(t, err)
	id := created.GetId()

	got, err := svc.Get(ctx, &contentV1.GetTagRequest{
		QueryBy: &contentV1.GetTagRequest_Id{Id: id},
		Locale:  trans.Ptr("zh-CN"),
	})
	require.NoError(t, err)
	require.Equal(t, "svc-tag", got.GetCode())

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	_, err = svc.Update(ctx, &contentV1.UpdateTagRequest{
		Id:         id,
		Data:       &contentV1.Tag{Code: trans.Ptr("svc-tag-2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"code"}},
	})
	require.NoError(t, err)

	trExists, err := svc.TranslationExists(ctx, &contentV1.TagTranslationExistsRequest{
		TagId:        id,
		LanguageCode: "en-US",
	})
	require.NoError(t, err)
	require.False(t, trExists.GetExists())

	tr, err := svc.CreateTranslation(ctx, &contentV1.CreateTagTranslationRequest{
		TagId: id,
		Data:  &contentV1.TagTranslation{LanguageCode: trans.Ptr("en-US"), Name: trans.Ptr("Svc Tag"), Slug: trans.Ptr("svc-tag-en")},
	})
	require.NoError(t, err)

	_, err = svc.GetTranslation(ctx, &contentV1.GetTagRequest{
		QueryBy: &contentV1.GetTagRequest_Id{Id: id},
		Locale:  trans.Ptr("en-US"),
	})
	require.NoError(t, err)

	_, err = svc.UpdateTranslation(ctx, &contentV1.UpdateTagTranslationRequest{
		Id:         tr.GetId(),
		Data:       &contentV1.TagTranslation{TagId: trans.Ptr(id), LanguageCode: trans.Ptr("en-US"), Name: trans.Ptr("Svc Tag v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = svc.DeleteTranslation(ctx, &contentV1.DeleteTagTranslationRequest{
		QueryBy: &contentV1.DeleteTagTranslationRequest_Id{Id: tr.GetId()},
	})
	require.NoError(t, err)

	_, err = svc.Delete(ctx, &contentV1.DeleteTagRequest{
		QueryBy: &contentV1.DeleteTagRequest_Id{Id: id},
	})
	require.NoError(t, err)
}

func TestSiteServiceSqlite_CRUD(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	svc := NewSiteService(bctx, data.NewSiteRepo(bctx, entClient))
	ctx := enttest.NewSystemContext(context.Background())

	created, err := svc.Create(ctx, &siteV1.CreateSiteRequest{
		Data: &siteV1.Site{
			Name:          trans.Ptr("Docs Site"),
			Slug:          trans.Ptr("docs"),
			Domain:        trans.Ptr("docs.example.com"),
			DefaultLocale: trans.Ptr("zh-CN"),
			Status:        siteV1.Site_SITE_STATUS_ACTIVE.Enum(),
		},
	})
	require.NoError(t, err)
	id := created.GetId()

	got, err := svc.Get(ctx, &siteV1.GetSiteRequest{Id: id})
	require.NoError(t, err)
	require.Equal(t, "Docs Site", got.GetName())

	byDom, err := svc.GetSiteByDomain(ctx, &siteV1.GetSiteByDomainRequest{Domain: "docs.example.com"})
	require.NoError(t, err)
	require.Equal(t, id, byDom.GetId())

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	_, err = svc.Update(ctx, &siteV1.UpdateSiteRequest{
		Id:         id,
		Data:       &siteV1.Site{Name: trans.Ptr("Docs v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = svc.Delete(ctx, &siteV1.DeleteSiteRequest{QueryBy: &siteV1.DeleteSiteRequest_Id{Id: id}})
	require.NoError(t, err)
}

func TestRedirectServiceSqlite_CRUD(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	svc := NewRedirectService(bctx, data.NewRedirectRepo(bctx, entClient))
	ctx := enttest.NewSystemContext(context.Background())

	created, err := svc.Create(ctx, &contentV1.CreateRedirectRequest{
		Data: &contentV1.Redirect{
			FromPath:   trans.Ptr("/a"),
			ToUrl:      trans.Ptr("/b"),
			StatusCode: trans.Ptr(uint32(301)),
			Enabled:    trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	id := created.GetId()

	got, err := svc.Get(ctx, &contentV1.GetRedirectRequest{Id: id})
	require.NoError(t, err)
	require.Equal(t, "/a", got.GetFromPath())

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	_, err = svc.Update(ctx, &contentV1.UpdateRedirectRequest{
		Id:         id,
		Data:       &contentV1.Redirect{FromPath: trans.Ptr("/a"), ToUrl: trans.Ptr("/c"), StatusCode: trans.Ptr(uint32(302)), Enabled: trans.Ptr(false)},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"to_url", "status_code", "enabled"}},
	})
	require.NoError(t, err)

	_, err = svc.Delete(ctx, &contentV1.DeleteRedirectRequest{Id: id})
	require.NoError(t, err)
}

func TestExperimentServiceSqlite_CRUDAndStats(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	svc := NewExperimentService(bctx, data.NewExperimentRepo(bctx, entClient))
	ctx := enttest.NewSystemContext(context.Background())

	created, err := svc.Create(ctx, &contentV1.CreateExperimentRequest{
		Data: &contentV1.Experiment{
			Name:           trans.Ptr("Hero Test"),
			PageId:         trans.Ptr(int64(7)),
			AssignmentType: contentV1.Experiment_ASSIGNMENT_TYPE_RANDOM.Enum(),
			Variants: []*contentV1.ExperimentVariant{
				{Name: trans.Ptr("control"), Weight: trans.Ptr(int32(50))},
				{Name: trans.Ptr("b"), Weight: trans.Ptr(int32(50))},
			},
		},
	})
	require.NoError(t, err)
	id := created.GetId()

	got, err := svc.Get(ctx, &contentV1.GetExperimentRequest{Id: id})
	require.NoError(t, err)
	require.Equal(t, "Hero Test", got.GetName())

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	_, err = svc.SetStatus(ctx, &contentV1.SetExperimentStatusRequest{
		Id:     id,
		Status: contentV1.Experiment_EXPERIMENT_STATUS_RUNNING,
	})
	require.NoError(t, err)

	running, err := svc.ListRunningByPage(ctx, &contentV1.ListRunningExperimentsByPageRequest{PageId: 7})
	require.NoError(t, err)
	require.Len(t, running.GetItems(), 1)

	_, err = svc.RecordParticipant(ctx, &contentV1.RecordExperimentParticipantRequest{
		ExperimentId: id,
		VisitorHash:  "v1",
		VariantName:  "b",
	})
	require.NoError(t, err)

	_, err = svc.RecordExperimentConversion(ctx, &contentV1.RecordExperimentConversionRequest{
		ExperimentId: id,
		VisitorHash:  "v1",
	})
	require.NoError(t, err)

	stats, err := svc.GetVariantStats(ctx, &contentV1.GetExperimentVariantStatsRequest{ExperimentId: id})
	require.NoError(t, err)
	require.NotNil(t, stats)

	_, err = svc.Update(ctx, &contentV1.UpdateExperimentRequest{
		Id:   id,
		Data: &contentV1.Experiment{Name: trans.Ptr("Hero Test v2"), PageId: trans.Ptr(int64(7))},
	})
	require.NoError(t, err)

	_, err = svc.Delete(ctx, &contentV1.DeleteExperimentRequest{Id: id})
	require.NoError(t, err)
}

func TestWebhookServiceSqlite_CRUD(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	svc := NewWebhookService(bctx, data.NewWebhookRepo(bctx, entClient), nil)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := svc.Create(ctx, &webhookV1.CreateWebhookRequest{
		Data: &webhookV1.Webhook{
			Url:     trans.Ptr("https://example.com/wh"),
			Secret:  trans.Ptr("secret"),
			Events:  []string{"post.published"},
			Enabled: trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	id := created.GetId()

	got, err := svc.Get(ctx, &webhookV1.GetWebhookRequest{Id: id})
	require.NoError(t, err)
	require.Equal(t, "https://example.com/wh", got.GetUrl())

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	_, err = svc.Update(ctx, &webhookV1.UpdateWebhookRequest{
		Id:   id,
		Data: &webhookV1.Webhook{Url: trans.Ptr("https://example.com/wh-2"), Events: []string{"post.published"}, Enabled: trans.Ptr(false)},
	})
	require.NoError(t, err)

	delivs, err := svc.ListDeliveries(ctx, &webhookV1.ListWebhookDeliveriesRequest{WebhookId: id, Limit: uint32(10)})
	require.NoError(t, err)
	require.Empty(t, delivs.GetItems())

	_, err = svc.Delete(ctx, &webhookV1.DeleteWebhookRequest{Id: id})
	require.NoError(t, err)
}
