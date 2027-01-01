package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"go-wind-cms/app/core/service/internal/data/ent/notificationchannel"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestNotificationChannelRepo_Phase52AccountsAndSettings(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	repo := NewNotificationChannelRepo(bctx, entClient)

	// Empty state not-found paths
	_, err := repo.GetFirstEnabledEmailChannel(ctx)
	require.Error(t, err)
	_, err = repo.GetFirstEnabledSmsChannel(ctx)
	require.Error(t, err)
	_, err = repo.GetFirstEnabledWebhookChannel(ctx)
	require.Error(t, err)
	_, _, err = repo.GetFirstEnabledSettingsRaw(ctx, nil)
	require.Error(t, err)
	_, err = repo.GetDecryptedSmtpAccount(ctx, 999999)
	require.Error(t, err)
	_, err = repo.GetDecryptedSmsAccount(ctx, 999999)
	require.Error(t, err)
	_, err = repo.GetDecryptedWebhookAccount(ctx, 999999)
	require.Error(t, err)
	_, _, _, err = repo.GetSettingsRaw(ctx, 999999)
	require.Error(t, err)

	// Seed EMAIL channel
	emailCh, err := entClient.Client().NotificationChannel.Create().
		SetName("Email52").
		SetType(notificationchannel.TypeEmail).
		SetStatus(notificationchannel.StatusOn).
		SetSMTPHost("smtp.example.com").
		SetSMTPPort(587).
		SetSMTPPassword("plain-pass").
		Save(ctx)
	require.NoError(t, err)

	smtpAcct, err := repo.GetDecryptedSmtpAccount(ctx, emailCh.ID)
	require.NoError(t, err)
	require.Equal(t, "smtp.example.com", smtpAcct.Host)
	require.Equal(t, "plain-pass", smtpAcct.Password)

	// Type mismatch guards
	_, err = repo.GetDecryptedSmsAccount(ctx, emailCh.ID)
	require.Error(t, err)
	_, err = repo.GetDecryptedWebhookAccount(ctx, emailCh.ID)
	require.Error(t, err)

	// Seed SMS channel
	smsCh, err := entClient.Client().NotificationChannel.Create().
		SetName("Sms52").
		SetType(notificationchannel.TypeSms).
		SetStatus(notificationchannel.StatusOn).
		SetSmsAccessKeyID("ak52").
		SetSmsAccessSecret("sk52").
		SetSmsSignName("Sign").
		SetSmsTemplateCode("TPL1").
		Save(ctx)
	require.NoError(t, err)

	smsAcct, err := repo.GetFirstEnabledSmsChannel(ctx)
	require.NoError(t, err)
	require.Equal(t, "ak52", smsAcct.AccessKeyID)
	require.Equal(t, "sk52", smsAcct.AccessSecret)

	smsAcct2, err := repo.GetDecryptedSmsAccount(ctx, smsCh.ID)
	require.NoError(t, err)
	require.Equal(t, smsCh.ID, smsAcct2.ID)
	_, err = repo.GetDecryptedSmtpAccount(ctx, smsCh.ID)
	require.Error(t, err)

	// Seed WEBHOOK channel
	whCh, err := entClient.Client().NotificationChannel.Create().
		SetName("Webhook52").
		SetType(notificationchannel.TypeWebhook).
		SetStatus(notificationchannel.StatusOn).
		SetWebhookURL("https://example.com/hook").
		SetWebhookSecret("wh-sec").
		Save(ctx)
	require.NoError(t, err)

	whAcct, err := repo.GetFirstEnabledWebhookChannel(ctx)
	require.NoError(t, err)
	require.Equal(t, "https://example.com/hook", whAcct.URL)
	require.Equal(t, "wh-sec", whAcct.Secret)

	whAcct2, err := repo.GetDecryptedWebhookAccount(ctx, whCh.ID)
	require.NoError(t, err)
	require.Equal(t, whCh.ID, whAcct2.ID)

	// SettingsRaw
	tn, raw, enabled, err := repo.GetSettingsRaw(ctx, whCh.ID)
	require.NoError(t, err)
	require.Equal(t, string(notificationchannel.TypeWebhook), tn)
	require.True(t, enabled)
	_ = raw

	tn2, _, err := repo.GetFirstEnabledSettingsRaw(ctx, []string{string(notificationchannel.TypeWebhook)})
	require.NoError(t, err)
	require.Equal(t, string(notificationchannel.TypeWebhook), tn2)
	_, _, err = repo.GetFirstEnabledSettingsRaw(ctx, []string{"NON_EXISTENT"})
	require.Error(t, err)
}
