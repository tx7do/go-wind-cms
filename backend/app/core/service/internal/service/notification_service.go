package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	kratosErrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/hibiken/asynq"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	pkgcrypto "github.com/tx7do/go-utils/crypto"
	"github.com/tx7do/go-utils/id"
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"

	appViewer "go-wind-cms/pkg/entgo/viewer"

	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/channel"
	"go-wind-cms/pkg/task"
)

// NotificationService 通知投递：把"某个业务事件要通知某人"落成一次真实投递 + 一条台账。
//
// 与站内信（InternalMessageService）的分工：站内信是"消息本体 + 收件箱"的内容域，
// 本服务是"某事件经某渠道投递出去的结果"的投递域。站内信自己也是一种渠道
// （InternalMessageSender 注册为 Channel_INTERNAL），生产点经 Notifier 缝走这里。
type NotificationService struct {
	notifyV1.UnimplementedNotificationServiceServer

	log          *log.Helper
	deliveryRepo *data.NotificationDeliveryRepo
	ruleRepo     *data.NotificationRuleRepo
	templateRepo *data.NotificationTemplateRepo
	channels     *channel.Registry

	// taskEnqueuer 异步派发能力。默认 nil（asynq 未配置）＝全部事件走同步投递；
	// 配置后由 asynq_server.go 的 RegisterTaskEnqueuer 注入。
	taskEnqueuer TaskEnqueuer

	// internalMessages 站内信内容域缝（INTERNAL 受众的锚点消息与偏好语言查询）。
	// 构造期留 nil，装配期 RegisterInternalMessages 注入（与 RegisterNotifier 同款解环）。
	internalMessages InternalMessageSeam
}

// TaskEnqueuer 异步任务入队能力（由 TaskService 实现，装配期注入）。
type TaskEnqueuer interface {
	NewTask(typeName string, msg any, opts ...asynq.Option) error
}

func NewNotificationService(
	ctx *bootstrap.Context,
	deliveryRepo *data.NotificationDeliveryRepo,
	ruleRepo *data.NotificationRuleRepo,
	templateRepo *data.NotificationTemplateRepo,
	channelRegistry *channel.Registry,
) *NotificationService {
	return &NotificationService{
		log:          ctx.NewLoggerHelper("notification/service/core-service"),
		deliveryRepo: deliveryRepo,
		ruleRepo:     ruleRepo,
		templateRepo: templateRepo,
		channels:     channelRegistry,
	}
}

// RegisterTaskEnqueuer 注入 asynq 任务入队能力，与 InternalMessageService 同模式：
// 构造期留 nil（＝纯同步投递），装配期由 NewAsynqServer 覆盖。
func (s *NotificationService) RegisterTaskEnqueuer(enqueuer TaskEnqueuer) {
	s.taskEnqueuer = enqueuer
}

// dispatchRoute 一次投递的路由结论：走哪个渠道、要不要交给队列、锚在哪条规则。
//
// 三个答案来自同一行 notification_rules（见 resolveRoute），刻意不分开取：
// "渠道"与"派发方式"是同一个决定的两面，分两处查会允许它们在两次读之间漂移。
// ruleID 为 0 = 显式渠道直发（无规则参与）；非零 = 规则驱动（异步重放按它回读规则参数）。
type dispatchRoute struct {
	channel notifyV1.Channel
	isAsync bool
	ruleID  int64
}

// resolveRoute 决定本次投递的渠道与派发方式。
//
// 数据源是 notification_rules。每次都查库、不在进程内缓存：这张表存在的意义就是
// "不发版改路由"，缓存会让改完规则后的行为取决于进程何时重启；代价是一次投递
// 多一条走 (tenant_id, event_type) 索引的读，量级可忽略。
// 同一事件允许多条规则（订阅并入路由规则）：按 tenant_id ASC, id ASC 取**首条**
//（平台规则 tenant_id=0 靠前）——首条回答路由；其余规则由订阅扇出逐条消费，不在这里抢路由。
//
// 请求显式带 channel 时覆盖规则行的渠道（配置页测试投递就靠它点名某一条渠道）。
// 规则缺行时是否放行这个显式渠道，判据是"这次投递的决定是否完整"：
// 点了名的渠道 + 同步投递是一个完整决定，放它过去；两者都没有则必须报错——
// 没有路由的事件不是"暂时没配好"，而是"没人决定过它该发去哪"，静默丢掉等于吞掉一条通知。
func (s *NotificationService) resolveRoute(ctx context.Context, req *notifyV1.SendDirectNotificationRequest) (*dispatchRoute, error) {
	rules, err := s.ruleRepo.ListEnabledByEventType(ctx, req.GetEventType())
	if err != nil {
		return nil, err
	}

	if len(rules) == 0 {
		if ch := req.GetChannel(); ch != notifyV1.Channel_CHANNEL_UNSPECIFIED {
			return &dispatchRoute{channel: ch}, nil
		}
		return nil, fmt.Errorf("no enabled channel routing rule for event type %s: configure it on the notification-rules page", req.GetEventType().String())
	}

	rule := rules[0]
	ch := req.GetChannel()
	if ch == notifyV1.Channel_CHANNEL_UNSPECIFIED {
		ch = rule.GetChannel()
	}

	return &dispatchRoute{channel: ch, isAsync: rule.GetIsAsync(), ruleID: rule.GetId()}, nil
}

