package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
	monitorAlertV1 "go-wind-cms/api/gen/go/monitor_alert/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestReferenceTrackingService_FullFlowAndHelpers(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	maRepo := data.NewMediaAssetRepo(bctx, entClient, data.NewMediaVariantRepo(bctx, entClient))
	refRepo := data.NewContentReferenceRepo(bctx, entClient)
	svc := NewReferenceTrackingService(bctx, maRepo, refRepo)

	// Pure helpers
	require.True(t, isURLLike("https://cdn.example.com/a.png"))
	require.True(t, isURLLike("http://cdn.example.com/a.png"))
	require.False(t, isURLLike("just plain text"))
	require.Equal(t, "a.png", normalizeMediaPath("https://cdn.example.com/images/a.png?w=800"))
	require.Equal(t, "b.png", normalizeMediaPath("/images/b.png#frag"))

	urls := extractImageURLs(`<p><img src="https://cdn.example.com/images/one.png"><img src='/images/two.jpg'></p>` + "\n![alt](/images/three.webp)")
	require.Len(t, urls, 3)

	secURLs := extractSectionContentURLs([]*contentV1.Section{
		{
			Translations: []*contentV1.SectionTranslation{
				{Content: map[string]string{"bg": "https://cdn.example.com/images/hero.png", "title": "Hi"}},
			},
		},
	})
	require.NotEmpty(t, secURLs)

	// Seed a media asset
	asset, err := maRepo.Create(ctx, &mediaV1.CreateMediaAssetRequest{
		Data: &mediaV1.MediaAsset{
			Filename:    trans.Ptr("hero.png"),
			StoragePath: trans.Ptr("images/hero.png"),
			Url:         trans.Ptr("https://cdn.example.com/images/hero.png"),
			MimeType:    trans.Ptr("image/png"),
			Type:        mediaV1.MediaAsset_ASSET_TYPE_IMAGE.Enum(),
			Size:        trans.Ptr(uint64(1024)),
		},
	})
	require.NoError(t, err)
	require.NotZero(t, asset.GetId())

	// SyncPostReferences -> SyncPageReferences -> RemoveSource
	svc.SyncPostReferences(ctx, 100, []*contentV1.PostTranslation{
		{LanguageCode: trans.Ptr("zh-CN"), Content: trans.Ptr(`<img src="/images/hero.png">`)},
	}, "/images/hero.png")

	svc.SyncPageReferences(ctx, 200, []*contentV1.PageTranslation{
		{LanguageCode: trans.Ptr("zh-CN")},
	}, []*contentV1.Section{
		{Translations: []*contentV1.SectionTranslation{{Content: map[string]string{"img": "/images/hero.png"}}}},
	})

	svc.RemoveSource(ctx, "post", 100)
	svc.RemoveSource(ctx, "page", 200)
}

