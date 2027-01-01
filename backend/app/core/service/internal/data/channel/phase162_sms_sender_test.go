package channel

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/notify"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/notificationchannel"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestSmsSenderDeep_Phase162(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	sysCtx := enttest.NewSystemContext(context.Background())

	chRepo := data.NewNotificationChannelRepo(bctx, entClient)
	sender := NewSmsSender(chRepo)
	require.Equal(t, notifyV1.Channel_SMS, sender.Channel())

	// Send guards: nil req, empty target, missing code
	_, err := sender.Send(sysCtx, nil)
	require.Error(t, err)
	_, err = sender.Send(sysCtx, &SendRequest{})
	require.Error(t, err)
	_, err = sender.Send(sysCtx, &SendRequest{Target: "13800138000", ChannelID: 1})
	require.Error(t, err)

	// Precheck & Send with no SMS channel configured (channelID=0)
	err = sender.Precheck(sysCtx, 0)
	require.ErrorIs(t, err, ErrChannelNotConfigured)
	_, err = sender.Send(sysCtx, &SendRequest{Target: "13800138000", Params: map[string]string{"code": "123456"}})
	require.ErrorIs(t, err, ErrChannelNotConfigured)

	// Missing channelID
	err = sender.Precheck(sysCtx, 99999)
	require.ErrorIs(t, err, ErrChannelNotConfigured)

	// Non-SMS channel rejected
	emailCh, err := chRepo.Create(sysCtx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name:    trans.Ptr("email-162"),
			Type:    notifyV1.NotificationChannel_EMAIL.Enum(),
			Enabled: trans.Ptr(true),
		},
	}, 0)
	require.NoError(t, err)
	err = sender.Precheck(sysCtx, emailCh.GetId())
	require.ErrorIs(t, err, ErrChannelNotConfigured)

	// Disabled SMS channel rejected
	disSms, err := chRepo.Create(sysCtx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name:    trans.Ptr("sms-dis-162"),
			Type:    notifyV1.NotificationChannel_SMS.Enum(),
			Enabled: trans.Ptr(false),
		},
	}, 0)
	require.NoError(t, err)
	err = sender.Precheck(sysCtx, disSms.GetId())
	require.ErrorIs(t, err, ErrChannelNotConfigured)

	// Enabled SMS channel with empty keys -> Precheck & Send hit sms.New / Precheck error path
	enSms, err := entClient.Client().NotificationChannel.Create().
		SetName("sms-en-162").
		SetType(notificationchannel.TypeSms).
		SetStatus(notificationchannel.StatusOn).
		Save(sysCtx)
	require.NoError(t, err)
	err = sender.Precheck(sysCtx, enSms.ID)
	require.ErrorIs(t, err, ErrChannelNotConfigured)
	_, err = sender.Send(sysCtx, &SendRequest{
		ChannelID:       enSms.ID,
		Target:          "13800138000",
		SmsTemplateCode: "SMS_12345",
		Params:          map[string]string{"code": "654321"},
	})
	require.Error(t, err)

	// wrapSendFailure branches
	require.ErrorIs(t, sender.wrapSendFailure(1, notify.ErrNotConfigured), ErrChannelNotConfigured)
	require.NotErrorIs(t, sender.wrapSendFailure(1, errors.New("network timeout")), ErrChannelNotConfigured)
}
