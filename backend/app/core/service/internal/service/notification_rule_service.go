package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"

	"go-wind-cms/pkg/constants"
	appViewer "go-wind-cms/pkg/entgo/viewer"

	"go-wind-cms/app/core/service/internal/data"
)

// NotificationRuleService 通知路由规则管理（平台路由规则 + 租户订阅规则）。
//
// 这张表是投递时"事件 → 渠道 + 参数 + 订阅者"的唯一运行时真相（见 NotificationService.resolveRoute），
// 本服务只管它的增删改查与一次测试投递，不参与投递决策：两条路径读同一张表，不各存一份副本。
//
// 租户作用域：平台管理员（tenant_id=0 视角）看全部规则；租户管理员只见本租户订阅规则，
// 且只能订阅白名单事件（isSubscribableEventForRule）、租户归属由服务端按操作者身份定。
type NotificationRuleService struct {
	notifyV1.UnimplementedNotificationRuleServiceServer

	log      *log.Helper
	repo     *data.NotificationRuleRepo
	channel  *data.NotificationChannelRepo
	notifier Notifier
}

func NewNotificationRuleService(
	ctx *bootstrap.Context,
	repo *data.NotificationRuleRepo,
	channelRepo *data.NotificationChannelRepo,
	notifier Notifier,
) *NotificationRuleService {
	svc := &NotificationRuleService{
		log:      ctx.NewLoggerHelper("notification-rule/service/core-service"),
		repo:     repo,
		channel:  channelRepo,
		notifier: notifier,
	}

	// 启动期迁移（订阅并入路由规则：删两条旧唯一索引，幂等；失败只告警——
	// 索引冲突只影响"同一事件配第二条规则"，不影响既有投递），随后空表播种。
	if err := svc.repo.MigrateNotificationSubscriptionMerge(ctx.Context()); err != nil {
		svc.log.Warnf("notification subscription-merge migration failed (multi-channel rules may not save until fixed): %s", err.Error())
	}

	svc.init()

	return svc
}

// init 空表播种默认路由（同 MenuService.init 的 count==0 守卫，种子行在 constants.DefaultNotificationRules）。
//
// 为什么不是"按键缺一补一"：规则行是可删的实体，管理员删掉 INTERNAL_MESSAGE 一行
// 是"这个事件不再通知"的决定，每次启动补回来就等于禁用无效。
// 代价必须写清楚：**新增一个事件类型时，已部署实例不会自动多出这一行**，
// 该事件的投递会立刻拿到"no enabled channel routing rule for event type X"这句报错
// （缝在这里不静默丢弃），修法是在规则页手工新增一行。
func (s *NotificationRuleService) init() {
	ctx := appViewer.NewSystemViewerContext(context.Background())

	count, err := s.repo.Count(ctx)
	if err != nil {
		s.log.Errorf("count notification rules failed, skip seeding: %s", err.Error())
		return
	}
	if count > 0 {
		return
	}

	for _, rule := range constants.DefaultNotificationRules {
		if _, err = s.repo.Create(ctx, rule, 0, 0); err != nil {
			s.log.Errorf("seed notification rule [%s] failed: %s", rule.GetEventType().String(), err.Error())
		}
	}
}

// ruleScopeFor 从操作者身份推导规则表的作用域：平台管理员（tenant_id=0 视角）看全部，
// 租户管理员锁定本租户。系统上下文按平台视角放行（播种/扇出链路）。
func ruleScopeFor(ctx context.Context) (tenantID int64, isPlatform bool, err error) {
	vc, exist := viewer.FromContext(ctx)
	if !exist || vc == nil {
		return 0, false, errors.Forbidden("NOTIFICATION", "operator identity required")
	}
	if vc.IsSystemContext() || vc.IsPlatformContext() {
		return 0, true, nil
	}
	tid := vc.TenantID()
	if tid <= 0 {
		return 0, false, errors.Forbidden("NOTIFICATION", "operator has no tenant scope")
	}
	return tid, false, nil
}

// ensureRuleOwned 租户管理员只能动本租户的规则；平台管理员全放行。
func ensureRuleOwned(rule *notifyV1.NotificationRule, tenantID int64) error {
	if tenantID == 0 {
		return nil
	}
	if rule.GetTenantId() != tenantID {
		return errors.Forbidden("NOTIFICATION_RULE", "notification rule does not belong to current tenant")
	}
	return nil
}

