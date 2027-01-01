package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestNotificationReposNativeSqlite_ChannelRuleTemplate(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. NotificationChannelRepo
	chRepo := NewNotificationChannelRepo(bctx, entClient)
	ch, err := chRepo.Create(ctx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name:     trans.Ptr("Primary SMTP"),
			Type:     notifyV1.NotificationChannel_EMAIL.Enum(),
			SmtpHost: trans.Ptr("smtp.example.com"),
			SmtpPort: trans.Ptr(uint32(587)),
			Enabled:  trans.Ptr(true),
		},
	}, 0)
	require.NoError(t, err)
	chID := ch.GetId()
	require.NotZero(t, chID)

	gotCh, err := chRepo.Get(ctx, chID)
	require.NoError(t, err)
	require.Equal(t, "Primary SMTP", gotCh.GetName())

	chList, err := chRepo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))}, 0)
	require.NoError(t, err)
	require.Equal(t, int64(1), chList.GetTotal())

	_, err = chRepo.Update(ctx, &notifyV1.UpdateNotificationChannelRequest{
		Id:         chID,
		Data:       &notifyV1.NotificationChannel{Name: trans.Ptr("Primary SMTP v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	// 2. NotificationRuleRepo
	ruleRepo := NewNotificationRuleRepo(bctx, entClient)
	ruleID, err := ruleRepo.Create(ctx, &notifyV1.NotificationRule{
		EventType: notifyV1.EventType_SYSTEM_NOTIFY.Enum(),
		Channel:   notifyV1.Channel_EMAIL.Enum(),
		TenantId:  trans.Ptr(int64(0)),
		IsEnabled: trans.Ptr(true),
	}, 1, 0)
	require.NoError(t, err)
	require.NotZero(t, ruleID)

	gotRule, err := ruleRepo.Get(ctx, ruleID, 0)
	require.NoError(t, err)
	require.Equal(t, notifyV1.Channel_EMAIL, gotRule.GetChannel())

	rList, err := ruleRepo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))}, 0)
	require.NoError(t, err)
	require.GreaterOrEqual(t, rList.GetTotal(), int64(1))

	_, err = ruleRepo.Update(ctx, &notifyV1.UpdateNotificationRuleRequest{
		Id:         ruleID,
		Data:       &notifyV1.NotificationRule{IsEnabled: trans.Ptr(false)},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"is_enabled"}},
	}, 1)
	require.NoError(t, err)

	// 3. NotificationTemplateRepo
	tplRepo := NewNotificationTemplateRepo(bctx, entClient)
	tplID, err := tplRepo.Create(ctx, &notifyV1.NotificationTemplate{
		Name:            trans.Ptr("Alert Email"),
		Code:            trans.Ptr("alert_email"),
		TitleTemplate:   trans.Ptr("Alert: {{msg}}"),
		ContentTemplate: trans.Ptr("Details: {{msg}}"),
		IsEnabled:       trans.Ptr(true),
	}, 1)
	require.NoError(t, err)
	require.NotZero(t, tplID)

	gotTpl, err := tplRepo.Get(ctx, tplID)
	require.NoError(t, err)
	require.Equal(t, "alert_email", gotTpl.GetCode())

	tList, err := tplRepo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), tList.GetTotal())

	_, err = tplRepo.Update(ctx, &notifyV1.UpdateNotificationTemplateRequest{
		Id:         tplID,
		Data:       &notifyV1.NotificationTemplate{Name: trans.Ptr("Alert Email v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}, 1)
	require.NoError(t, err)

	// Delete all
	require.NoError(t, tplRepo.Delete(ctx, tplID))
	require.NoError(t, ruleRepo.Delete(ctx, ruleID))
	require.NoError(t, chRepo.Delete(ctx, chID))
}
