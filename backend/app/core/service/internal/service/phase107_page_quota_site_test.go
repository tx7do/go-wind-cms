package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestPageServiceFull_Phase107(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	pgTrRepo := data.NewPageTranslationRepo(bctx, entClient)
	secTrRepo := data.NewSectionTranslationRepo(bctx, entClient)
	secRepo := data.NewSectionRepo(bctx, entClient, secTrRepo)
	pageRepo := data.NewPageRepo(bctx, entClient, pgTrRepo, secRepo)
	pvRepo := data.NewPageVersionRepo(bctx, entClient)
	cmRepo := data.NewContentModelRepo(bctx, entClient)
	rlRepo := data.NewReviewLogRepo(bctx, entClient)
	cfgRepo := data.NewConfigRepo(bctx, entClient, nil)
	rp := NewReviewPolicy(bctx, cfgRepo, nil)
	svc := NewPageService(bctx, pageRepo, cmRepo, pvRepo, nil, nil, nil, nil, nil, rlRepo, rp)

	uCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(11, 0, 0, "", identityV1.DataScope_ALL))

	// Guards
	_, err := svc.ListVersions(uCtx, nil)
	require.Error(t, err)
	_, err = svc.GetVersion(uCtx, nil)
	require.Error(t, err)
	_, err = svc.RestoreVersion(uCtx, nil)
	require.Error(t, err)
	_, err = svc.SubmitReview(uCtx, nil)
	require.Error(t, err)
	_, err = svc.ApproveReview(uCtx, nil)
	require.Error(t, err)
	_, err = svc.RejectReview(uCtx, nil)
	require.Error(t, err)

	// Create draft page
	page, err := svc.Create(sysCtx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Status:   contentV1.Page_PAGE_STATUS_DRAFT.Enum(),
			AuthorId: trans.Ptr(int64(11)),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Page 107")},
			},
		},
	})
	require.NoError(t, err)

	// List / Get / Update
	_, err = svc.List(sysCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = svc.Get(sysCtx, &contentV1.GetPageRequest{QueryBy: &contentV1.GetPageRequest_Id{Id: page.GetId()}})
	require.NoError(t, err)
	_, err = svc.Update(sysCtx, &contentV1.UpdatePageRequest{
		Id:         page.GetId(),
		Data:       &contentV1.Page{Slug: trans.Ptr("page-107-upd")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"slug"}},
	})
	require.NoError(t, err)

	// CustomFields rejected without model
	_, err = svc.Update(sysCtx, &contentV1.UpdatePageRequest{
		Id:   page.GetId(),
		Data: &contentV1.Page{CustomFields: map[string]string{"x": "y"}},
	})
	require.Error(t, err)

	// Versions: List / Get / Restore
	vers, err := svc.ListVersions(sysCtx, &contentV1.ListPageVersionsRequest{PageId: page.GetId()})
	require.NoError(t, err)
	require.NotEmpty(t, vers.GetItems())
	v1, err := svc.GetVersion(sysCtx, &contentV1.GetPageVersionRequest{Id: vers.GetItems()[0].GetId()})
	require.NoError(t, err)
	require.NotEmpty(t, v1.GetContent())

	restored, err := svc.RestoreVersion(sysCtx, &contentV1.RestorePageVersionRequest{
		PageId:    page.GetId(),
		VersionId: v1.GetId(),
	})
	require.NoError(t, err)
	require.Equal(t, page.GetId(), restored.GetId())

	// Approve when not under review -> error
	_, err = svc.ApproveReview(uCtx, &contentV1.ReviewPageRequest{PageId: page.GetId()})
	require.Error(t, err)
	_, err = svc.RejectReview(uCtx, &contentV1.RejectPageReviewRequest{PageId: page.GetId()})
	require.Error(t, err)

	// SubmitReview -> in_progress=true
	_, err = svc.SubmitReview(uCtx, &contentV1.SubmitPageReviewRequest{PageId: page.GetId()})
	require.NoError(t, err)

	// Double submit rejected
	_, err = svc.SubmitReview(uCtx, &contentV1.SubmitPageReviewRequest{PageId: page.GetId()})
	require.Error(t, err)

	// Direct status change blocked while under review
	_, err = svc.Update(uCtx, &contentV1.UpdatePageRequest{
		Id:   page.GetId(),
		Data: &contentV1.Page{Status: contentV1.Page_PAGE_STATUS_PUBLISHED.Enum()},
	})
	require.Error(t, err)

	// Restore blocked while under review
	_, err = svc.RestoreVersion(uCtx, &contentV1.RestorePageVersionRequest{
		PageId:    page.GetId(),
		VersionId: v1.GetId(),
	})
	require.Error(t, err)

	// ApproveReview -> PUBLISHED
	approved, err := svc.ApproveReview(uCtx, &contentV1.ReviewPageRequest{PageId: page.GetId()})
	require.NoError(t, err)
	require.Equal(t, contentV1.Page_PAGE_STATUS_PUBLISHED, approved.GetStatus())

	// TranslationExists / DeleteTranslation / Delete
	ex, err := svc.TranslationExists(sysCtx, &contentV1.PageTranslationExistsRequest{PageId: page.GetId(), LanguageCode: "en"})
	require.NoError(t, err)
	require.True(t, ex.GetExists())
	_, err = svc.DeleteTranslation(sysCtx, &contentV1.DeletePageTranslationRequest{
		QueryBy: &contentV1.DeletePageTranslationRequest_Identifier{Identifier: &contentV1.PageTranslationIdentifier{PageId: page.GetId(), LanguageCode: "en"}},
	})
	require.NoError(t, err)

	// Fanout copy helper
	ft, fb := pageFanoutCopy(&contentV1.Page{}, "已发布")
	require.Contains(t, ft, "未命名页面")
	require.Contains(t, fb, "未命名页面")

	_, err = svc.Delete(sysCtx, &contentV1.DeletePageRequest{QueryBy: &contentV1.DeletePageRequest_Id{Id: page.GetId()}})
	require.NoError(t, err)
}