// isSubscribableEventForRule 租户可订阅的事件白名单：
// 平台级系统事件（验证码/渠道测试/系统邮件触达）不开放给租户；
// 开放的是"租户自己业务里会发生、且想知道"的维度——站内消息、监控告警、配额水位、内容发布/更新。
func isSubscribableEventForRule(t notifyV1.EventType) bool {
	switch t {
	case notifyV1.EventType_INTERNAL_MESSAGE,
		notifyV1.EventType_MONITOR_ALERT,
		notifyV1.EventType_QUOTA_EXCEEDED,
		notifyV1.EventType_POST_PUBLISHED,
		notifyV1.EventType_POST_UPDATED,
		notifyV1.EventType_PAGE_PUBLISHED,
		notifyV1.EventType_PAGE_UPDATED:
		return true
	}
	return false
}

// validateRuleAudience 按渠道校验受众：受众是订阅规则的主体，缺了就是"配了路由没配人"。
// SMS 额外要求模板编码（正文出自服务商审核模板，无模板 = 发不出去的规则）；
// WEBHOOK 必填回调地址（其余三个参数可空，风格默认 CUSTOM）。
func validateRuleAudience(rule *notifyV1.NotificationRule) error {
	switch rule.GetChannel() {
	case notifyV1.Channel_INTERNAL:
		if len(rule.GetUserIds()) == 0 {
			return errors.BadRequest("NOTIFICATION_RULE", "INTERNAL rule requires user_ids audience")
		}
	case notifyV1.Channel_EMAIL:
		if len(rule.GetEmails()) == 0 {
			return errors.BadRequest("NOTIFICATION_RULE", "EMAIL rule requires emails audience")
		}
	case notifyV1.Channel_SMS:
		if len(rule.GetPhones()) == 0 {
			return errors.BadRequest("NOTIFICATION_RULE", "SMS rule requires phones audience")
		}
		if rule.GetSmsTemplateCode() == "" {
			return errors.BadRequest("NOTIFICATION_RULE", "SMS rule requires sms_template_code (provider-side approved template)")
		}
	case notifyV1.Channel_WEBHOOK:
		if rule.GetWebhookUrl() == "" {
			return errors.BadRequest("NOTIFICATION_RULE", "WEBHOOK rule requires webhook_url")
		}
	default:
		return errors.BadRequest("NOTIFICATION_RULE", "unsupported rule channel")
	}
	return nil
}

func (s *NotificationRuleService) List(ctx context.Context, req *paginationV1.PagingRequest) (*notifyV1.ListNotificationRuleResponse, error) {
	tenantID, _, err := ruleScopeFor(ctx)
	if err != nil {
		return nil, err
	}

	return s.repo.List(ctx, req, tenantID)
}

func (s *NotificationRuleService) Get(ctx context.Context, req *notifyV1.GetNotificationRuleRequest) (*notifyV1.NotificationRule, error) {
	if req == nil || req.GetId() == 0 {
		return nil, errors.BadRequest("NOTIFICATION_RULE", "id is required")
	}

	tenantID, _, err := ruleScopeFor(ctx)
	if err != nil {
		return nil, err
	}

	return s.repo.Get(ctx, req.GetId(), tenantID)
}

func (s *NotificationRuleService) Create(ctx context.Context, req *notifyV1.CreateNotificationRuleRequest) (*notifyV1.NotificationRule, error) {
	if req == nil || req.Data == nil {
		return nil, errors.BadRequest("NOTIFICATION_RULE", "invalid parameter")
	}

	tenantID, isPlatform, err := ruleScopeFor(ctx)
	if err != nil {
		return nil, err
	}

	// 租户订阅规则的事件白名单（平台管理员全量事件）。
	if !isPlatform && !isSubscribableEventForRule(req.Data.GetEventType()) {
		return nil, errors.Forbidden("NOTIFICATION_RULE",
			"event type "+req.Data.GetEventType().String()+" is not subscribable for tenants")
	}

	if err = validateRuleAudience(req.Data); err != nil {
		return nil, err
	}

	operatorID, _ := viewerUserIDFromContext(ctx)

	// 归属租户服务端定：平台管理员的规则一律 tenant_id=0（平台路由规则），
	// 租户管理员的一律本租户——客户端传值不生效，没有"代建租户规则"的口子。
	id, err := s.repo.Create(ctx, req.Data, operatorID, tenantID)
	if err != nil {
		return nil, err
	}

	return s.repo.Get(ctx, id, 0)
}