const (
	// notificationDispatchMaxRetry 异步派发的重试上限。
	// 短（3 次）是因为载荷带通知正文：多出来的尝试只是把明文在 Redis 里多留几轮。
	notificationDispatchMaxRetry = 3

	// notificationDispatchMaxAttempts 一次派发的总尝试次数 = 首次 + 重试额度。
	// asynq 的 MaxRetry 只数"重试"，台账的 attempts 数"尝试（含首次）"，
	// 差这一行换算写在常量里，别让 handler 拿 attempts 去比 MaxRetry。
	notificationDispatchMaxAttempts = notificationDispatchMaxRetry + 1

	// notificationDispatchTimeout 单次尝试的超时。
	// mailer 用 DialContext 拨号，故该超时能真正掐断 SMTP 握手（否则 asynq 的超时只杀任务、不杀连接）。
	notificationDispatchTimeout = 30 * time.Second
)

// SendDirect 投递一条通知并落台账。实现 Notifier 接口。
//
// 台账先落 SENDING 再投递：进程在 SMTP 握手中途被杀时，留下一条永远停在 SENDING 的行，
// 这就是"发了一半"的唯一线索（若改成发完再写，这种情况连痕迹都没有）。
//
// 规则行标为异步的事件不在这里等投递结果：入队即返回 SENDING，
// 结论由 AsyncNotificationDispatch 回写同一行台账（见 dispatchAsync 的三种出口）。
//
// 不读 viewer：站内信经缝投递在系统上下文里跑，没有操作人。操作人由调用方
// 显式传入 OperatorUserId，只用于台账归类。
func (s *NotificationService) SendDirect(ctx context.Context, req *notifyV1.SendDirectNotificationRequest) (*notifyV1.SendNotificationResponse, error) {
	if req == nil || req.GetTarget() == "" {
		return nil, errors.New("notification target is required")
	}

	// 模板渲染在落台账之前：异步派发的载荷装的是渲染结果，重试不再解析模板，
	// 实际发出的内容与落账时一致。
	if req.GetTemplateCode() != "" {
		if err := s.applyTemplate(ctx, req); err != nil {
			return nil, err
		}
	}

	if req.GetTitle() == "" || req.GetContent() == "" {
		return nil, errors.New("notification title and content are required")
	}

	route, err := s.resolveRoute(ctx, req)
	if err != nil {
		return nil, err
	}
	ch := route.channel
	// 规则锚进请求：webhookParamsOf 用它给 WebhookParams.ID 定锚（台账 channel_id 落它），
	// 异步载荷的 RuleId 同源。显式渠道直发时保持 0。
	if route.ruleID != 0 && req.GetRuleId() == 0 {
		req.RuleId = trans.Ptr(route.ruleID)
	}

	// WEBHOOK 规则参数直通：直发点了 WEBHOOK 却没带参数时，参数跟着规则走——
	// 从该事件首条 WEBHOOK 规则回填（含解密密钥）。规则上没配（或没有 WEBHOOK 规则）
	// 保持请求原样，sender 回落渠道行遗留语义（渠道页测试、老调用方不受影响）。
	if ch == notifyV1.Channel_WEBHOOK {
		s.attachWebhookRuleParams(ctx, req)
	}

	return s.sendViaRoute(ctx, req, route)
}

// sendViaRoute 路由结论在手后的公共下半场：落台账 → 选 sender → 同步拨号或入队。
//
// SendDirect（resolveRoute 之后）与订阅扇出（规则本身就是路由结论，绕过 resolveRoute
// ——扇出若再走路由解析会拿到"首条规则"，把 B 规则的投递按 A 规则派发）两条路共用。
func (s *NotificationService) sendViaRoute(
	ctx context.Context,
	req *notifyV1.SendDirectNotificationRequest,
	route *dispatchRoute,
) (*notifyV1.SendNotificationResponse, error) {
	ch := route.channel

	now := time.Now()
	delivery, err := s.deliveryRepo.Create(ctx, &notifyV1.NotificationDelivery{
		EventType:       trans.Ptr(req.GetEventType()),
		Channel:         trans.Ptr(ch),
		ChannelId:       req.ChannelId,
		RecipientUserId: req.RecipientUserId,
		RelatedId:       req.RelatedId,
		RequestId:       trans.Ptr(resolveRequestId(req)),
		Target:          trans.Ptr(maskTarget(ch, req.GetTarget())),
		Status:          trans.Ptr(notifyV1.DeliveryStatus_SENDING),
		CreatedBy:       req.OperatorUserId,
		CreatedAt:       timeutil.TimeToTimestamppb(&now),
	})
	if err != nil {
		return nil, err
	}
	deliveryId := delivery.GetId()

	sender, registered := s.channels.Sender(ch)
	if !registered {
		// 路由表指向了没有实现的渠道 = 代码 bug，不是配置问题 → FAILED。
		reason := fmt.Sprintf("channel %s is not registered", ch.String())
		recordErr := s.markResult(ctx, deliveryId, &data.DeliveryOutcome{
			Status:    notifyV1.DeliveryStatus_FAILED,
			LastError: reason,
		})
		// 这次调用本来就失败了，所以回写失败可以并进来一起报（errors.Join 保留 errors.Is 链）。
		return &notifyV1.SendNotificationResponse{
			DeliveryId: deliveryId,
			Status:     notifyV1.DeliveryStatus_FAILED,
		}, errors.Join(errors.New(reason), recordErr)
	}

	if route.isAsync {
		if resp, dispatched, dispatchErr := s.dispatchAsync(ctx, deliveryId, req, route, sender); dispatched {
			return resp, dispatchErr
		}
	}

	return s.deliver(ctx, deliveryId, req, sender)
}

