package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	monitorAlertV1 "go-wind-cms/api/gen/go/monitor_alert/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

type fakeAlertNotifier135 struct {
	err          error
	sent         int
	dispatched   int
	gotLocales   []string
	lastTitle    string
	lastContent  string
	lastDelivery int64
}

func (f *fakeAlertNotifier135) SendDirect(_ context.Context, req *notifyV1.SendDirectNotificationRequest) (*notifyV1.SendNotificationResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.sent++
	f.lastTitle = req.GetTitle()
	f.lastContent = req.GetContent()
	return &notifyV1.SendNotificationResponse{DeliveryId: f.lastDelivery}, nil
}

func (f *fakeAlertNotifier135) DispatchToSubscribersLocalized(_ context.Context, _ notifyV1.EventType, _ int64, render func(string) (string, string)) {
	f.dispatched++
	for _, loc := range []string{"zh-CN", "en-US", "en-us"} {
		t, _ := render(loc)
		f.gotLocales = append(f.gotLocales, t)
	}
}

func TestMonitorAlertDeep_Phase135(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	// Seed an English-locale user so alertLocale resolves en-US
	_, err := entClient.Client().User.Create().
		SetUsername("oncall135").
		SetEmail("oncall135@example.com").
		SetLocale("en-US").
		Save(sysCtx)
	require.NoError(t, err)

	alertRepo := data.NewMonitorAlertRuleRepo(bctx, entClient)
	notifier := &fakeAlertNotifier135{lastDelivery: 42}
	svc := NewMonitorAlertService(bctx, alertRepo, entClient, nil)
	svc.RegisterNotifier(notifier)

	// alertCopyOf fallback & alertLocale branches
	require.Equal(t, alertTables[alertLocaleZhCN], alertCopyOf("fr-FR"))
	require.Equal(t, alertLocaleZhCN, svc.alertLocale(sysCtx, &monitorAlertV1.MonitorAlertRule{Channel: notifyV1.Channel_WEBHOOK.Enum(), Target: trans.Ptr("http://x")}))
	require.Equal(t, alertLocaleZhCN, svc.alertLocale(sysCtx, &monitorAlertV1.MonitorAlertRule{Channel: notifyV1.Channel_EMAIL.Enum(), Target: trans.Ptr("  ")}))
	require.Equal(t, alertLocaleZhCN, svc.alertLocale(sysCtx, &monitorAlertV1.MonitorAlertRule{Channel: notifyV1.Channel_EMAIL.Enum(), Target: trans.Ptr("nobody@example.com")}))
	require.Equal(t, alertLocaleEnUS, svc.alertLocale(sysCtx, &monitorAlertV1.MonitorAlertRule{Channel: notifyV1.Channel_EMAIL.Enum(), Target: trans.Ptr("oncall135@example.com")}))

	// Create a rule that always breaches (GO_GOROUTINES >= 0)
	rule, err := svc.CreateMonitorAlertRule(sysCtx, &monitorAlertV1.CreateMonitorAlertRuleRequest{
		Data: &monitorAlertV1.MonitorAlertRule{
			Name:            trans.Ptr("Goroutines Alert 135"),
			Metric:          monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(),
			Op:              monitorAlertV1.AlertOp_GE.Enum(),
			Threshold:       trans.Ptr(float64(1)),
			CooldownMinutes: trans.Ptr(uint32(1)),
			Channel:         notifyV1.Channel_EMAIL.Enum(),
			Target:          trans.Ptr("oncall135@example.com"),
			IsEnabled:       trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, rule)

	// First eval -> fires alert + subscriber fanout
	outcomes := svc.evaluateOnce(sysCtx)
	require.Len(t, outcomes, 1)
	require.True(t, outcomes[0].firing)
	require.True(t, outcomes[0].notified)
	require.Equal(t, 1, notifier.sent)
	require.Equal(t, 1, notifier.dispatched)
	require.Contains(t, notifier.lastTitle, "[Alert]")

	// Second eval immediately -> no state change (within cooldown)
	outcomes = svc.evaluateOnce(sysCtx)
	require.Len(t, outcomes, 1)
	require.False(t, outcomes[0].notified)

	// Force last_alerted_at into the past so cooldown elapses -> re-alert
	past := timestamppb.New(time.Now().Add(-5 * time.Minute))
	require.True(t, cooldownElapsed(&monitorAlertV1.MonitorAlertRule{CooldownMinutes: trans.Ptr(uint32(1)), LastAlertedAt: past}, time.Now()))
	_, err = entClient.Client().MonitorAlertRule.UpdateOneID(rule.GetId()).SetLastAlertedAt(past.AsTime()).Save(sysCtx)
	require.NoError(t, err)
	outcomes = svc.evaluateOnce(sysCtx)
	require.Len(t, outcomes, 1)
	require.True(t, outcomes[0].notified)
	require.Equal(t, 2, notifier.sent)

	// Notifier error path
	notifier.err = errors.New("smtp down")
	ok := svc.sendAlert(sysCtx, rule, 10, false, time.Now())
	require.False(t, ok)
	notifier.err = nil

	// Raise threshold so it resolves
	_, err = svc.UpdateMonitorAlertRule(sysCtx, &monitorAlertV1.UpdateMonitorAlertRuleRequest{
		Id: rule.GetId(),
		Data: &monitorAlertV1.MonitorAlertRule{
			Name:            trans.Ptr("Goroutines Alert 135"),
			Metric:          monitorAlertV1.MonitorMetric_GO_GOROUTINES.Enum(),
			Op:              monitorAlertV1.AlertOp_GE.Enum(),
			Threshold:       trans.Ptr(float64(9999999)),
			CooldownMinutes: trans.Ptr(uint32(1)),
			Channel:         notifyV1.Channel_EMAIL.Enum(),
			Target:          trans.Ptr("oncall135@example.com"),
			IsEnabled:       trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	outcomes = svc.evaluateOnce(sysCtx)
	require.Len(t, outcomes, 1)
	require.False(t, outcomes[0].firing)
	require.True(t, outcomes[0].notified)
	require.Contains(t, notifier.lastTitle, "[Resolved]")

	// Nil entClient fallback
	svcNoEnt := NewMonitorAlertService(bctx, alertRepo, nil, nil)
	require.Equal(t, alertLocaleZhCN, svcNoEnt.alertLocale(sysCtx, rule))
	require.False(t, svcNoEnt.sendAlert(sysCtx, rule, 1, false, time.Now()))
}
