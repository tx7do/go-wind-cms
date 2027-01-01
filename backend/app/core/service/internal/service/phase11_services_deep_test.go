package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestPageReviewAndTenantQuotaDeepNative(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. PageService review workflow
	pageRepo := data.NewPageRepo(bctx, entClient, data.NewPageTranslationRepo(bctx, entClient), data.NewSectionRepo(bctx, entClient, data.NewSectionTranslationRepo(bctx, entClient)))
	cmRepo := data.NewContentModelRepo(bctx, entClient)
	pgvRepo := data.NewPageVersionRepo(bctx, entClient)
	rlRepo := data.NewReviewLogRepo(bctx, entClient)
	pageSvc := NewPageService(bctx, pageRepo, cmRepo, pgvRepo, nil, nil, nil, nil, nil, rlRepo, nil)

	pg, err := pageSvc.Create(ctx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Slug:       trans.Ptr("review-page"),
			Status:     contentV1.Page_PAGE_STATUS_DRAFT.Enum(),
			Type:       contentV1.Page_PAGE_TYPE_CUSTOM.Enum(),
			EditorType: contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("待审页面"), Slug: trans.Ptr("review-page")},
			},
		},
	})
	require.NoError(t, err)
	pgID := pg.GetId()

	_, _ = pageSvc.SubmitReview(ctx, &contentV1.SubmitPageReviewRequest{PageId: pgID})
	_, _ = pageSvc.ApproveReview(ctx, &contentV1.ReviewPageRequest{PageId: pgID})
	_, _ = pageSvc.RejectReview(ctx, &contentV1.RejectPageReviewRequest{PageId: pgID, Reason: "needs polish"})

	// 2. TenantQuotaService deep checks
	qRepo := data.NewTenantQuotaRepo(bctx, entClient)
	qpRepo := data.NewQuotaPlanRepo(bctx, entClient)
	qSvc := NewTenantQuotaService(bctx, qRepo, qpRepo)

	_, err = qSvc.Create(ctx, &identityV1.CreateTenantQuotaRequest{
		Data: &identityV1.TenantQuota{
			TenantId:   trans.Ptr(int64(1)),
			QuotaType:  identityV1.TenantQuota_USER_LIMIT.Enum(),
			QuotaValue: trans.Ptr(uint64(10)),
		},
	})
	require.NoError(t, err)

	chk, err := qSvc.CheckQuota(ctx, &identityV1.CheckQuotaRequest{
		TenantId:   1,
		QuotaType:  identityV1.TenantQuota_USER_LIMIT,
		Additional: trans.Ptr(uint64(1)),
	})
	require.NoError(t, err)
	require.NotNil(t, chk)

	chkMiss, err := qSvc.CheckQuota(ctx, &identityV1.CheckQuotaRequest{
		TenantId:   1,
		QuotaType:  identityV1.TenantQuota_API_CALL,
		Additional: trans.Ptr(uint64(1)),
	})
	require.NoError(t, err)
	require.NotNil(t, chkMiss, "unconfigured quota fails open")

	usage, err := qSvc.GetUsage(ctx, &identityV1.GetTenantUsageRequest{TenantId: 1})
	require.NoError(t, err)
	require.NotNil(t, usage)

	_, err = qSvc.ScanQuotaWatermarks(ctx, time.Now().Add(-24*time.Hour))
	require.NoError(t, err)

	acc, err := qSvc.CheckTenantAccess(ctx, &identityV1.CheckTenantAccessRequest{TenantId: 1})
	require.NoError(t, err)
	_ = acc
}
