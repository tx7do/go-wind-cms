package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/channel"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestInternalMessageSenderAndNotifRuleParams_Phase114(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	imrRepo := data.NewInternalMessageRecipientRepo(bctx, entClient)
	imRepo := data.NewInternalMessageRepo(bctx, entClient, imrRepo)
	imcRepo := data.NewInternalMessageCategoryRepo(bctx, entClient)
	imSvc := NewInternalMessageService(bctx, imRepo, imcRepo, imrRepo, nil, rdb, nil)

	prefRepo := data.NewNotificationPreferenceRepo(bctx, entClient)
	sender := NewInternalMessageSender(imSvc, prefRepo, bctx.NewLoggerHelper("test/im-sender"))

	require.Equal(t, notifyV1.Channel_INTERNAL, sender.Channel())

	// Guards
	_, err := sender.Send(sysCtx, &channel.SendRequest{})
	require.Error(t, err)
	_, err = sender.Send(sysCtx, &channel.SendRequest{RelatedID: 1})
	require.Error(t, err)

	// userInQuietWindow edge cases
	require.False(t, userInQuietWindow(sysCtx, nil, bctx.NewLoggerHelper("test"), 1, time.Now()))
	require.False(t, userInQuietWindow(sysCtx, prefRepo, bctx.NewLoggerHelper("test"), 99999, time.Now()))

	// Save cross-midnight quiet window 22:00 -> 08:00 for user 88
	_, err = prefRepo.Upsert(sysCtx, 88, &notifyV1.UpdateNotificationPreferenceRequest{
		QuietEnabled:     trans.Ptr(true),
		QuietStartMinute: trans.Ptr(int32(22 * 60)),
		QuietEndMinute:   trans.Ptr(int32(8 * 60)),
	}, 88)
	require.NoError(t, err)
	require.True(t, userInQuietWindow(sysCtx, prefRepo, bctx.NewLoggerHelper("test"), 88, time.Date(2027, 1, 1, 23, 30, 0, 0, time.UTC)))
	require.False(t, userInQuietWindow(sysCtx, prefRepo, bctx.NewLoggerHelper("test"), 88, time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)))

	// Save same-day quiet window 09:00 -> 17:00 for user 89
	_, err = prefRepo.Upsert(sysCtx, 89, &notifyV1.UpdateNotificationPreferenceRequest{
		QuietEnabled:     trans.Ptr(true),
		QuietStartMinute: trans.Ptr(int32(9 * 60)),
		QuietEndMinute:   trans.Ptr(int32(17 * 60)),
	}, 89)
	require.NoError(t, err)
	require.True(t, userInQuietWindow(sysCtx, prefRepo, bctx.NewLoggerHelper("test"), 89, time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)))
	require.False(t, userInQuietWindow(sysCtx, prefRepo, bctx.NewLoggerHelper("test"), 89, time.Date(2027, 1, 1, 20, 0, 0, 0, time.UTC)))

	// Real Send happy path
	msg, err := imRepo.Create(sysCtx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:   trans.Ptr("Hello 114"),
			Content: trans.Ptr("Body 114"),
		},
	})
	require.NoError(t, err)
	receipt, err := sender.Send(sysCtx, &channel.SendRequest{
		RelatedID:       msg.GetId(),
		RecipientUserID: 88,
		OperatorUserID:  1,
		Title:           "Hello 114",
		Content:         "Body 114",
	})
	require.NoError(t, err)
	require.NotNil(t, receipt)

	// NotificationService.withRuleParams & decryptRuleSecret
	ruleRepo := data.NewNotificationRuleRepo(bctx, entClient)
	notifSvc := &NotificationService{
		log:      bctx.NewLoggerHelper("test/notif"),
		ruleRepo: ruleRepo,
	}
	req := &notifyV1.SendDirectNotificationRequest{}
	require.NoError(t, notifSvc.withRuleParams(sysCtx, req, 0))
	require.NoError(t, notifSvc.withRuleParams(sysCtx, req, 999999))

	ruleID, err := ruleRepo.Create(sysCtx, &notifyV1.NotificationRule{
		EventType:              notifyV1.EventType_POST_PUBLISHED.Enum(),
		Channel:                notifyV1.Channel_WEBHOOK.Enum(),
		WebhookUrl:             trans.Ptr("https://hooks.example.com/114"),
		WebhookSignStyle:       trans.Ptr("CUSTOM"),
		WebhookPayloadTemplate: trans.Ptr(`{"t":"{{title}}"}`),
		SmsTemplateCode:        trans.Ptr("SMS_114"),
		IsEnabled:              trans.Ptr(true),
	}, 1, 0)
	require.NoError(t, err)
	require.NoError(t, notifSvc.withRuleParams(sysCtx, req, ruleID))
	require.Equal(t, "https://hooks.example.com/114", req.GetWebhookUrl())
	require.Equal(t, "SMS_114", req.GetSmsTemplateCode())
	require.Equal(t, "CUSTOM", req.GetWebhookSignStyle())

	sec, err := decryptRuleSecret(&notifyV1.NotificationRule{})
	require.NoError(t, err)
	require.Nil(t, sec)
}