func (s *NotificationRuleService) Update(ctx context.Context, req *notifyV1.UpdateNotificationRuleRequest) (*notifyV1.NotificationRule, error) {
	if req == nil || req.Data == nil {
		return nil, errors.BadRequest("NOTIFICATION_RULE", "invalid parameter")
	}

	tenantID, isPlatform, err := ruleScopeFor(ctx)
	if err != nil {
		return nil, err
	}

	existing, err := s.repo.Get(ctx, req.GetId(), 0)
	if err != nil {
		return nil, err
	}
	if err = ensureRuleOwned(existing, tenantID); err != nil {
		return nil, err
	}

	// 事件白名单按"更新后的形态"校验：update_mask 合并后的整行过一遍（与上游同款），
	// 堵住"创建时租户没权限、更新时把事件改成也没权限的事件"这类部分更新绕行。
	merged := mergeRuleForValidation(existing, req.Data)
	if !isPlatform && !isSubscribableEventForRule(merged.GetEventType()) {
		return nil, errors.Forbidden("NOTIFICATION_RULE",
			"event type "+merged.GetEventType().String()+" is not subscribable for tenants")
	}
	if err = validateRuleAudience(merged); err != nil {
		return nil, err
	}

	operatorID, _ := viewerUserIDFromContext(ctx)

	return s.repo.Update(ctx, req, operatorID)
}

// mergeRuleForValidation 用 update_mask 语义把补丁叠到存量行上，得到更新后的整行快照。
// 只关心校验关心的字段：event_type 不在更新面（直接用存量值），受众/webhook/模板随补丁。
func mergeRuleForValidation(existing *notifyV1.NotificationRule, patch *notifyV1.NotificationRule) *notifyV1.NotificationRule {
	merged := &notifyV1.NotificationRule{
		EventType:              existing.EventType,
		Channel:                existing.Channel,
		ChannelId:              existing.ChannelId,
		WebhookUrl:             existing.WebhookUrl,
		WebhookSignStyle:       existing.WebhookSignStyle,
		WebhookPayloadTemplate: existing.WebhookPayloadTemplate,
		SmsTemplateCode:        existing.SmsTemplateCode,
		UserIds:                existing.UserIds,
		Emails:                 existing.Emails,
		Phones:                 existing.Phones,
	}
	if patch.Channel != nil {
		merged.Channel = patch.Channel
	}
	if patch.ChannelId != nil {
		merged.ChannelId = patch.ChannelId
	}
	if patch.WebhookUrl != nil {
		merged.WebhookUrl = patch.WebhookUrl
	}
	if patch.WebhookSignStyle != nil {
		merged.WebhookSignStyle = patch.WebhookSignStyle
	}
	if patch.WebhookPayloadTemplate != nil {
		merged.WebhookPayloadTemplate = patch.WebhookPayloadTemplate
	}
	if patch.SmsTemplateCode != nil {
		merged.SmsTemplateCode = patch.SmsTemplateCode
	}
	if patch.UserIds != nil {
		merged.UserIds = patch.UserIds
	}
	if patch.Emails != nil {
		merged.Emails = patch.Emails
	}
	if patch.Phones != nil {
		merged.Phones = patch.Phones
	}
	return merged
}

