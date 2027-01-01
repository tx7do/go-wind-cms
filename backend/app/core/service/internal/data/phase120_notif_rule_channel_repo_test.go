package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestNotifRuleAndChannelRepos_Phase120(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// NotificationRuleRepo
	rRepo := NewNotificationRuleRepo(bctx, entClient)
	_, err := rRepo.List(ctx, nil, 0)
	require.Error(t, err)
	_, err = rRepo.Get(ctx, 0, 0)
	require.Error(t, err)
	_, err = rRepo.Get(ctx, 99999, 0)
	require.Error(t, err)
	_, err = rRepo.Create(ctx, nil, 0, 0)
	require.Error(t, err)
	_, err = rRepo.Create(ctx, &notifyV1.NotificationRule{}, 0, 0)
	require.Error(t, err)
	_, err = rRepo.Create(ctx, &notifyV1.NotificationRule{EventType: notifyV1.EventType_POST_PUBLISHED.Enum()}, 0, 0)
	require.Error(t, err)
	_, err = rRepo.Update(ctx, nil, 0)
	require.Error(t, err)
	_, err = rRepo.Update(ctx, &notifyV1.UpdateNotificationRuleRequest{Data: &notifyV1.NotificationRule{}}, 0)
	require.Error(t, err)
	_, err = rRepo.Update(ctx, &notifyV1.UpdateNotificationRuleRequest{Id: 99999, Data: &notifyV1.NotificationRule{}}, 0)
	require.Error(t, err)

	nilRule, err := rRepo.GetRuleForDispatch(ctx, 0)
	require.NoError(t, err)
	require.Nil(t, nilRule)
	nilRule, err = rRepo.GetRuleForDispatch(ctx, 99999)
	require.NoError(t, err)
	require.Nil(t, nilRule)

	nilWH, err := rRepo.GetFirstEnabledWebhookRule(ctx, notifyV1.EventType_POST_PUBLISHED)
	require.NoError(t, err)
	require.Nil(t, nilWH)

	emptyT, err := rRepo.ListEnabledByEventTypeForTenant(ctx, 0, notifyV1.EventType_POST_PUBLISHED)
	require.NoError(t, err)
	require.Nil(t, emptyT)

	id, err := rRepo.Create(ctx, &notifyV1.NotificationRule{
		EventType:  notifyV1.EventType_POST_PUBLISHED.Enum(),
		Channel:    notifyV1.Channel_WEBHOOK.Enum(),
		WebhookUrl: trans.Ptr("https://hook.local/120"),
		IsEnabled:  trans.Ptr(true),
		Emails:     []string{"a@b.com"},
		Phones:     []string{"13800000000"},
		UserIds:    []int64{1},
	}, 1, 5)
	require.NoError(t, err)

	cnt, err := rRepo.Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, cnt)

	listResp, err := rRepo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))}, 5)
	require.NoError(t, err)
	require.Len(t, listResp.GetItems(), 1)

	got, err := rRepo.Get(ctx, id, 5)
	require.NoError(t, err)
	require.Equal(t, id, got.GetId())
	_, err = rRepo.Get(ctx, id, 99)
	require.Error(t, err)

	gotDisp, err := rRepo.GetRuleForDispatch(ctx, id)
	require.NoError(t, err)
	require.NotNil(t, gotDisp)

	wh, err := rRepo.GetFirstEnabledWebhookRule(ctx, notifyV1.EventType_POST_PUBLISHED)
	require.NoError(t, err)
	require.NotNil(t, wh)

	byTenant, err := rRepo.ListEnabledByEventTypeForTenant(ctx, 5, notifyV1.EventType_POST_PUBLISHED)
	require.NoError(t, err)
	require.Len(t, byTenant, 1)

	byEvt, err := rRepo.ListEnabledByEventType(ctx, notifyV1.EventType_POST_PUBLISHED)
	require.NoError(t, err)
	require.Len(t, byEvt, 1)

	_, err = rRepo.Update(ctx, &notifyV1.UpdateNotificationRuleRequest{
		Id: id,
		Data: &notifyV1.NotificationRule{
			WebhookUrl: trans.Ptr("https://hook.local/120-u"),
		},
	}, 1)
	require.NoError(t, err)
	require.NoError(t, rRepo.Delete(ctx, id))

	// NotificationChannelRepo
	cRepo := NewNotificationChannelRepo(bctx, entClient)
	_, err = cRepo.List(ctx, nil, 0)
	require.Error(t, err)
	_, err = cRepo.Get(ctx, 99999)
	require.Error(t, err)
	_, err = cRepo.Create(ctx, nil, 0)
	require.Error(t, err)
	_, err = cRepo.Create(ctx, &notifyV1.CreateNotificationChannelRequest{Data: &notifyV1.NotificationChannel{}}, 0)
	require.Error(t, err)

	ch, err := cRepo.Create(ctx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name:    trans.Ptr("ch-120"),
			Type:    notifyV1.NotificationChannel_WEBHOOK.Enum(),
			Enabled: trans.Ptr(true),
		},
	}, 5)
	require.NoError(t, err)
	cList, err := cRepo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))}, 5)
	require.NoError(t, err)
	require.Len(t, cList.GetItems(), 1)
	cGot, err := cRepo.Get(ctx, ch.GetId())
	require.NoError(t, err)
	require.True(t, cGot.GetEnabled())
	require.NoError(t, cRepo.Delete(ctx, ch.GetId()))
}
