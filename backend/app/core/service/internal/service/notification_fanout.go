package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/hibiken/asynq"
	"github.com/tx7do/go-utils/trans"

	appViewer "go-wind-cms/pkg/entgo/viewer"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"

	"go-wind-cms/pkg/task"
)

// InternalMessageSeam 站内信内容域缝：订阅扇出消费 NotificationService 的能力。
//
// 双向引用解环（与 RegisterNotifier 同模式）：INTERNAL 受众的投递需要一个真实的
// internal_messages 本体作锚（InternalMessageSender.Send 强制 RelatedID），而
// NotificationService 不能在构造期持有 InternalMessageService——后者要拿前者当
// Notifier。构造期留 nil，装配期由 wiring 在两个 service 都就绪后注入；
// 未注入时 INTERNAL 受众的扇出报错不静默（宁可吵，不可丢）。
type InternalMessageSeam interface {
	// CreateSystemNotificationAnchor 为一次扇出现造一个 PUBLISHED/NOTIFICATION 消息本体
	//（created_by=0，显式按 tenantID 落租户归属，0=平台）并返回消息 ID。
	CreateSystemNotificationAnchor(ctx context.Context, tenantID int64, title, content string) (int64, error)

	// UserLocale 读收件人偏好语言（小写归一；未设置/未识别回落 "zh-cn"）。
	UserLocale(ctx context.Context, userID int64) string
}

// RegisterInternalMessages 注入站内信内容域缝（装配期调用，见 RegisterNotifier 注释）。
func (s *NotificationService) RegisterInternalMessages(seam InternalMessageSeam) {
	s.internalMessages = seam
}

// EnqueueContentEventFanout 内容事件的订阅扇出入队（post.*/page.* 发布/更新等写路径调用）。
//
// 刻意入队而非当场扇出：写路径（HTTP 请求）不等投递——一条规则一个 SMTP 拨号/webhook POST，
// 同步扇出会把发布接口的延迟绑到投递链路上；入队后单规则失败也不回滚业务事实（文章已经发布）。
// 入队失败（asynq 未配/Redis 挂）只记日志不回错：订阅扇出是附加分发，不该拖死内容写入。
// 文案由调用方组装定稿；relatedID 是业务对象主键（posts.id / pages.id）。
func (s *NotificationService) EnqueueContentEventFanout(ctx context.Context, eventType notifyV1.EventType, tenantID int64, title, content string, relatedID int64) {
	if s.taskEnqueuer == nil {
		s.log.Warnf("fanout [%s]: asynq not configured, subscription fanout skipped", eventType.String())
		return
	}
	if err := s.taskEnqueuer.NewTask(
		task.NotificationFanoutTaskType,
		&task.NotificationFanoutTaskData{
			EventType: eventType.String(),
			TenantID:  tenantID,
			Title:     title,
			Content:   content,
			RelatedId: relatedID,
		},
		asynq.MaxRetry(notificationFanoutMaxRetry),
		asynq.Timeout(notificationFanoutTimeout),
	); err != nil {
		s.log.Errorf("fanout [%s]: enqueue failed (subscription fanout lost): %s", eventType.String(), err.Error())
	}
}

// fanout 扇出任务的尝试预算：与派发任务同量级（3 次重试 / 30 秒超时）。
const (
	notificationFanoutMaxRetry = 3
	notificationFanoutTimeout  = 30 * time.Second
)

// AsyncNotificationFanout 消费 notification.fanout 任务：按事件类型定向扇出。
// 事件名字符串解析失败（枚举对不上）= 发射方与消费方的版本漂移，记错误止步——
// 用未知事件名查规则行永远查不到，重试没有意义。
func (s *NotificationService) AsyncNotificationFanout(ctx context.Context, _ string, payload *task.NotificationFanoutTaskData) error {
	if payload == nil || payload.EventType == "" {
		return fmt.Errorf("notification fanout payload is empty")
	}

	name, ok := notifyV1.EventType_value[payload.EventType]
	if !ok {
		// 发射方与消费方的版本漂移：用未知事件名查规则行永远查不到，重试没有意义。
		return fmt.Errorf("%w: unknown fanout event type %q (sender/consumer version skew)", asynq.SkipRetry, payload.EventType)
	}

	eventType := notifyV1.EventType(name)
	if payload.TenantID > 0 {
		// 租户内容：平台规则（租户级事件也通知平台订阅者的那部分）∪ 本租户订阅规则
		s.DispatchToSubscribersForTenant(ctx, payload.TenantID, eventType, payload.Title, payload.Content, payload.RelatedId)
		return nil
	}
	// 平台自有内容（tenant_id=0）：全量扇出（平台路由规则 + 各租户订阅规则）——
	// 租户订阅平台公告类内容是合法诉求，tenantID=0 走 ForTenant 反而会被跳过。
	s.DispatchToSubscribers(ctx, eventType, payload.Title, payload.Content, payload.RelatedId)
	return nil
}

