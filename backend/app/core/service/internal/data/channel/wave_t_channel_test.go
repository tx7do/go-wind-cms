package channel

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
)

func TestChannelSendersHelpers_WaveT(t *testing.T) {
	// EmailSender
	es := NewEmailSender(nil)
	require.Equal(t, notifyV1.Channel_EMAIL, es.Channel())
	html := buildEmailHTML("Hello Subject", "Line 1\nLine 2")
	require.Contains(t, html, "Hello Subject")
	require.Contains(t, html, "Line 1")

	cfg := smtpConfigOf(&data.SmtpAccount{
		Host:     "smtp.example.com",
		Port:     587,
		Username: "u",
		Password: "p",
		From:     "a@example.com",
	})
	require.Equal(t, "smtp.example.com", cfg.Host)
	require.Equal(t, 587, cfg.Port)

	// SettingsSender
	ss := NewSettingsSender(nil)
	require.Equal(t, notifyV1.Channel_EXT, ss.Channel())
	require.False(t, IsSettingsType("EMAIL"))

	// SmsSender
	sms := &SmsSender{}
	require.Equal(t, notifyV1.Channel_SMS, sms.Channel())

	// WebhookSender
	ws := NewWebhookSender(nil)
	require.Equal(t, notifyV1.Channel_WEBHOOK, ws.Channel())
	t.Setenv(EnvAllowPrivateWebhook, "1")
	require.True(t, allowPrivateWebhook())
	t.Setenv(EnvAllowPrivateWebhook, "true")
	require.False(t, allowPrivateWebhook())
	t.Setenv(EnvAllowPrivateWebhook, "0")
	require.False(t, allowPrivateWebhook())

	wrapped := ws.wrapSendFailure(1, errors.New("timeout"))
	require.Error(t, wrapped)
}