// resolveRequestId 台账的幂等锚：调用方给了就用，没给则服务端生成。
//
// 生成而非留空：这一列是排障时"一次调用 → 若干条投递"的唯一抓手，
// 留空等于让台账里最该串起来的那条线全是 NULL。
func resolveRequestId(req *notifyV1.SendDirectNotificationRequest) string {
	if v := strings.TrimSpace(req.GetRequestId()); v != "" {
		return v
	}
	return id.NewGUIDv4(false)
}

// applyTemplate 按 template_code 解析模板并渲染 title/content，覆盖请求里的同名入参。
//
// 模板不存在/停用/渲染失败一律报错上抛：调用方显式点名了一个模板，静默降级为直发
// 等于把"文案没人管"藏进成功日志。停用与不存在分开说——前者是运营动作，后者是代码 bug。
func (s *NotificationService) applyTemplate(ctx context.Context, req *notifyV1.SendDirectNotificationRequest) error {
	if s.templateRepo == nil {
		return fmt.Errorf("notification template %q not found: template repo is not wired", req.GetTemplateCode())
	}
	tpl, err := s.templateRepo.GetByCode(ctx, req.GetTemplateCode())
	if err != nil {
		return err
	}
	if tpl == nil {
		return fmt.Errorf("notification template %q not found", req.GetTemplateCode())
	}
	if !tpl.GetIsEnabled() {
		return fmt.Errorf("notification template %q is disabled", req.GetTemplateCode())
	}

	title, err := renderTemplate(tpl.GetTitleTemplate(), req.GetTemplateVars())
	if err != nil {
		return fmt.Errorf("render template %q title: %w", req.GetTemplateCode(), err)
	}
	content, err := renderTemplate(tpl.GetContentTemplate(), req.GetTemplateVars())
	if err != nil {
		return fmt.Errorf("render template %q content: %w", req.GetTemplateCode(), err)
	}

	req.Title = title
	req.Content = content
	return nil
}

// deliver 当场投递并回写台账结论。同步事件、以及入队失败的兜底共用这一条路。
func (s *NotificationService) deliver(
	ctx context.Context,
	deliveryId int64,
	req *notifyV1.SendDirectNotificationRequest,
	sender channel.Sender,
) (*notifyV1.SendNotificationResponse, error) {
	outcome, sendErr := s.sendOnce(ctx, req, sender)
	// 当场投递就是一次尝试：不让 attempts 只在异步路径有意义，否则"SENT 但 attempts=0"
	// 这种行会逼着每个读台账的人先回忆哪条路写过这一列。
	outcome.Attempts = trans.Ptr(uint32(1))

	recordErr := s.markResult(ctx, deliveryId, outcome)
	resp := &notifyV1.SendNotificationResponse{
		DeliveryId: deliveryId,
		Status:     outcome.Status,
	}
	if sendErr != nil {
		// 投递本来就失败：两个事实一起报，调用方没有"重发"可失去（它已经在处理一次失败了）。
		return resp, errors.Join(sendErr, recordErr)
	}

	// 信已经出去了，回写失败**不回错**给业务侧：站内信的调用方看到 error 就可能整单重试，
	// 于是"台账写砸"这个可观测性缺陷被换成了"用户收到两份通知"。markResult 的日志带 delivery id，
	// 台账那一行停在 SENDING，由 notification.delivery.sweep 定案（它会把 attempts 一起留着）。
	return resp, nil
}