// defaultFanoutLocale 非站内受众（EMAIL 地址/手机号/webhook 端点）无法反查用户偏好，
// 统一按默认语言渲染（与监控告警的中文回落、偏好语言批的口径一致）。
const defaultFanoutLocale = "zh-cn"

// DispatchToSubscribers 订阅扇出：某事件的全部启用规则（平台路由规则 + 各租户订阅规则）
// 逐条投递，受众与渠道参数都跟着规则走。
//
// 单条规则失败只记日志、不中断其余规则——扇出是业务事件的附加分发，
// 一条规则配置坏了不该拖死其他订阅者。没有规则 = 什么都不做（fail-open：
// 生产者是"发事件"的一方，自己不依赖有没有人订阅）。
// ctx 惯例走 SystemViewer（异步 worker/系统链路调用），本方法不读操作人。
func (s *NotificationService) DispatchToSubscribers(ctx context.Context, eventType notifyV1.EventType, title, content string, relatedID int64) {
	rules, err := s.ruleRepo.ListEnabledByEventType(ctx, eventType)
	if err != nil {
		s.log.Errorf("fanout [%s]: query rules failed: %s", eventType.String(), err.Error())
		return
	}
	s.dispatchRules(ctx, rules, eventType, title, content, relatedID, nil)
}

// DispatchToSubscribersForTenant 定向扇出（租户级事件：配额水位等）：平台规则（tenant_id=0，
// 平台管理员配的"所有租户都通知"）∪ 该租户自己的订阅规则。tenantID≤0 直接放弃
// ——租户级事件没有归属租户就没有"定向"可言。
func (s *NotificationService) DispatchToSubscribersForTenant(ctx context.Context, tenantID int64, eventType notifyV1.EventType, title, content string, relatedID int64) {
	if tenantID <= 0 {
		s.log.Warnf("fanout [%s]: tenant-level event without tenant id, skipped", eventType.String())
		return
	}

	allRules, err := s.ruleRepo.ListEnabledByEventType(ctx, eventType)
	if err != nil {
		s.log.Errorf("fanout [%s] for tenant [%d]: query rules failed: %s", eventType.String(), tenantID, err.Error())
		return
	}

	// ListEnabledByEventType 返回该事件的全部启用规则（平台 + 各租户）：
	// 这里按归属拆两半——平台规则（tenant_id=0，跳过空受众行：平台建了规则还没填受众，
	// 不该在每次租户事件时报错）+ 该租户自己的规则。其他租户的规则与租户级事件无关。
	rules := make([]*notifyV1.NotificationRule, 0, len(allRules))
	for _, rule := range allRules {
		if rule.GetTenantId() == 0 {
			if !ruleHasAudience(rule) {
				continue
			}
		} else if rule.GetTenantId() != tenantID {
			continue
		}
		rules = append(rules, rule)
	}

	s.dispatchRules(ctx, rules, eventType, title, content, relatedID, nil)
}

// DispatchToSubscribersLocalized 按 locale 渲染文案的订阅扇出（监控告警的双语告警同款）。
// render(locale) 返回该语言的 title/content；INTERNAL 受众逐用户解析偏好语言，
// 其余受众（EMAIL/WEBHOOK/SMS）无法反查用户，按 defaultFanoutLocale 渲染。
func (s *NotificationService) DispatchToSubscribersLocalized(ctx context.Context, eventType notifyV1.EventType, relatedID int64, render func(locale string) (string, string)) {
	if render == nil {
		s.log.Warnf("fanout [%s]: localized dispatch without render func, skipped", eventType.String())
		return
	}
	rules, err := s.ruleRepo.ListEnabledByEventType(ctx, eventType)
	if err != nil {
		s.log.Errorf("fanout [%s]: query rules failed: %s", eventType.String(), err.Error())
		return
	}

	for _, rule := range rules {
		if !ruleHasAudience(rule) {
			s.log.Warnf("fanout [%s] via rule [%d]: no audience configured, skipped", eventType.String(), rule.GetId())
			continue
		}
		if err = s.dispatchRule(ctx, rule, eventType, "", "", relatedID, render); err != nil {
			s.log.Warnf("fanout [%s] via rule [%d] (%s → %s) failed: %v",
				eventType.String(), rule.GetId(), rule.GetChannel().String(), audienceSummary(rule), err)
		}
	}
}