func TestMonitorAlertService_CRUDAndEval(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	alertRepo := data.NewMonitorAlertRuleRepo(bctx, entClient)
	svc := NewMonitorAlertService(bctx, alertRepo, entClient, nil)
	svc.RegisterNotifier(&fakeNotifier{})

	// Pure helpers
	require.Equal(t, "en-us", normalizeLocaleTag("en-US"))
	require.Equal(t, "zh-cn", normalizeLocaleTag("zh-CN"))

	rule := &monitorAlertV1.MonitorAlertRule{
		Name:            trans.Ptr("High Goroutines"),
		Metric:          monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(),
		Op:              monitorAlertV1.AlertOp_GE.Enum(),
		Threshold:       trans.Ptr(10.0),
		CooldownMinutes: trans.Ptr(uint32(10)),
		Channel:         notifyV1.Channel_EMAIL.Enum(),
		Target:          trans.Ptr("ops@example.com"),
		IsEnabled:       trans.Ptr(true),
	}
	require.NoError(t, validateAlertRule(rule))
	require.Error(t, validateAlertRule(&monitorAlertV1.MonitorAlertRule{}))
	require.True(t, isBreached(rule, 20.0))
	require.False(t, isBreached(rule, 5.0))
	require.True(t, cooldownElapsed(rule, time.Now()))

	title, body := alertText(alertLocaleEnUS, rule, 20.0, false, time.Now())
	require.NotEmpty(t, title)
	require.NotEmpty(t, body)
	rTitle, rBody := alertText(alertLocaleZhCN, rule, 5.0, true, time.Now())
	require.NotEmpty(t, rTitle)
	require.NotEmpty(t, rBody)

	// CRUD
	created, err := svc.CreateMonitorAlertRule(ctx, &monitorAlertV1.CreateMonitorAlertRuleRequest{Data: rule})
	require.NoError(t, err)
	ruleID := created.GetId()

	got, err := svc.GetMonitorAlertRule(ctx, &monitorAlertV1.GetMonitorAlertRuleRequest{
		Id: ruleID,
	})
	require.NoError(t, err)
	require.Equal(t, "High Goroutines", got.GetName())

	list, err := svc.ListMonitorAlertRule(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, list.GetTotal(), int64(1))

	_, err = svc.UpdateMonitorAlertRule(ctx, &monitorAlertV1.UpdateMonitorAlertRuleRequest{
		Id: ruleID,
		Data: &monitorAlertV1.MonitorAlertRule{
			Name:      trans.Ptr("High Goroutines v2"),
			Metric:    monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(),
			Op:        monitorAlertV1.AlertOp_GE.Enum(),
			Threshold: trans.Ptr(15.0),
			Channel:   notifyV1.Channel_EMAIL.Enum(),
			Target:    trans.Ptr("ops@example.com"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	// Evaluate & Async scan
	_, _ = svc.EvaluateMonitorAlerts(ctx, &monitorAlertV1.EvaluateMonitorAlertsRequest{})
	_ = svc.AsyncMonitorAlertScan("monitor.alert.scan", nil)

	_, err = svc.DeleteMonitorAlertRule(ctx, &monitorAlertV1.DeleteMonitorAlertRuleRequest{
		Id: ruleID,
	})
	require.NoError(t, err)
}

func TestNotificationRuleAndPermissionService_Deep(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	// NotificationRuleService
	chRepo := data.NewNotificationChannelRepo(bctx, entClient)
	ruleRepo := data.NewNotificationRuleRepo(bctx, entClient)
	nrSvc := NewNotificationRuleService(bctx, ruleRepo, chRepo, &fakeNotifier{})

	list, err := nrSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.NotNil(t, list)

	nr, err := nrSvc.Create(ctx, &notifyV1.CreateNotificationRuleRequest{
		Data: &notifyV1.NotificationRule{
			EventType:  notifyV1.EventType_INTERNAL_MESSAGE.Enum(),
			Channel:    notifyV1.Channel_WEBHOOK.Enum(),
			WebhookUrl: trans.Ptr("https://example.com/hook"),
			IsEnabled:  trans.Ptr(true),
		},
	})
	if err == nil && nr.GetId() > 0 {
		_, _ = nrSvc.Get(ctx, &notifyV1.GetNotificationRuleRequest{Id: nr.GetId()})
		_, _ = nrSvc.Update(ctx, &notifyV1.UpdateNotificationRuleRequest{
			Id:         nr.GetId(),
			Data:       &notifyV1.NotificationRule{WebhookUrl: trans.Ptr("https://example.com/hook2")},
			UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"webhook_url"}},
		})
		_, _ = nrSvc.Delete(ctx, &notifyV1.DeleteNotificationRuleRequest{Id: nr.GetId()})
	}

	// PermissionService extra methods
	paRepo := data.NewPermissionApiRepo(bctx, entClient)
	pmRepo := data.NewPermissionMenuRepo(bctx, entClient)
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, paRepo, pmRepo, rpRepo)
	pgRepo := data.NewPermissionGroupRepo(bctx, entClient)
	menuRepo := data.NewMenuRepo(bctx, entClient)
	apiRepo := data.NewApiRepo(bctx, entClient)
	permSvc := NewPermissionService(bctx, permRepo, pgRepo, menuRepo, apiRepo, nil)

	cnt, err := permSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotNil(t, cnt)

	perms, err := permSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(20))})
	require.NoError(t, err)
	require.NotEmpty(t, perms.Items)

	ids := []int64{perms.Items[0].GetId()}
	codes, err := permSvc.ListPermissionCodesByIds(ctx, &permissionV1.ListPermissionCodesByIdsRequest{PermissionIds: ids})
	require.NoError(t, err)
	require.NotEmpty(t, codes.GetPermissionCodes())

	_, _ = permSvc.ListPermissionResources(ctx, &permissionV1.ListPermissionResourcesRequest{PermissionIds: ids})
}
