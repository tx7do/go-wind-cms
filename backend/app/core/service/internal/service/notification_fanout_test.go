package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/go-kratos/kratos/v2/log"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"github.com/tx7do/go-utils/trans"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"

	appViewer "go-wind-cms/pkg/entgo/viewer"

	"go-wind-cms/app/core/service/internal/data/channel"
)

// newFanoutTestService 通知扇出测试：内存库 + WEBHOOK/EMAIL 两个可编程渠道。
func newFanoutTestService(t *testing.T) (*NotificationService, *fakeSender, *fakeSender) {
	t.Helper()

	stack := newNotificationTestStack(t)
	registry := channel.NewRegistry()
	webhookSender := &fakeSender{ch: notifyV1.Channel_WEBHOOK}
	emailSender := &fakeSender{ch: notifyV1.Channel_EMAIL}
	registry.Register(webhookSender)
	registry.Register(emailSender)

	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	svc := NewNotificationService(bctx, stack.delivery, stack.rule, stack.template, registry)
	return svc, webhookSender, emailSender
}

// TestFanoutForTenantDeliversEachRuleOnce 定向扇出的归属拆分：租户事件只打平台规则 +
// 本租户规则，租户规则不能因为「全量查询 ∪ 租户查询」重叠而被投递两次（回归钉：
// ListEnabledByEventType 返回全部规则，ForTenant 按 tenant_id 拆半边时必须去重）。
func TestFanoutForTenantDeliversEachRuleOnce(t *testing.T) {
	svc, webhookSender, emailSender := newFanoutTestService(t)
	ctx := appViewer.NewSystemViewerContext(context.Background())

	// 平台 EMAIL 规则 + 租户 77 WEBHOOK 规则 + 租户 88 WEBHOOK 规则
	_, err := svc.ruleRepo.Create(ctx, &notifyV1.NotificationRule{
		EventType: trans.Ptr(notifyV1.EventType_POST_PUBLISHED),
		Channel:   trans.Ptr(notifyV1.Channel_EMAIL),
		IsEnabled: trans.Ptr(true),
		Emails:    []string{"plat@example.com"},
	}, 0, 0)
	require.NoError(t, err)
	_, err = svc.ruleRepo.Create(ctx, &notifyV1.NotificationRule{
		EventType:  trans.Ptr(notifyV1.EventType_POST_PUBLISHED),
		Channel:    trans.Ptr(notifyV1.Channel_WEBHOOK),
		IsEnabled:  trans.Ptr(true),
		WebhookUrl: trans.Ptr("https://t77.example.com/hook"),
	}, 0, 77)
	require.NoError(t, err)
	_, err = svc.ruleRepo.Create(ctx, &notifyV1.NotificationRule{
		EventType:  trans.Ptr(notifyV1.EventType_POST_PUBLISHED),
		Channel:    trans.Ptr(notifyV1.Channel_WEBHOOK),
		IsEnabled:  trans.Ptr(true),
		WebhookUrl: trans.Ptr("https://t88.example.com/hook"),
	}, 0, 88)
	require.NoError(t, err)

	// 租户 77 的内容事件：EMAIL 一条 + 租户 77 的 WEBHOOK 恰好一条（不重复、不含租户 88）
	svc.DispatchToSubscribersForTenant(ctx, 77, notifyV1.EventType_POST_PUBLISHED, "t", "c", 1)

	require.Len(t, emailSender.sent, 1, "平台 EMAIL 规则投一次")
	assert.Equal(t, "plat@example.com", emailSender.sent[0].Target)
	require.Len(t, webhookSender.sent, 1, "租户规则只投一次（归属去重）")
	assert.Equal(t, "https://t77.example.com/hook", webhookSender.sent[0].Target)
	assert.Equal(t, "https://t77.example.com/hook", webhookSender.sent[0].Webhook.URL, "规则参数直通 sender")
}

// TestFanoutPlatformContentReachesAllRules 平台内容（tenant=0）全量扇出：
// 平台规则 + 各租户订阅规则各一次（租户订阅平台内容是合法诉求）。
func TestFanoutPlatformContentReachesAllRules(t *testing.T) {
	svc, webhookSender, emailSender := newFanoutTestService(t)
	ctx := appViewer.NewSystemViewerContext(context.Background())

	_, err := svc.ruleRepo.Create(ctx, &notifyV1.NotificationRule{
		EventType: trans.Ptr(notifyV1.EventType_POST_PUBLISHED),
		Channel:   trans.Ptr(notifyV1.Channel_EMAIL),
		IsEnabled: trans.Ptr(true),
		Emails:    []string{"plat@example.com"},
	}, 0, 0)
	require.NoError(t, err)
	_, err = svc.ruleRepo.Create(ctx, &notifyV1.NotificationRule{
		EventType:  trans.Ptr(notifyV1.EventType_POST_PUBLISHED),
		Channel:    trans.Ptr(notifyV1.Channel_WEBHOOK),
		IsEnabled:  trans.Ptr(true),
		WebhookUrl: trans.Ptr("https://t77.example.com/hook"),
	}, 0, 77)
	require.NoError(t, err)

	// 停用的规则不参与
	_, err = svc.ruleRepo.Create(ctx, &notifyV1.NotificationRule{
		EventType:  trans.Ptr(notifyV1.EventType_POST_PUBLISHED),
		Channel:    trans.Ptr(notifyV1.Channel_WEBHOOK),
		IsEnabled:  trans.Ptr(false),
		WebhookUrl: trans.Ptr("https://t88.example.com/hook"),
	}, 0, 88)
	require.NoError(t, err)

	svc.DispatchToSubscribers(ctx, notifyV1.EventType_POST_PUBLISHED, "t", "c", 2)

	require.Len(t, emailSender.sent, 1)
	require.Len(t, webhookSender.sent, 1, "全量扇出每条启用规则恰一次（停用不投）")
	assert.Equal(t, "https://t77.example.com/hook", webhookSender.sent[0].Target)
}