// sendOnce 拨一次 + 给出该写进台账的结论，但不落库（写不写、什么时候写由调用方决定）。
//
// 分类只有一条判据：渠道有没有"真的试过"。配置类错误（没配/没启用/类型不对）＝一条都没发出去
// → SKIPPED；其余（认证被拒、连接超时、对方 5xx）＝拨过号了 → FAILED。
// 调用方的回话文案就靠这个区分，异步路径还靠它决定"值不值得重试"（见 AsyncNotificationDispatch）。
func (s *NotificationService) sendOnce(
	ctx context.Context,
	req *notifyV1.SendDirectNotificationRequest,
	sender channel.Sender,
) (*data.DeliveryOutcome, error) {
	receipt, sendErr := sender.Send(ctx, &channel.SendRequest{
		Target:          req.GetTarget(),
		Title:           req.GetTitle(),
		Content:         req.GetContent(),
		EventType:       req.GetEventType(),
		ChannelID:       req.GetChannelId(),
		RecipientUserID: req.GetRecipientUserId(),
		OperatorUserID:  req.GetOperatorUserId(),
		RelatedID:       req.GetRelatedId(),
		Params:          req.GetParams(),
		Webhook:         webhookParamsOf(req),
		SmsTemplateCode: req.GetSmsTemplateCode(),
	})
	if sendErr == nil {
		sentAt := time.Now()
		return &data.DeliveryOutcome{
			Status: notifyV1.DeliveryStatus_SENT,
			SentAt: &sentAt,
			// 自选渠道时 Create 阶段还没有 channel_id（策略在 Sender 内部），发完补上。
			ChannelID: pickedChannelId(receipt),
			// 服务商侧消息 ID（阿里云 RequestId、IM 响应 ID 等），落台账 receipt_provider_id 对账用
			ProviderID: providerIdOf(receipt),
		}, nil
	}

	status := notifyV1.DeliveryStatus_FAILED
	if errors.Is(sendErr, channel.ErrChannelNotConfigured) {
		status = notifyV1.DeliveryStatus_SKIPPED
	}
	s.log.Errorf("notify [%s] via %s to [%s] failed: %s",
		req.GetEventType().String(), sender.Channel().String(),
		maskTarget(sender.Channel(), req.GetTarget()), sendErr.Error())

	return &data.DeliveryOutcome{
		Status: status, LastError: sendErr.Error(),
		// 失败也补这一格：账号已选出却发不出去，"走的哪条配置"恰恰是排障要先知道的那件事。
		// 压根没选出账号时 receipt 是 nil，这一格继续留空。
		ChannelID: pickedChannelId(receipt),
	}, sendErr
}

// dispatchAsync 把投递交给 asynq。三种出口：
//
//  1. 预检判定渠道用不了 → 当场落 SKIPPED/FAILED 并返回错误（dispatched=true）；
//  2. 入队成功 → 返回 SENDING，本次请求到此为止（dispatched=true）；
//  3. 队列不可用（未配 asynq / Redis 报错）→ dispatched=false，调用方走同步投递。
//
// 出口 1 存在的理由是"载荷带正文"的代价：正文一旦进队列，就要等它被消费或过期，
// 而"SMTP 压根没配"这种错误在同步请求里一次查库就能判定。
//
// 载荷只带 target/title/content + ruleId：渠道、事件、收件人、操作人都是台账已有的事实，
// 再抄一份进 Redis 只是多一个会漂移的副本；规则参数（webhook 密钥等）更不能进 Redis——
// 重放按 ruleId 重读规则行现取（withRuleParams），密文只在进程内存里短暂解密。
func (s *NotificationService) dispatchAsync(
	ctx context.Context,
	deliveryId int64,
	req *notifyV1.SendDirectNotificationRequest,
	route *dispatchRoute,
	sender channel.Sender,
) (*notifyV1.SendNotificationResponse, bool, error) {
	if s.taskEnqueuer == nil {
		return nil, false, nil
	}

	if prechecker, ok := sender.(channel.Prechecker); ok {
		if err := prechecker.Precheck(ctx, req.GetChannelId()); err != nil {
			status := notifyV1.DeliveryStatus_FAILED
			if errors.Is(err, channel.ErrChannelNotConfigured) {
				status = notifyV1.DeliveryStatus_SKIPPED
			}
			recordErr := s.markResult(ctx, deliveryId, &data.DeliveryOutcome{Status: status, LastError: err.Error()})
			s.log.Errorf("precheck notify [%s] via %s failed: %s",
				req.GetEventType().String(), sender.Channel().String(), err.Error())

			// 预检失败 = 这条调用已经要把错误回给业务侧，所以回写失败并进来一起报。
			return &notifyV1.SendNotificationResponse{
				DeliveryId: deliveryId,
				Status:     status,
			}, true, errors.Join(err, recordErr)
		}
	}

	if err := s.taskEnqueuer.NewTask(
		task.NotificationDispatchTaskType,
		&task.NotificationDispatchTaskData{
			DeliveryId: deliveryId,
			Target:     req.GetTarget(),
			Title:      req.GetTitle(),
			Content:    req.GetContent(),
			RuleId:     route.ruleID,
		},
		asynq.MaxRetry(notificationDispatchMaxRetry),
		asynq.Timeout(notificationDispatchTimeout),
	); err != nil {
		// 队列挂了不能顺带把通知丢掉：退回同步投递，结论照旧当场给出。
		s.log.Errorf("enqueue dispatch for delivery [%d] failed, falling back to inline send: %s",
			deliveryId, err.Error())
		return nil, false, nil
	}

	return &notifyV1.SendNotificationResponse{
		DeliveryId: deliveryId,
		Status:     notifyV1.DeliveryStatus_SENDING,
	}, true, nil
}