func (s *NotificationRuleService) Delete(ctx context.Context, req *notifyV1.DeleteNotificationRuleRequest) (*emptypb.Empty, error) {
	if req == nil || req.GetId() == 0 {
		return nil, errors.BadRequest("NOTIFICATION_RULE", "id is required")
	}

	tenantID, _, err := ruleScopeFor(ctx)
	if err != nil {
		return nil, err
	}

	existing, err := s.repo.Get(ctx, req.GetId(), 0)
	if err != nil {
		return nil, err
	}
	if err = ensureRuleOwned(existing, tenantID); err != nil {
		return nil, err
	}

	if err := s.repo.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// TestDispatch 按这条规则当场走一遍完整投递链：路由、渠道选择、脱敏、台账全部照旧。
//
// 刻意不"顺手把异步改成同步来测"：管理员要知道的是真投递会发生什么，改掉派发方式测的就不是
// 这条规则了。异步规则因此回 SENDING + 台账 ID，结论去台账页按那个 ID 看；
// 想当场拿到 SMTP 报错原文，用的是渠道配置页的「测试邮件」（CHANNEL_TEST_EMAIL 显式渠道直发）。
//
// 失败时以 4xx 把原始错误回出去、不返回响应体（与 SendTestEmail 一致）：这个按钮唯一有用的
// 输出就是"为什么没发出去"，把它塞进日志换一句"操作失败"等于没做这个功能。
func (s *NotificationRuleService) TestDispatch(ctx context.Context, req *notifyV1.TestDispatchNotificationRequest) (*notifyV1.TestDispatchNotificationResponse, error) {
	if req == nil || req.GetId() == 0 {
		return nil, errors.BadRequest("NOTIFICATION_RULE", "id is required")
	}

	tenantID, _, err := ruleScopeFor(ctx)
	if err != nil {
		return nil, err
	}

	rule, err := s.repo.Get(ctx, req.GetId(), 0)
	if err != nil {
		return nil, err
	}
	if err = ensureRuleOwned(rule, tenantID); err != nil {
		return nil, err
	}

	eventType := rule.GetEventType()
	if ch := rule.GetChannel(); ch == notifyV1.Channel_INTERNAL {
		return nil, errors.BadRequest("NOTIFICATION_RULE",
			"rule routes to INTERNAL: internal messages need a real message body, send one from the internal-message page instead")
	}

	target, channelID, err := s.testDispatchTarget(ctx, rule, req.GetTarget())
	if err != nil {
		return nil, err
	}

	title, content := ruleTestNotificationCopy(rule.GetId(), eventType.String())
	if req.GetTitle() != "" {
		title = req.GetTitle()
	}
	if req.GetContent() != "" {
		content = req.GetContent()
	}

	sendReq := &notifyV1.SendDirectNotificationRequest{
		EventType:      eventType,
		ChannelId:      channelID,
		Target:         target,
		Title:          title,
		Content:        content,
		OperatorUserId: trans.Ptr(operatorIDOf(ctx)),
		RuleId:         trans.Ptr(rule.GetId()),
	}
	// WEBHOOK 规则的测试按规则参数直发（参数跟着规则走，渠道行只是遗留回退）。
	if rule.GetChannel() == notifyV1.Channel_WEBHOOK {
		secret, secretErr := decryptRuleSecret(rule)
		if secretErr != nil {
			return nil, errors.BadRequest("NOTIFICATION_RULE", "decrypt webhook secret: "+secretErr.Error())
		}
		sendReq.WebhookUrl = trans.Ptr(rule.GetWebhookUrl())
		sendReq.WebhookSecret = secret
		if style := rule.GetWebhookSignStyle(); style != "" {
			sendReq.WebhookSignStyle = trans.Ptr(style)
		}
		sendReq.WebhookPayloadTemplate = trans.Ptr(rule.GetWebhookPayloadTemplate())
	}

	resp, err := s.notifier.SendDirect(ctx, sendReq)
	if err != nil {
		s.log.Errorf("test dispatch of rule [%d] (%s → %s) to [%s] failed: %v",
			rule.GetId(), eventType.String(), rule.GetChannel().String(), target, err)

		return nil, errors.BadRequest("NOTIFICATION_RULE", err.Error())
	}

	s.log.Infof("test dispatch of rule [%d] by operator [%d]: delivery [%d] %s",
		rule.GetId(), operatorIDOf(ctx), resp.GetDeliveryId(), resp.GetStatus().String())

	return &notifyV1.TestDispatchNotificationResponse{
		DeliveryId: resp.GetDeliveryId(),
		Status:     resp.GetStatus(),
	}, nil
}

// operatorIDOf 测试投递的操作人（仅台账归类用）。
func operatorIDOf(ctx context.Context) int64 {
	id, _ := viewerUserIDFromContext(ctx)
	return id
}

// testDispatchTarget 定出这次测试投递的目标地址，以及该钉住哪一条渠道配置。
//
// 管理员填了就用它（这是"我要发到这个地址"的显式决定，与登记值无关）。
// 留空时只有 WEBHOOK 兜得出默认值——且现在兜的是规则自己配的 webhook_url（参数跟着
// 规则走）：那条渠道登记值已废弃，不再从渠道行兜底。EMAIL 没有可兜的收件地址，
// 留空即报错；SMS/EXT 同理必填（SMS 还要渠道测试发验证码，由 SendTestEmail 入口负责）。
func (s *NotificationRuleService) testDispatchTarget(ctx context.Context, rule *notifyV1.NotificationRule, requested string) (string, *int64, error) {
	if target := strings.TrimSpace(requested); target != "" {
		return target, nil, nil
	}

	if rule.GetChannel() != notifyV1.Channel_WEBHOOK {
		return "", nil, errors.BadRequest("NOTIFICATION_RULE", "target is required for a "+rule.GetChannel().String()+" channel")
	}

	if rule.GetWebhookUrl() == "" {
		return "", nil, errors.BadRequest("NOTIFICATION_RULE", fmt.Sprintf("rule [%d] has no webhook_url configured", rule.GetId()))
	}

	return rule.GetWebhookUrl(), nil, nil
}

// ruleTestNotificationCopy 测试投递的缺省文案（请求显式给 title/content 时被覆盖）。
func ruleTestNotificationCopy(ruleID int64, eventType string) (string, string) {
	title := fmt.Sprintf("通知规则测试 #%d", ruleID)
	content := fmt.Sprintf("这是一条测试通知（规则 #%d，事件类型 %s）。收到本消息说明该通知规则的渠道链路工作正常。", ruleID, eventType)
	return title, content
}
