package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	monitorAlertV1 "go-wind-cms/api/gen/go/monitor_alert/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestMonitorChannelTask_Phase85(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))

	// 1. MonitorAlertService metricValue (all 5 metrics!) + sqlDB + alertLocale
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	maSvc := &MonitorAlertService{
		log:       bctx.NewLoggerHelper("ma-test"),
		entClient: entClient,
		rdb:       rdb,
		repo:      data.NewMonitorAlertRuleRepo(bctx, entClient),
	}
	v, err := maSvc.metricValue(ctx, &monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum()})
	require.NoError(t, err)
	require.Greater(t, v, float64(0))
	v, err = maSvc.metricValue(ctx, &monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_GO_MEM_ALLOC_MB.Enum()})
	require.NoError(t, err)
	require.GreaterOrEqual(t, v, float64(0))
	_, err = maSvc.metricValue(ctx, &monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_DB_OPEN_CONNECTIONS.Enum()})
	require.NoError(t, err)
	v, err = maSvc.metricValue(ctx, &monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_DB_PING_FAIL.Enum()})
	require.NoError(t, err)
	require.Equal(t, float64(0), v)
	_, err = maSvc.metricValue(ctx, &monitorAlertV1.MonitorAlertRule{Metric: monitorAlertV1.MonitorMetric_REDIS_DB_SIZE.Enum()})
	require.NoError(t, err)
	_, err = maSvc.metricValue(ctx, &monitorAlertV1.MonitorAlertRule{})
	require.Error(t, err)

	db, err := maSvc.sqlDB()
	require.NoError(t, err)
	require.NotNil(t, db)
	maSvc.sendAlert(ctx, &monitorAlertV1.MonitorAlertRule{
		Name:   trans.Ptr("r85"),
		Metric: monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(),
	}, 100, true, time.Now())
	_ = maSvc.alertLocale(ctx, &monitorAlertV1.MonitorAlertRule{})

	// 2. NotificationChannelService SendTestEmail + ensureChannelCreatableType
	ncRepo := data.NewNotificationChannelRepo(bctx, entClient)
	ncSvc := NewNotificationChannelService(bctx, ncRepo, &fakeNotifier84{})
	_, err = ncSvc.SendTestEmail(uCtx, nil)
	require.Error(t, err)
	_, err = ncSvc.SendTestEmail(uCtx, &notifyV1.SendTestEmailRequest{Id: 1})
	require.Error(t, err)

	emailCh, err := ncRepo.Create(ctx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name:    trans.Ptr("smtp85"),
			Type:    notifyV1.NotificationChannel_EMAIL.Enum(),
			Enabled: trans.Ptr(true),
		},
	}, 0)
	require.NoError(t, err)
	_, err = ncSvc.SendTestEmail(uCtx, &notifyV1.SendTestEmailRequest{Id: emailCh.GetId(), Recipient: "a@example.com"})
	require.NoError(t, err)

	smsCh, err := ncRepo.Create(ctx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name:    trans.Ptr("sms85"),
			Type:    notifyV1.NotificationChannel_SMS.Enum(),
			Enabled: trans.Ptr(true),
		},
	}, 0)
	require.NoError(t, err)
	_, err = ncSvc.SendTestEmail(uCtx, &notifyV1.SendTestEmailRequest{Id: smsCh.GetId(), Recipient: "13800138000"})
	require.NoError(t, err)

	whCh, err := ncRepo.Create(ctx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name:    trans.Ptr("wh85"),
			Type:    notifyV1.NotificationChannel_WEBHOOK.Enum(),
			Enabled: trans.Ptr(true),
		},
	}, 0)
	require.NoError(t, err)
	_, err = ncSvc.SendTestEmail(uCtx, &notifyV1.SendTestEmailRequest{Id: whCh.GetId(), Recipient: "https://example.com"})
	require.Error(t, err)

	require.NoError(t, ensureChannelCreatableType(true, notifyV1.NotificationChannel_EMAIL))
	require.Error(t, ensureChannelCreatableType(false, notifyV1.NotificationChannel_EMAIL))
	require.NoError(t, ensureChannelCreatableType(true, notifyV1.NotificationChannel_WEBHOOK))

	// 3. TaskService AsyncBackup nil-deps guard + tableNamesOf + gzipBytes
	tSvc := &TaskService{log: bctx.NewLoggerHelper("ts-test")}
	require.Error(t, tSvc.AsyncBackup("backup", nil))
	require.NotEmpty(t, tableNamesOf(map[string]any{"users": 1, "roles": 2}))
	gz, err := gzipBytes([]byte("hello backup 85"))
	require.NoError(t, err)
	require.NotEmpty(t, gz)
}