// AsyncNotificationDispatch 消费 notification.dispatch 任务：读回台账 → 记一次尝试 → 投递 → 回写结论。
//
// 幂等靠台账状态而不是任务 ID：status 不再是 SENDING 就说明这一行已经有了结论（SENT/FAILED/SKIPPED），
// asynq 的重投或归档后手工重跑都在这里止步，不会再发第二封。
// 由此推出重试的写法：还有额度的失败**必须**留在 SENDING，否则重投一进门就被这道幂等门挡掉，
// 重试额度等于没有（下面逐条注明）。
// 这是"至少一次投递 + 结果行幂等"，不是精确一次：进程在"邮件已发出、结论未回写"之间被杀，
// 重试仍会再发一封 —— ent 给不了条件更新（CAS）的影响行数，本就不该假装能做到。
// **结论回写失败也返回错误**，于是 asynq 会重投、可能再发一封。刻意如此 ——
// 让"重试后台账终于对上"胜过"台账把已送达的一行走成 swept/FAILED"。
// 下面每条 markResult 的去处都注明了这一点（两处 SkipRetry 分支例外，它们从没拨过号）。
//
// 不注入 viewer：台账与渠道配置两张表都没有租户列，这条链路上的读写本来就不经租户谓词。
func (s *NotificationService) AsyncNotificationDispatch(ctx context.Context, _ string, payload *task.NotificationDispatchTaskData) error {
	if payload == nil || payload.DeliveryId == 0 {
		return errors.New("notification dispatch payload is empty")
	}
	deliveryId := payload.DeliveryId

	row, err := s.deliveryRepo.Get(ctx, deliveryId)
	if err != nil {
		// 台账行是入队之前单独提交的，这里读不到＝DB 侧临时故障（或行被手工删了）→ 交给重试。
		return err
	}
	if row.GetStatus() != notifyV1.DeliveryStatus_SENDING {
		s.log.Infof("delivery [%d] already settled as %s, skip dispatch", deliveryId, row.GetStatus().String())
		return nil
	}

	sender, registered := s.channels.Sender(row.GetChannel())
	if !registered {
		// 装配期之后渠道不会消失，走到这里只能是代码 bug：重试不会改变结论。
		reason := fmt.Sprintf("channel %s is not registered", row.GetChannel().String())
		recordErr := s.markResult(ctx, deliveryId, &data.DeliveryOutcome{
			Status:    notifyV1.DeliveryStatus_FAILED,
			LastError: reason,
		})
		// SkipRetry 保住：这一行从没拨过号，为一次没落库的结论重投，
		// 等于把明文正文在队列里多留一轮。代价写在 markResult 的日志里（这一行由清扫定案）。
		return errors.Join(fmt.Errorf("%s: %w", reason, asynq.SkipRetry), recordErr)
	}

	// 先记账再拨号：attempts 是"这一次真的试过"的痕迹，若和结论一起写，
	// 进程死在握手中途就只剩下一个孤零零的 SENDING，看不出试到第几次。
	attempts := row.GetAttempts() + 1
	if err = s.deliveryRepo.MarkAttempted(ctx, deliveryId, attempts); err != nil {
		return err
	}

	req := dispatchRequest(row, payload)
	// 规则驱动的投递在重放时回读规则行，把 webhook 参数/SMS 模板现取回来
	//（载荷里只有 ruleId，密钥密文从未进队列）。规则行被删 = 放弃规则参数，
	// 走遗留渠道行语义兜底（attachWebhookRuleParams 同一款回落）。
	if err = s.withRuleParams(ctx, req, payload.RuleId); err != nil {
		return err
	}

	outcome, sendErr := s.sendOnce(ctx, req, sender)
	if sendErr == nil {
		// 唯一的"上抛即补救"出口：信已发出而结论没落库，这一行还停在 SENDING，
		// 交给 asynq 重试比留给清扫写成 FAILED 诚实 —— 代价是重试会再拨一次号（第二封信），
		// 这正是已经认下的"至少一次投递"，不是新引入的语义。
		return s.markResult(ctx, deliveryId, outcome)
	}

	// 配置类错误（渠道在这之间被关掉/删了）重试不会改变结论，而载荷里是明文正文：
	// 立刻定案 SKIPPED 并跳过重试，别把正文留在归档队列里等过期。
	if outcome.Status == notifyV1.DeliveryStatus_SKIPPED {
		recordErr := s.markResult(ctx, deliveryId, outcome)
		// SkipRetry 优先于回写失败：理由同上面"渠道未注册"那条，从没拨过号的行不值得多留一轮载荷。
		return errors.Join(fmt.Errorf("%w: %v", asynq.SkipRetry, sendErr), recordErr)
	}

	// 还有重试额度时**不**定案：状态留在 SENDING，只把这次的报错写进去。
	// 若在这里直接写 FAILED，asynq 重投时会撞上上面那道"status 已非 SENDING"的幂等门，
	// 于是重试额度形同虚设 —— 而 450 忙线、连接超时这类恰恰是最该重试的。
	//
	// channel_id 跟着一起写：进程死在重试中途时，这一行最后是被清扫定案的
	//（swept 那条 outcome 里没有任何渠道事实），不现在写就永远问不出它拨过哪条配置；
	// 下一次尝试从台账读回它并显式钉住同一条配置（dispatchRequest），于是"这条投递走的
	// 哪条 SMTP"对整行只有一个答案，不会前两次拨 A、第三次因为 A 被停用而改拨 B。
	if attempts < notificationDispatchMaxAttempts {
		recordErr := s.markResult(ctx, deliveryId, &data.DeliveryOutcome{
			Status:    notifyV1.DeliveryStatus_SENDING,
			LastError: outcome.LastError,
			ChannelID: outcome.ChannelID,
		})
		// 这一格回写的正是"上一次为什么失败"，写丢了不致命（下一次尝试会带着 sendErr 再来一遍），
		// 所以只并进返回值让 asynq 看见，不改变"继续重试"这个结论。
		return errors.Join(sendErr, recordErr)
	}

	// 额度用尽：最后一次尝试写 FAILED，台账就此闭环（asynq 那边同时进归档）。
	return errors.Join(sendErr, s.markResult(ctx, deliveryId, outcome))
}