func TestTenantQuotaServiceFull_Phase107(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	qRepo := data.NewTenantQuotaRepo(bctx, entClient)
	qpRepo := data.NewQuotaPlanRepo(bctx, entClient)
	svc := NewTenantQuotaService(bctx, qRepo, qpRepo)
	im := &stubIMSender105{}
	svc.RegisterInternalMessages(im)

	// Guards
	_, err := svc.Get(sysCtx, nil)
	require.Error(t, err)
	_, err = svc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = svc.Update(sysCtx, nil)
	require.Error(t, err)
	_, err = svc.Update(sysCtx, &identityV1.UpdateTenantQuotaRequest{Data: &identityV1.TenantQuota{}})
	require.Error(t, err)
	_, err = svc.Delete(sysCtx, nil)
	require.Error(t, err)
	_, err = svc.GetUsage(sysCtx, nil)
	require.Error(t, err)
	_, err = svc.GetMyTenantUsage(sysCtx, nil)
	require.Error(t, err)

	// Platform / missing tenant fail-open
	_, err = svc.CheckTenantAccess(sysCtx, nil)
	require.NoError(t, err)
	_, err = svc.CheckQuota(sysCtx, nil)
	require.NoError(t, err)

	// Pure helpers
	require.True(t, quotaWatermarkExceeded(1, 0))
	require.True(t, quotaWatermarkExceeded(8, 10))
	require.False(t, quotaWatermarkExceeded(7, 10))
	require.Equal(t, int64(100), ratioPct(1, 0))
	require.Equal(t, int64(0), ratioPct(0, 0))
	require.Equal(t, int64(80), ratioPct(8, 10))
	require.Equal(t, identityV1.TenantQuota_QUOTA_TYPE_UNSPECIFIED, *quotaTypeEntToProto("UNKNOWN"))
	require.Error(t, checkQuotaNotExceeded("STORAGE", 10, 6, 5))
	require.NoError(t, checkQuotaNotExceeded("STORAGE", 10, 5, 5))
	require.Error(t, checkQuotaNotExceeded("USER_LIMIT", 1, 1, 0))
	require.Contains(t, watermarkTitle("en-us", "Acme"), "Acme")
	require.Contains(t, watermarkBody("zh-cn", "Acme", []QuotaWatermarkHit{{QuotaType: "USER_LIMIT", Used: 1, Limit: 1, RatioPct: 100}}), "USER_LIMIT")

	// Seed active tenant + admin user + USER_LIMIT=1 quota
	adminUser, err := entClient.Client().User.Create().SetUsername("q-admin-107").SetLocale("en-US").Save(sysCtx)
	require.NoError(t, err)
	ten, err := entClient.Client().Tenant.Create().
		SetName("Tenant 107").
		SetCode("t107").
		SetStatus("ON").
		SetAdminUserID(adminUser.ID).
		Save(sysCtx)
	require.NoError(t, err)
	_, err = entClient.Client().User.Create().SetUsername("q-member-107").SetTenantID(ten.ID).Save(sysCtx)
	require.NoError(t, err)

	_, err = svc.Create(sysCtx, &identityV1.CreateTenantQuotaRequest{
		Data: &identityV1.TenantQuota{
			TenantId:   trans.Ptr(ten.ID),
			QuotaType:  identityV1.TenantQuota_USER_LIMIT.Enum(),
			QuotaValue: trans.Ptr(uint64(1)),
		},
	})
	require.NoError(t, err)

	listResp, err := svc.List(sysCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, listResp.GetTotal(), int64(1))
	qid := listResp.GetItems()[0].GetId()
	gotQ, err := svc.Get(sysCtx, &identityV1.GetTenantQuotaRequest{QueryBy: &identityV1.GetTenantQuotaRequest_Id{Id: qid}})
	require.NoError(t, err)
	require.Equal(t, uint64(1), gotQ.GetQuotaValue())

	// GetUsage / GetMyTenantUsage
	usage, err := svc.GetUsage(sysCtx, &identityV1.GetTenantUsageRequest{TenantId: ten.ID})
	require.NoError(t, err)
	require.Equal(t, int64(1), usage.GetUserCount())
	myUsage, err := svc.GetMyTenantUsage(sysCtx, &identityV1.GetMyTenantUsageRequest{TenantId: ten.ID})
	require.NoError(t, err)
	require.Equal(t, ten.ID, myUsage.GetTenantId())

	// CheckTenantAccess & CheckQuota (USER_LIMIT exceeded)
	_, err = svc.CheckTenantAccess(sysCtx, &identityV1.CheckTenantAccessRequest{TenantId: ten.ID})
	require.NoError(t, err)
	_, err = svc.CheckQuota(sysCtx, &identityV1.CheckQuotaRequest{
		TenantId:  ten.ID,
		QuotaType: identityV1.TenantQuota_USER_LIMIT,
	})
	require.Error(t, err)
	_, err = svc.CheckQuota(sysCtx, &identityV1.CheckQuotaRequest{
		TenantId:  ten.ID,
		QuotaType: identityV1.TenantQuota_STORAGE,
	})
	require.NoError(t, err)
	_, err = svc.CheckQuota(sysCtx, &identityV1.CheckQuotaRequest{
		TenantId:  ten.ID,
		QuotaType: identityV1.TenantQuota_AI_TOKENS,
	})
	require.NoError(t, err)

	// ScanQuotaWatermarks + AsyncTenantQuotaWatermarkScan
	hits, err := svc.ScanQuotaWatermarks(sysCtx, time.Now().AddDate(0, -1, 0))
	require.NoError(t, err)
	require.NotEmpty(t, hits)
	require.NoError(t, svc.AsyncTenantQuotaWatermarkScan("tenant_quota_watermark_scan", nil))
	require.Equal(t, 1, im.sent)

	// Update & Delete
	_, err = svc.Update(sysCtx, &identityV1.UpdateTenantQuotaRequest{
		Id:         qid,
		Data:       &identityV1.TenantQuota{QuotaValue: trans.Ptr(uint64(10))},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"quota_value"}},
	})
	require.NoError(t, err)
	_, err = svc.Delete(sysCtx, &identityV1.DeleteTenantQuotaRequest{Id: qid})
	require.NoError(t, err)
}