// dispatchRules 逐规则扇出（非本地化路径：title/content 由发射方定稿）。
func (s *NotificationService) dispatchRules(ctx context.Context, rules []*notifyV1.NotificationRule, eventType notifyV1.EventType, title, content string, relatedID int64, render func(locale string) (string, string)) {
	for _, rule := range rules {
		if !ruleHasAudience(rule) {
			s.log.Warnf("fanout [%s] via rule [%d]: no audience configured, skipped", eventType.String(), rule.GetId())
			continue
		}
		if err := s.dispatchRule(ctx, rule, eventType, title, content, relatedID, render); err != nil {
			s.log.Warnf("fanout [%s] via rule [%d] (%s → %s) failed: %v",
				eventType.String(), rule.GetId(), rule.GetChannel().String(), audienceSummary(rule), err)
		}
	}
}

// dispatchRule 单条规则的一次扇出：按渠道拆受众，逐收件人走完整投递链。
// 路由结论就是这条规则本身（sendViaRoute 直达，不再 resolveRoute——
// 扇出若再走路由解析会拿到"首条规则"，把 B 规则的投递按 A 规则派发）。
func (s *NotificationService) dispatchRule(
	ctx context.Context,
	rule *notifyV1.NotificationRule,
	eventType notifyV1.EventType,
	title, content string,
	relatedID int64,
	render func(locale string) (string, string),
) error {
	switch rule.GetChannel() {
	case notifyV1.Channel_INTERNAL:
		if len(rule.GetUserIds()) == 0 {
			return fmt.Errorf("internal rule has no user_ids audience")
		}

		// 锚点消息：INTERNAL_MESSAGE 事件复用消息本体（relatedID 即 internal_messages.id，
		// 调用方契约），其余事件为本次扇出现造一个锚——一条规则一个，同租户管理员在
		// 收件箱里看到的是"一条消息、多个收件行"。
		anchorID := relatedID
		if eventType != notifyV1.EventType_INTERNAL_MESSAGE {
			if s.internalMessages == nil {
				return fmt.Errorf("internal-message seam is not wired: RegisterInternalMessages must be called before internal fanout")
			}
			msgID, err := s.internalMessages.CreateSystemNotificationAnchor(ctx, rule.GetTenantId(), title, content)
			if err != nil {
				return fmt.Errorf("create internal anchor: %w", err)
			}
			anchorID = msgID
		}

		for _, uid := range rule.GetUserIds() {
			t, c := title, content
			if render != nil && s.internalMessages != nil {
				t, c = render(s.internalMessages.UserLocale(ctx, uid))
			}
			s.dispatchRuleTo(ctx, rule, strconv.FormatInt(uid, 10), trans.Ptr(uid), t, c, anchorID)
		}
		return nil

	case notifyV1.Channel_EMAIL:
		if len(rule.GetEmails()) == 0 {
			return fmt.Errorf("email rule has no emails audience")
		}
		t, c := title, content
		if render != nil {
			t, c = render(defaultFanoutLocale)
		}
		for _, email := range rule.GetEmails() {
			s.dispatchRuleTo(ctx, rule, email, nil, t, c, relatedID)
		}
		return nil

	case notifyV1.Channel_SMS:
		if len(rule.GetPhones()) == 0 {
			return fmt.Errorf("sms rule has no phones audience")
		}
		if rule.GetSmsTemplateCode() == "" {
			return fmt.Errorf("sms rule has no sms_template_code: SMS bodies come from provider-side approved templates")
		}
		t, c := title, content
		if render != nil {
			t, c = render(defaultFanoutLocale)
		}
		for _, phone := range rule.GetPhones() {
			s.dispatchRuleTo(ctx, rule, phone, nil, t, c, relatedID)
		}
		return nil

	case notifyV1.Channel_WEBHOOK:
		if rule.GetWebhookUrl() == "" {
			return fmt.Errorf("webhook rule has no webhook_url")
		}
		secret, err := decryptRuleSecret(rule)
		if err != nil {
			return fmt.Errorf("decrypt webhook secret: %w", err)
		}
		t, c := title, content
		if render != nil {
			t, c = render(defaultFanoutLocale)
		}
		s.dispatchRuleTo(ctx, rule, rule.GetWebhookUrl(), nil, t, c, relatedID,
			func(req *notifyV1.SendDirectNotificationRequest) {
				req.WebhookUrl = trans.Ptr(rule.GetWebhookUrl())
				req.WebhookSecret = secret
				if style := rule.GetWebhookSignStyle(); style != "" {
					req.WebhookSignStyle = trans.Ptr(style)
				}
				req.WebhookPayloadTemplate = trans.Ptr(rule.GetWebhookPayloadTemplate())
			})
		return nil

	default:
		return fmt.Errorf("unsupported fanout channel %s", rule.GetChannel().String())
	}
}