// dispatchRequest 从台账行 + 载荷还原一次投递意图。
//
// target/title/content 一律取载荷：台账的 target 是脱敏后的（只够排障、不够投递），
// 正文压根没有列。其余字段（渠道、事件、收件人、操作人、关联对象）都来自台账行，
// Redis 里不多留一份身份副本。
func dispatchRequest(row *notifyV1.NotificationDelivery, payload *task.NotificationDispatchTaskData) *notifyV1.SendDirectNotificationRequest {
	return &notifyV1.SendDirectNotificationRequest{
		Target:          payload.Target,
		Title:           payload.Title,
		Content:         payload.Content,
		EventType:       row.GetEventType(),
		Channel:         row.Channel,
		ChannelId:       row.ChannelId,
		RecipientUserId: row.RecipientUserId,
		OperatorUserId:  row.CreatedBy,
		RelatedId:       row.RelatedId,
		RequestId:       row.RequestId,
	}
}

// attachWebhookRuleParams 直发路径的规则参数回填：请求点了 WEBHOOK 渠道却没带参数时，
// 从该事件首条启用的 WEBHOOK 规则把 webhook 四件套（含解密后的密钥）填进请求。
//
// 两处刻意"查不到就原地不动"：没有 WEBHOOK 规则（配置事实）→ 保持原样，sender 走
// 渠道行遗留语义；查库失败（基础设施抖动）→ 只记日志，回退同上——直发本来就不依赖
// 规则，不因回填失败把一次能发的投递掐死。密钥解密失败同理回退（宁可发无签名的
// 请求让对端拒绝，也不因一次解密故障静默吞掉投递意图）。
// 扇出路径不走这里（参数在规则上现成，见 dispatchRuleWith）。
func (s *NotificationService) attachWebhookRuleParams(ctx context.Context, req *notifyV1.SendDirectNotificationRequest) {
	if req.GetWebhookUrl() != "" {
		return // 请求已自带参数（扇出/显式指定），不覆盖
	}

	rule, err := s.ruleRepo.GetFirstEnabledWebhookRule(ctx, req.GetEventType())
	if err != nil {
		s.log.Warnf("attach webhook rule params for event [%s] failed, fall back to channel-row semantics: %s",
			req.GetEventType().String(), err.Error())
		return
	}
	if rule == nil || rule.GetWebhookUrl() == "" {
		return
	}

	secret, err := decryptRuleSecret(rule)
	if err != nil {
		s.log.Warnf("decrypt webhook secret of rule [%d] failed, fall back to channel-row semantics: %s",
			rule.GetId(), err.Error())
		return
	}

	req.WebhookUrl = trans.Ptr(rule.GetWebhookUrl())
	req.WebhookSecret = secret
	if style := rule.GetWebhookSignStyle(); style != "" {
		req.WebhookSignStyle = trans.Ptr(style)
	}
	req.WebhookPayloadTemplate = trans.Ptr(rule.GetWebhookPayloadTemplate())
	if req.GetRuleId() == 0 {
		req.RuleId = trans.Ptr(rule.GetId())
	}
}

// withRuleParams 异步重放的规则参数回填：载荷只带 ruleId，这里重读规则行
// 把 webhook 四件套/SMS 模板现取回来——密钥密文从不进 Redis。
// 规则行被删（GetRuleForDispatch 返回 nil）= 放弃规则参数，按遗留渠道行语义兜底。
func (s *NotificationService) withRuleParams(ctx context.Context, req *notifyV1.SendDirectNotificationRequest, ruleID int64) error {
	if ruleID == 0 {
		return nil
	}

	rule, err := s.ruleRepo.GetRuleForDispatch(ctx, ruleID)
	if err != nil {
		return err
	}
	if rule == nil {
		s.log.Warnf("replay dispatch of rule [%d]: rule row missing, fall back to channel-row semantics", ruleID)
		return nil
	}

	if rule.GetSmsTemplateCode() != "" {
		req.SmsTemplateCode = trans.Ptr(rule.GetSmsTemplateCode())
	}
	if req.GetWebhookUrl() != "" {
		return nil // 重放前请求已带参数（扇出路径同步投递落台账后又走异步的罕见形态），不覆盖
	}
	if rule.GetWebhookUrl() == "" {
		return nil
	}

	secret, err := decryptRuleSecret(rule)
	if err != nil {
		// 解密失败 = 规则参数不可用：与同步路径不同，这里没有渠道行语义可回退的保证
		//（规则参数优先的 sendOnce 会因 URL 空走遗留路径……但密钥已经回填不进来）。
		// 直接上抛交给 asynq 重试：ENCRYPTION_KEY 轮换导致的全量解密失败是运维事故，
		// 重试期间换回 key 就能恢复，比标 SKIPPED 永久丢掉诚实。
		return fmt.Errorf("decrypt webhook secret of rule [%d]: %w", ruleID, err)
	}

	req.WebhookUrl = trans.Ptr(rule.GetWebhookUrl())
	req.WebhookSecret = secret
	if style := rule.GetWebhookSignStyle(); style != "" {
		req.WebhookSignStyle = trans.Ptr(style)
	}
	req.WebhookPayloadTemplate = trans.Ptr(rule.GetWebhookPayloadTemplate())
	return nil
}

