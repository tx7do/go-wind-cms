package channel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/notificationchannel"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestAllChannelSenders_Phase54Deep(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)
	ctx := enttest.NewSystemContext(context.Background())

	chRepo := data.NewNotificationChannelRepo(bctx, entClient)

	// === WebhookSender ===
	t.Setenv(EnvAllowPrivateWebhook, "1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	ws := NewWebhookSender(chRepo)
	// Empty DB -> Precheck / Send return ErrChannelNotConfigured
	require.ErrorIs(t, ws.Precheck(ctx, 0), ErrChannelNotConfigured)
	_, err := ws.Send(ctx, nil)
	require.Error(t, err)
	_, err = ws.Send(ctx, &SendRequest{Target: ""})
	require.Error(t, err)
	_, err = ws.Send(ctx, &SendRequest{ChannelID: 999999, Target: srv.URL})
	require.ErrorIs(t, err, ErrChannelNotConfigured)

	// Rule params (skip channel row)
	_, err = ws.Send(ctx, &SendRequest{
		Target:  srv.URL,
		Title:   "Hello",
		Content: "World",
		Webhook: &WebhookParams{ID: 1, URL: srv.URL, Secret: "sec"},
	})
	require.NoError(t, err)

	// Rule params with empty URL
	_, err = ws.Send(ctx, &SendRequest{
		Target:  srv.URL,
		Webhook: &WebhookParams{ID: 1, URL: ""},
	})
	require.ErrorIs(t, err, ErrChannelNotConfigured)

	// Seed disabled & enabled webhook channel
	disWh, err := entClient.Client().NotificationChannel.Create().
		SetName("DisWH").
		SetType(notificationchannel.TypeWebhook).
		SetStatus(notificationchannel.StatusOff).
		SetWebhookURL(srv.URL).
		Save(ctx)
	require.NoError(t, err)
	require.ErrorIs(t, ws.Precheck(ctx, disWh.ID), ErrChannelNotConfigured)

	enWh, err := entClient.Client().NotificationChannel.Create().
		SetName("EnWH").
		SetType(notificationchannel.TypeWebhook).
		SetStatus(notificationchannel.StatusOn).
		SetWebhookURL(srv.URL).
		SetWebhookSecret("sec54").
		Save(ctx)
	require.NoError(t, err)
	require.NoError(t, ws.Precheck(ctx, enWh.ID))
	require.NoError(t, ws.Precheck(ctx, 0))
	_, err = ws.Send(ctx, &SendRequest{ChannelID: enWh.ID, Target: srv.URL, Title: "T", Content: "C"})
	require.NoError(t, err)

	// === EmailSender ===
	es := NewEmailSender(chRepo)
	require.ErrorIs(t, es.Precheck(ctx, 0), ErrChannelNotConfigured)
	_, err = es.Send(ctx, nil)
	require.Error(t, err)
	_, err = es.Send(ctx, &SendRequest{ChannelID: 999999, Target: "a@example.com"})
	require.ErrorIs(t, err, ErrChannelNotConfigured)

	enEmail, err := entClient.Client().NotificationChannel.Create().
		SetName("EnEmail").
		SetType(notificationchannel.TypeEmail).
		SetStatus(notificationchannel.StatusOn).
		SetSMTPHost("smtp.example.com").
		SetSMTPPort(587).
		SetSMTPUsername("u").
		SetSMTPPassword("p").
		SetSMTPFrom("from@example.com").
		Save(ctx)
	require.NoError(t, err)
	_ = es.Precheck(ctx, enEmail.ID)
	require.ErrorIs(t, es.Precheck(ctx, enWh.ID), ErrChannelNotConfigured)

	// === SmsSender ===
	smsS := NewSmsSender(chRepo)
	require.ErrorIs(t, smsS.Precheck(ctx, 0), ErrChannelNotConfigured)
	_, err = smsS.Send(ctx, nil)
	require.Error(t, err)
	require.ErrorIs(t, smsS.Precheck(ctx, enWh.ID), ErrChannelNotConfigured)
	cfg := smsConfigOf(&data.SmsAccount{Provider: "aliyun", AccessKeyID: "ak", AccessSecret: "sk", SignName: "s", TemplateCode: "t"})
	require.Equal(t, "aliyun", cfg.Provider)

	// === SettingsSender ===
	ss := NewSettingsSender(chRepo)
	require.ErrorIs(t, ss.Precheck(ctx, 0), ErrChannelNotConfigured)
	_, err = ss.Send(ctx, nil)
	require.Error(t, err)
	_, err = ss.Send(ctx, &SendRequest{ChannelID: 999999})
	require.ErrorIs(t, err, ErrChannelNotConfigured)
	_ = notifyV1.Channel_EMAIL
}
