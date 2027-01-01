package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/channel"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
	"go-wind-cms/pkg/task"
)

type fakeNotifier84 struct {
	err error
}

func (f *fakeNotifier84) SendDirect(_ context.Context, _ *notifyV1.SendDirectNotificationRequest) (*notifyV1.SendNotificationResponse, error) {
	if f.err != nil {
		return &notifyV1.SendNotificationResponse{DeliveryId: 1, Status: notifyV1.DeliveryStatus_SKIPPED}, f.err
	}
	return &notifyV1.SendNotificationResponse{DeliveryId: 99, Status: notifyV1.DeliveryStatus_SENT}, nil
}

func TestNotifyDeep_Phase84(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))

	// 1. validateRuleAudience (all 5 branches)
	require.Error(t, validateRuleAudience(&notifyV1.NotificationRule{Channel: notifyV1.Channel_INTERNAL.Enum()}))
	require.NoError(t, validateRuleAudience(&notifyV1.NotificationRule{Channel: notifyV1.Channel_INTERNAL.Enum(), UserIds: []int64{1}}))
	require.Error(t, validateRuleAudience(&notifyV1.NotificationRule{Channel: notifyV1.Channel_EMAIL.Enum()}))
	require.NoError(t, validateRuleAudience(&notifyV1.NotificationRule{Channel: notifyV1.Channel_EMAIL.Enum(), Emails: []string{"a@b.com"}}))
	require.Error(t, validateRuleAudience(&notifyV1.NotificationRule{Channel: notifyV1.Channel_SMS.Enum()}))
	require.Error(t, validateRuleAudience(&notifyV1.NotificationRule{Channel: notifyV1.Channel_SMS.Enum(), Phones: []string{"138"}}))
	require.NoError(t, validateRuleAudience(&notifyV1.NotificationRule{Channel: notifyV1.Channel_SMS.Enum(), Phones: []string{"138"}, SmsTemplateCode: trans.Ptr("TPL")}))
	require.Error(t, validateRuleAudience(&notifyV1.NotificationRule{Channel: notifyV1.Channel_WEBHOOK.Enum()}))
	require.NoError(t, validateRuleAudience(&notifyV1.NotificationRule{Channel: notifyV1.Channel_WEBHOOK.Enum(), WebhookUrl: trans.Ptr("https://example.com")}))
	require.Error(t, validateRuleAudience(&notifyV1.NotificationRule{}))

	// 2. NotificationRuleService TestDispatch + testDispatchTarget
	ruleRepo := data.NewNotificationRuleRepo(bctx, entClient)
	ruleSvc := NewNotificationRuleService(bctx, ruleRepo, nil, &fakeNotifier84{})
	_, err := ruleSvc.TestDispatch(uCtx, nil)
	require.Error(t, err)

	whRuleID, err := ruleRepo.Create(ctx, &notifyV1.NotificationRule{
		EventType:  notifyV1.EventType_POST_PUBLISHED.Enum(),
		Channel:    notifyV1.Channel_WEBHOOK.Enum(),
		WebhookUrl: trans.Ptr("https://example.com/hook"),
	}, 0, 1)
	require.NoError(t, err)

	resp, err := ruleSvc.TestDispatch(uCtx, &notifyV1.TestDispatchNotificationRequest{
		Id:      whRuleID,
		Title:   trans.Ptr("T84"),
		Content: trans.Ptr("C84"),
	})
	require.NoError(t, err)
	require.Equal(t, int64(99), resp.GetDeliveryId())

	intRuleID, err := ruleRepo.Create(ctx, &notifyV1.NotificationRule{
		EventType: notifyV1.EventType_POST_PUBLISHED.Enum(),
		Channel:   notifyV1.Channel_INTERNAL.Enum(),
		UserIds:   []int64{1},
	}, 0, 1)
	require.NoError(t, err)
	_, err = ruleSvc.TestDispatch(uCtx, &notifyV1.TestDispatchNotificationRequest{Id: intRuleID})
	require.Error(t, err)

	_, _, err = ruleSvc.testDispatchTarget(uCtx, &notifyV1.NotificationRule{Channel: notifyV1.Channel_EMAIL.Enum()}, "")
	require.Error(t, err)
	_, _, err = ruleSvc.testDispatchTarget(uCtx, &notifyV1.NotificationRule{Channel: notifyV1.Channel_WEBHOOK.Enum()}, "")
	require.Error(t, err)
	tgt, _, err := ruleSvc.testDispatchTarget(uCtx, &notifyV1.NotificationRule{Channel: notifyV1.Channel_EMAIL.Enum()}, "x@y.com")
	require.NoError(t, err)
	require.Equal(t, "x@y.com", tgt)

	// 3. InternalMessageService SendEmailWorker
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, data.NewUserOrgUnitRepo(bctx, entClient), data.NewUserPositionRepo(bctx, entClient), nil)
	imSvc := NewInternalMessageService(bctx, nil, nil, nil, userRepo, nil, nil)
	require.NoError(t, imSvc.SendEmailWorker("notify.email", nil))
	require.NoError(t, imSvc.SendEmailWorker("notify.email", &task.NotifyEmailPayload{UserID: 1}))

	// 4. notification_service pure helpers
	require.Nil(t, providerIdOf(nil))
	require.Equal(t, "p1", *providerIdOf(&channel.SendReceipt{ProviderID: "p1"}))
	require.Nil(t, pickedChannelId(nil))
	require.Equal(t, int64(5), *pickedChannelId(&channel.SendReceipt{ChannelID: 5}))
	require.Nil(t, webhookParamsOf(&notifyV1.SendDirectNotificationRequest{}))
	require.NotNil(t, webhookParamsOf(&notifyV1.SendDirectNotificationRequest{WebhookUrl: trans.Ptr("https://example.com")}))
	sec, err := decryptRuleSecret(&notifyV1.NotificationRule{})
	require.NoError(t, err)
	require.Nil(t, sec)
}