// decryptRuleSecret 规则行密文 → 发送用明文。无密文（未配签名）返回 nil。
func decryptRuleSecret(rule *notifyV1.NotificationRule) (*string, error) {
	stored := rule.GetWebhookSecret()
	if stored == "" {
		return nil, nil
	}
	plain, err := pkgcrypto.DecryptIfNeeded(stored)
	if err != nil {
		return nil, err
	}
	return trans.Ptr(plain), nil
}

// webhookParamsOf 把请求上已回填的规则参数折成 sender 契约；
// 无参数返回 nil = sender 走渠道行遗留路径。
func webhookParamsOf(req *notifyV1.SendDirectNotificationRequest) *channel.WebhookParams {
	if req.GetWebhookUrl() == "" {
		return nil
	}
	return &channel.WebhookParams{
		ID:              req.GetRuleId(),
		URL:             req.GetWebhookUrl(),
		Secret:          req.GetWebhookSecret(),
		SignStyle:       req.GetWebhookSignStyle(),
		PayloadTemplate: req.GetWebhookPayloadTemplate(),
	}
}

// pickedChannelId 把回执里的渠道 ID 转成台账的可选列（0/无回执 → nil，表示不修改）。
func providerIdOf(receipt *channel.SendReceipt) *string {
	if receipt == nil || receipt.ProviderID == "" {
		return nil
	}
	return trans.Ptr(receipt.ProviderID)
}

func pickedChannelId(receipt *channel.SendReceipt) *int64 {
	if receipt == nil || receipt.ChannelID == 0 {
		return nil
	}
	return trans.Ptr(receipt.ChannelID)
}

const (
	// deliverySweepDefaultStaleAfter 一行台账在 SENDING 待多久算"再也不会有结论"。
	//
	// 15 分钟是照着异步派发的预算放的：最多 4 次尝试 × asynq.Timeout 30s，加 asynq 的默认退避
	// `n^4 + 15 + rand(0..29)*(n+1)` 秒（n 是 msg.Retried）。三次退避落在 15~44 / 16~74 / 31~118 秒
	// ——退避带随机数，预算是个区间：**退避合计 62~236s，加满 4 次 30s 的处理时间后最坏 ≈ 356s ≈ 5.9 分钟**。
	// 阈值取缺省 15 分钟 = 最坏预算的 2.5 倍，余量是给队列积压的。
	deliverySweepDefaultStaleAfter = 15 * time.Minute

	// deliverySweepMinStaleAfter 环境变量允许调到的下限。
	// 低于上面 5.9 分钟的最坏预算就会把"还在重试"的投递扫成 FAILED —— 而定案的行会被
	// AsyncNotificationDispatch 的幂等门挡掉，等于清扫亲手取消了一次还能救的投递。宁慢不误。
	deliverySweepMinStaleAfter = 10 * time.Minute

	// deliverySweepBatch 单批上限：一次清扫不止一批时循环推进，
	// 每批的 UPDATE 都会把行移出 SENDING 集合，所以循环必然收敛（并发定案的行返回 0 也会退出）。
	deliverySweepBatch = 500
)

// AsyncDeliverySweep 清扫超期未结算的台账行：SENDING 待够久 → FAILED + 原因。
//
// 系统级常驻定时任务（每 5 分钟），handler 在此、周期注册在 asynq_server（与
// flow.schedule.tick 同构：代码常驻、任务管理页不可见不可停）。
//
// 补的洞：台账先落 SENDING 再投递，于是"进程死在拨号中途""结论回写失败（会上抛，
// 但同步路径不能因此回错给调用方、SkipRetry 两支也不为重投）""Redis 里有任务但没有消费者"
// 三种情况都会留下一行永远停在 SENDING 的记录。
//
// 代价必须写清楚：清扫与"迟但会到"是互斥的。若任务只是排在队列里没被消费（服务停了半小时），
// 清扫会先把行定案，等服务起来后幂等门会挡掉这次投递 —— 用户收不到那封通知。
// 这正是阈值要明显大于派发预算的原因，也是它可经环境变量放宽的原因；
// 反过来，阈值太小会误伤正在重试的行，所以下限被钉死。
//
// 阈值走 NOTIFICATION_DELIVERY_STALE_MINUTES（分钟），缺省 15、下限 10。
func (s *NotificationService) AsyncDeliverySweep(taskType string, _ *task.NotificationDeliverySweepTaskData) error {
	// SystemContext 与同族的系统级任务保持一致；台账本身没有租户列，这一层今天不改变读写范围。
	ctx := appViewer.NewSystemViewerContext(context.Background())

	staleAfter := s.deliveryStaleAfter(ctx)
	reason := fmt.Sprintf("swept by %s: still SENDING %s after creation, no delivery conclusion written back",
		taskType, staleAfter)

	var swept int
	for {
		count, err := s.deliveryRepo.SweepStaleSending(ctx, time.Now().Add(-staleAfter), reason, deliverySweepBatch)
		if err != nil {
			s.log.Errorf("AsyncDeliverySweep: sweep failed: %s", err.Error())
			return err
		}
		swept += count
		if count < deliverySweepBatch {
			break
		}
	}

	if swept > 0 {
		s.log.Warnf("AsyncDeliverySweep: %d stale deliveries settled as FAILED (staleAfter=%s)", swept, staleAfter)
	}

	return nil
}