// dispatchRuleTo 一位受众的投递。规则即路由结论：sendViaRoute 直达（is_async 用规则自己的，
// 不是"事件首条规则"的）；单收件人失败记日志不中断本规则其余受众（与 SendSystemNotification
// 逐收件人口径一致）。viewer 换 SystemViewer：台账/规则/渠道三表无租户谓词，
// 但调用方 ctx 可能带着请求 viewer——扇出的收件人由规则决定，不该被调用方租户过滤。
// asynq 的 ctx 截止时间保留（异步 worker 传入时掐超时用）。
func (s *NotificationService) dispatchRuleTo(
	ctx context.Context,
	rule *notifyV1.NotificationRule,
	target string,
	recipientUserID *int64,
	title, content string,
	relatedID int64,
	opts ...func(*notifyV1.SendDirectNotificationRequest),
) {
	req := &notifyV1.SendDirectNotificationRequest{
		EventType: rule.GetEventType(),
		Channel:   rule.Channel,
		Target:    target,
		Title:     title,
		Content:   content,
		RuleId:    trans.Ptr(rule.GetId()),
	}
	if rule.GetChannelId() != 0 {
		req.ChannelId = trans.Ptr(rule.GetChannelId())
	}
	if recipientUserID != nil {
		req.RecipientUserId = recipientUserID
	}
	if relatedID != 0 {
		req.RelatedId = trans.Ptr(relatedID)
	}
	if code := rule.GetSmsTemplateCode(); code != "" {
		req.SmsTemplateCode = trans.Ptr(code)
	}
	for _, opt := range opts {
		opt(req)
	}

	if _, err := s.sendViaRoute(appViewer.NewSystemViewerContext(ctx), req, &dispatchRoute{
		channel: rule.GetChannel(),
		isAsync: rule.GetIsAsync(),
		ruleID:  rule.GetId(),
	}); err != nil {
		s.log.Warnf("fanout rule [%d] (%s) deliver to [%s] failed: %v",
			rule.GetId(), rule.GetChannel().String(), maskTarget(rule.GetChannel(), target), err)
	}
}

// ruleHasAudience 规则是否配了受众（渠道各认各的受众列；WEBHOOK 认 URL）。
func ruleHasAudience(rule *notifyV1.NotificationRule) bool {
	switch rule.GetChannel() {
	case notifyV1.Channel_INTERNAL:
		return len(rule.GetUserIds()) > 0
	case notifyV1.Channel_EMAIL:
		return len(rule.GetEmails()) > 0
	case notifyV1.Channel_SMS:
		return len(rule.GetPhones()) > 0
	case notifyV1.Channel_WEBHOOK:
		return rule.GetWebhookUrl() != ""
	default:
		return false
	}
}

// audienceSummary 日志用的受众摘要（不带正文，只说"发给谁"）。
func audienceSummary(rule *notifyV1.NotificationRule) string {
	switch rule.GetChannel() {
	case notifyV1.Channel_INTERNAL:
		return fmt.Sprintf("%d users", len(rule.GetUserIds()))
	case notifyV1.Channel_EMAIL:
		return fmt.Sprintf("%d emails", len(rule.GetEmails()))
	case notifyV1.Channel_SMS:
		return fmt.Sprintf("%d phones", len(rule.GetPhones()))
	case notifyV1.Channel_WEBHOOK:
		return maskTarget(notifyV1.Channel_WEBHOOK, rule.GetWebhookUrl())
	default:
		return "-"
	}
}
