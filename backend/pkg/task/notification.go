package task

// 通知域 asynq 任务类型常量与载荷。
//
// 命名约束：任务类型互不为前缀——ServeMux 精确匹配失败后按前缀兜底路由，
// 互为前缀会让 payload 被路由到错误的 handler 解码失败（历史教训见 AGENTS.md）。
// notification.dispatch 与 notification.delivery.sweep 在 "notification.dis/del" 处分叉，安全。

// NotificationDispatchTaskType 单条通知异步投递任务（同步派发失败退回同步、异步规则入队）。
const NotificationDispatchTaskType = "notification.dispatch"

// NotificationDispatchTaskData 异步投递载荷。
// 台账不存正文快照且 target 已脱敏，所以载荷必须自带投递所需的正文原文；
// 重试不重新解析模板（SendDirect 落台账前就渲染好了）。
// RuleId 非零 = 这次投递由某条路由规则的参数驱动（webhook 四件套/SMS 模板在规则行上）：
// 载荷只带规则 ID，重放时重读规则行现取参数——密钥的密文永远不进 Redis。
type NotificationDispatchTaskData struct {
	DeliveryId int64             `json:"deliveryId"`
	Target     string            `json:"target"`
	Title      string            `json:"title"`
	Content    string            `json:"content"`
	Params     map[string]string `json:"params,omitempty"`
	RuleId     int64             `json:"ruleId,omitempty"`
}

// NotificationDeliverySweepTaskType 台账清扫周期任务：把超期停留在 SENDING 的行定案 FAILED（只定案不补投）。
const NotificationDeliverySweepTaskType = "notification.delivery.sweep"

// NotificationDeliverySweepCronSpec 清扫周期：每 5 分钟。
const NotificationDeliverySweepCronSpec = "*/5 * * * *"

// NotificationDeliverySweepTaskData 空载荷：清扫阈值走环境变量（NOTIFICATION_DELIVERY_STALE_MINUTES）。
type NotificationDeliverySweepTaskData struct{}

// NotificationFanoutTaskType 事件订阅扇出任务：把一次业务事件按通知路由规则扇给所有订阅者。
// 内容事件（post.*/page.* 发布/更新）从写路径入队（请求不等投递），worker 里按规则逐条投递。
const NotificationFanoutTaskType = "notification.fanout"

// NotificationFanoutTaskData 订阅扇出载荷。文案由发射方组装定稿（不做模板渲染），
// 扇出侧只负责按规则拆受众；TenantID>0 = 定向扇出（平台规则 ∪ 该租户自己的规则）。
type NotificationFanoutTaskData struct {
	EventType string `json:"eventType"`
	TenantID  int64  `json:"tenantId,omitempty"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	RelatedId int64  `json:"relatedId,omitempty"`
}