// deliveryStaleAfter 解析超期阈值，坏值不静默采纳（要么按缺省、要么按下限，并且都留一条日志）。
func (s *NotificationService) deliveryStaleAfter(ctx context.Context) time.Duration {
	const envVar = "NOTIFICATION_DELIVERY_STALE_MINUTES"

	v := strings.TrimSpace(os.Getenv(envVar))
	if v == "" {
		return deliverySweepDefaultStaleAfter
	}

	minutes, err := strconv.Atoi(v)
	if err != nil || minutes <= 0 {
		s.log.Warnf("%s=%q 不是正整数分钟数，按缺省 %s 处理", envVar, v, deliverySweepDefaultStaleAfter)
		return deliverySweepDefaultStaleAfter
	}

	if after := time.Duration(minutes) * time.Minute; after >= deliverySweepMinStaleAfter {
		return after
	}

	s.log.Warnf("%s=%d 低于异步派发的重试预算，抬到下限 %s", envVar, minutes, deliverySweepMinStaleAfter)
	return deliverySweepMinStaleAfter
}

// markResult 回写台账结果，并把失败**上抛**给调用方：结论落没落库是事实，不该只活在日志里。
//
// 但"上抛到哪里"分两条，而且这条不能错：
//   - 异步路径交给 asynq —— 重试是这条链路唯一的补救机制（见 AsyncNotificationDispatch 的逐条注）；
//   - 同步路径只在"这次投递本来就失败"时并进返回值。**发送成功而回写失败时绝不把错误回给业务调用方**：
//     调用方一看错就可能重发一份通知，那才是真事故；台账这一行留给清扫定案。
//
// 这里刻意不做进程内重试：异步侧的重试机制就是 asynq，再造一个只会把"重投递"和"重写台账"
// 两件事混成一个计数器；而同步侧无论重试几次都不改变"不能回错给调用方"这个结论。
func (s *NotificationService) markResult(ctx context.Context, deliveryId int64, outcome *data.DeliveryOutcome) error {
	if err := s.deliveryRepo.MarkResult(ctx, deliveryId, outcome); err != nil {
		s.log.Errorf("write back delivery [%d] result [%s] failed, the row keeps its previous status (notification.delivery.sweep will settle it): %s",
			deliveryId, outcome.Status.String(), err.Error())

		return err
	}

	return nil
}

// ListDelivery 台账读接口。台账表本身不按租户隔离（见 ent/schema/notification_delivery.go 的 Mixin），
// 租户侧一旦放行就是全平台投递记录；判定与渠道/规则同一条缝，理由见 requireNotificationPlatformContext。
func (s *NotificationService) ListDelivery(ctx context.Context, req *paginationV1.PagingRequest) (*notifyV1.ListNotificationDeliveryResponse, error) {
	if err := requireNotificationPlatformContext(ctx, "notification deliveries"); err != nil {
		return nil, err
	}

	return s.deliveryRepo.List(ctx, req)
}

func (s *NotificationService) GetDelivery(ctx context.Context, req *notifyV1.GetNotificationDeliveryRequest) (*notifyV1.NotificationDelivery, error) {
	if req == nil || req.GetId() == 0 {
		return nil, kratosErrors.BadRequest("NOTIFICATION_DELIVERY", "id is required")
	}

	if err := requireNotificationPlatformContext(ctx, "notification deliveries"); err != nil {
		return nil, err
	}

	return s.deliveryRepo.Get(ctx, req.GetId())
}

// maskTarget 投递目标的台账脱敏：邮箱留首字符与完整域名，其余一律只留末 4 位。
//
// 台账要能排障（"到底发给了谁"），但不能变成一张全平台明文邮箱表——
// 收件地址本身已由用户资料持有，脱敏后的形态足以定位到人。
//
// INTERNAL 渠道原样存：它的"地址"就是收件用户 ID，本平台内部主键，台账本就只对
// 平台管理员开放。掩成 `****1024` 只会把台账里唯一可读的字段变成噪音。
func maskTarget(ch notifyV1.Channel, target string) string {
	if ch == notifyV1.Channel_INTERNAL {
		return target
	}

	at := strings.LastIndex(target, "@")
	if at > 0 && at < len(target)-1 {
		local := target[:at]
		return local[:1] + "***" + target[at:]
	}

	if len(target) <= 4 {
		return "****"
	}
	return "****" + target[len(target)-4:]
}
