package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestNotificationServices_Phase113(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())
	tenantCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(10, 99, 0, "", identityV1.DataScope_ALL))

	// 1. NotificationTemplateService
	tplRepo := data.NewNotificationTemplateRepo(bctx, entClient)
	tplSvc := NewNotificationTemplateService(bctx, tplRepo)

	_, err := tplSvc.Get(sysCtx, &notifyV1.GetNotificationTemplateRequest{})
	require.Error(t, err)
	_, err = tplSvc.GetByCode(sysCtx, nil)
	require.Error(t, err)
	_, err = tplSvc.GetByCode(sysCtx, &notifyV1.GetNotificationTemplateByCodeRequest{Code: "nope"})
	require.Error(t, err)
	_, err = tplSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = tplSvc.Update(sysCtx, nil)
	require.Error(t, err)

	tpl, err := tplSvc.Create(sysCtx, &notifyV1.CreateNotificationTemplateRequest{
		Data: &notifyV1.NotificationTemplate{
			Code:            trans.Ptr("tpl-113"),
			Name:            trans.Ptr("Template 113"),
			TitleTemplate:   trans.Ptr("Hello {{name}}"),
			ContentTemplate: trans.Ptr("Body {{msg}}"),
		},
	})
	require.NoError(t, err)
	_, err = tplSvc.List(sysCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	gotByCode, err := tplSvc.GetByCode(sysCtx, &notifyV1.GetNotificationTemplateByCodeRequest{Code: "tpl-113"})
	require.NoError(t, err)
	require.Equal(t, tpl.GetId(), gotByCode.GetId())

	rendered, err := tplSvc.Render(sysCtx, &notifyV1.RenderNotificationTemplateRequest{
		Id:        tpl.GetId(),
		Variables: map[string]string{"name": "Alice", "msg": "Welcome"},
	})
	require.NoError(t, err)
	require.Equal(t, "Hello Alice", rendered.GetTitle())
	require.Equal(t, "Body Welcome", rendered.GetContent())

	_, err = tplSvc.Render(sysCtx, &notifyV1.RenderNotificationTemplateRequest{
		Id:        tpl.GetId(),
		Variables: map[string]string{"name": "Alice"},
	})
	require.Error(t, err)

	_, err = tplSvc.Update(sysCtx, &notifyV1.UpdateNotificationTemplateRequest{
		Id:         tpl.GetId(),
		Data:       &notifyV1.NotificationTemplate{Name: trans.Ptr("Template 113 U")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = tplSvc.Delete(sysCtx, &notifyV1.DeleteNotificationTemplateRequest{Id: tpl.GetId()})
	require.NoError(t, err)

	// renderTemplate edge cases
	out, err := renderTemplate("plain {{ unclosed", map[string]string{"a": "b"})
	require.NoError(t, err)
	require.Equal(t, "plain {{ unclosed", out)
	out, err = renderTemplate("empty {{ }}", map[string]string{"a": "b"})
	require.NoError(t, err)
	require.Equal(t, "empty {{ }}", out)
	_, err = renderTemplate("missing {{x}}", nil)
	require.Error(t, err)

	// 2. NotificationChannelService
	chRepo := data.NewNotificationChannelRepo(bctx, entClient)
	chSvc := NewNotificationChannelService(bctx, chRepo, &fakeNotifier84{})

	_, err = chSvc.Get(sysCtx, nil)
	require.Error(t, err)
	_, err = chSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = chSvc.Update(sysCtx, nil)
	require.Error(t, err)
	_, err = chSvc.Delete(sysCtx, nil)
	require.Error(t, err)
	require.Error(t, ensureChannelOwned(&notifyV1.NotificationChannel{TenantId: trans.Ptr(int64(1))}, 2))
	require.NoError(t, ensureChannelOwned(&notifyV1.NotificationChannel{TenantId: trans.Ptr(int64(1))}, 0))
	require.Error(t, ensureChannelCreatableType(false, notifyV1.NotificationChannel_EMAIL))
	require.NoError(t, ensureChannelCreatableType(false, notifyV1.NotificationChannel_WEBHOOK))

	ch, err := chSvc.Create(sysCtx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name: trans.Ptr("wh-113"),
			Type: notifyV1.NotificationChannel_WEBHOOK.Enum(),
		},
	})
	require.NoError(t, err)
	_, err = chSvc.List(sysCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = chSvc.Get(sysCtx, &notifyV1.GetNotificationChannelRequest{Id: ch.GetId()})
	require.NoError(t, err)
	// Cross-tenant denied
	_, err = chSvc.Get(tenantCtx, &notifyV1.GetNotificationChannelRequest{Id: ch.GetId()})
	require.Error(t, err)
	_, err = chSvc.Update(sysCtx, &notifyV1.UpdateNotificationChannelRequest{
		Id:         ch.GetId(),
		Data:       &notifyV1.NotificationChannel{Name: trans.Ptr("wh-113-u")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = chSvc.ListChannelSchemas(sysCtx, nil)
	require.NoError(t, err)
	_, err = chSvc.Delete(sysCtx, &notifyV1.DeleteNotificationChannelRequest{Id: ch.GetId()})
	require.NoError(t, err)

	// 3. NotificationRuleService
	ruleRepo := data.NewNotificationRuleRepo(bctx, entClient)
	ruleSvc := NewNotificationRuleService(bctx, ruleRepo, chRepo, &fakeNotifier84{})
	_, _, err = ruleScopeFor(context.Background())
	require.Error(t, err)
	require.Error(t, ensureRuleOwned(&notifyV1.NotificationRule{TenantId: trans.Ptr(int64(1))}, 2))
	require.NoError(t, ensureRuleOwned(&notifyV1.NotificationRule{TenantId: trans.Ptr(int64(1))}, 0))
	require.True(t, isSubscribableEventForRule(notifyV1.EventType_POST_PUBLISHED))
	require.False(t, isSubscribableEventForRule(notifyV1.EventType_PASSWORD_RESET_CODE))

	rule, err := ruleSvc.Create(sysCtx, &notifyV1.CreateNotificationRuleRequest{
		Data: &notifyV1.NotificationRule{
			EventType:  notifyV1.EventType_POST_PUBLISHED.Enum(),
			Channel:    notifyV1.Channel_WEBHOOK.Enum(),
			WebhookUrl: trans.Ptr("https://example.com/hook"),
			IsEnabled:  trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	_, err = ruleSvc.List(sysCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = ruleSvc.Get(sysCtx, &notifyV1.GetNotificationRuleRequest{Id: rule.GetId()})
	require.NoError(t, err)
	_, err = ruleSvc.Update(sysCtx, &notifyV1.UpdateNotificationRuleRequest{
		Id:         rule.GetId(),
		Data:       &notifyV1.NotificationRule{WebhookUrl: trans.Ptr("https://example.com/hook2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"webhook_url"}},
	})
	require.NoError(t, err)
	_, err = ruleSvc.Delete(sysCtx, &notifyV1.DeleteNotificationRuleRequest{Id: rule.GetId()})
	require.NoError(t, err)
}