func TestSiteAndNavServices_Phase107(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	siteRepo := data.NewSiteRepo(bctx, entClient)
	siteSvc := NewSiteService(bctx, siteRepo)
	s, err := siteSvc.Create(sysCtx, &siteV1.CreateSiteRequest{
		Data: &siteV1.Site{Name: trans.Ptr("Site 107"), Domain: trans.Ptr("s107.local")},
	})
	require.NoError(t, err)
	_, err = siteSvc.List(sysCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = siteSvc.Get(sysCtx, &siteV1.GetSiteRequest{Id: s.GetId()})
	require.NoError(t, err)
	_, err = siteSvc.GetSiteByDomain(sysCtx, &siteV1.GetSiteByDomainRequest{Domain: "s107.local"})
	require.NoError(t, err)
	_, err = siteSvc.Update(sysCtx, &siteV1.UpdateSiteRequest{Id: s.GetId(), Data: &siteV1.Site{Name: trans.Ptr("Site 107 U")}})
	require.NoError(t, err)
	_, err = siteSvc.Delete(sysCtx, &siteV1.DeleteSiteRequest{QueryBy: &siteV1.DeleteSiteRequest_Id{Id: s.GetId()}})
	require.NoError(t, err)

	ssRepo := data.NewSiteSettingRepo(bctx, entClient)
	ssSvc := NewSiteSettingService(bctx, ssRepo)
	ss, err := ssSvc.Create(sysCtx, &siteV1.CreateSiteSettingRequest{
		Data: &siteV1.SiteSetting{SiteId: trans.Ptr(s.GetId()), Key: trans.Ptr("k107"), Value: trans.Ptr("v107")},
	})
	require.NoError(t, err)
	_, err = ssSvc.List(sysCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = ssSvc.Get(sysCtx, &siteV1.GetSiteSettingRequest{Id: ss.GetId()})
	require.NoError(t, err)
	_, err = ssSvc.Update(sysCtx, &siteV1.UpdateSiteSettingRequest{Id: ss.GetId(), Data: &siteV1.SiteSetting{Value: trans.Ptr("v107u")}})
	require.NoError(t, err)
	_, err = ssSvc.Delete(sysCtx, &siteV1.DeleteSiteSettingRequest{QueryBy: &siteV1.DeleteSiteSettingRequest_Id{Id: ss.GetId()}})
	require.NoError(t, err)

	niRepo := data.NewNavigationItemRepo(bctx, entClient)
	navRepo := data.NewNavigationRepo(bctx, entClient, niRepo)
	navSvc := NewNavigationService(bctx, navRepo)
	nav, err := navSvc.Create(sysCtx, &siteV1.CreateNavigationRequest{
		Data: &siteV1.Navigation{Name: trans.Ptr("Nav 107"), Location: siteV1.Navigation_HEADER.Enum()},
	})
	require.NoError(t, err)
	_, err = navSvc.List(sysCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = navSvc.Get(sysCtx, &siteV1.GetNavigationRequest{QueryBy: &siteV1.GetNavigationRequest_Id{Id: nav.GetId()}})
	require.NoError(t, err)
	_, err = navSvc.Update(sysCtx, &siteV1.UpdateNavigationRequest{Id: nav.GetId(), Data: &siteV1.Navigation{Name: trans.Ptr("Nav 107 U")}})
	require.NoError(t, err)
	_, err = navSvc.Delete(sysCtx, &siteV1.DeleteNavigationRequest{QueryBy: &siteV1.DeleteNavigationRequest_Id{Id: nav.GetId()}})
	require.NoError(t, err)
}
