package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/tx7do/go-crud/entgo/mixin"
)

// NotificationRule holds the schema definition for the NotificationRule entity.
//
// 通知路由规则：事件 → 渠道 + 渠道参数 + 订阅者 的一体化配置点
// （2026-12 订阅并入路由规则：原订阅实体不落 CMS，能力直接按重构后形态进本表）。
//
// 按 tenant_id 分两种角色：0=平台路由规则；>0=租户订阅规则（租户仅可订阅白名单事件）。
// 同一事件允许多条规则（一事件多渠道扇出）：路由解析按 tenant_id ASC, id ASC 取首条（平台规则靠前）。
//
// 故意不挂 TenantID mixin：异步派发的 ctx 没有 viewer，mixin 的 fail-closed 策略会杀掉整个扇出链；
// tenant_id 是普通列，租户谓词由服务层手工加（与 notification_channels 同口径）。
//
// 运行时只读 DB（缺行 + 无显式渠道即报错，不回落静态表）；
// 播种见 pkg/constants/default_data.go（空表才播，删掉不复活）。
type NotificationRule struct {
	ent.Schema
}

func (NotificationRule) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "notification_rules",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("通知路由规则表（事件 → 渠道 + 参数 + 订阅者；0=平台路由 >0=租户订阅）"),
	}
}

// Fields of the NotificationRule.
func (NotificationRule) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("tenant_id").
			Comment("归属租户：0=平台路由规则；>0=租户订阅规则").
			Default(0),

		// 枚举列一律 Optional().Nillable()：copier 的枚举转换是"指针↔指针对"，
		// 值型枚举列配可选指针 DTO 字段会失配并把 DTO 落成零值枚举（同 notification_deliveries）。
		field.Enum("event_type").
			Comment("业务事件类型（成员名与 proto 的 EventType 枚举逐字同名）").
			NamedValues(
				"InternalMessage", "INTERNAL_MESSAGE",
				"ChannelTestEmail", "CHANNEL_TEST_EMAIL",
				"SystemNotify", "SYSTEM_NOTIFY",
				"ChannelTestExt", "CHANNEL_TEST_EXT",
				"ChannelTestSms", "CHANNEL_TEST_SMS",
				"PasswordResetCode", "PASSWORD_RESET_CODE",
				"MonitorAlert", "MONITOR_ALERT",
				"QuotaExceeded", "QUOTA_EXCEEDED",
				"PostPublished", "POST_PUBLISHED",
				"PostUpdated", "POST_UPDATED",
				"PagePublished", "PAGE_PUBLISHED",
				"PageUpdated", "PAGE_UPDATED",
			).
			Optional().
			Nillable(),

		field.Enum("channel").
			Comment("投递渠道").
			NamedValues(
				"Email", "EMAIL",
				"Webhook", "WEBHOOK",
				"Internal", "INTERNAL",
				"Sms", "SMS",
				"Ext", "EXT",
			).
			Optional().
			Nillable(),

		field.Int64("channel_id").
			Comment("凭据渠道行 ID：SMS/EMAIL/EXT 规则钉凭证行用；WEBHOOK 规则不需要（参数跟着规则走）").
			Optional().
			Nillable(),

		field.Bool("is_async").
			Comment("是否异步派发（true = 入队 asynq，请求不等投递结论）").
			Default(false).
			Optional().
			Nillable(),

		// ---- WEBHOOK 规则四件套（参数跟着规则走；渠道行同名列已废弃，只作遗留回退）----
		field.String("webhook_url").
			Comment("Webhook 回调地址（WEBHOOK 规则必填）").
			Optional().
			Nillable(),

		field.String("webhook_secret").
			Comment("Webhook 签名密钥（EncryptIfNeeded 加密落库）").
			Sensitive().
			Optional().
			Nillable(),

		field.Enum("webhook_sign_style").
			Comment("Webhook 签名风格").
			NamedValues(
				"Custom", "CUSTOM",
				"None", "NONE",
				"Dingtalk", "DINGTALK",
				"Feishu", "FEISHU",
				"Wecom", "WECOM",
			).
			Default("CUSTOM").
			Optional().
			Nillable(),

		field.String("webhook_payload_template").
			Comment("Webhook 请求体模板（{{占位符}} 渲染，空=签名风格内置默认 JSON）").
			Optional().
			Nillable(),

		field.String("sms_template_code").
			Comment("服务商侧审核模板编码（SMS 规则必填，规则级覆盖渠道行同名列）").
			Optional().
			Nillable(),

		// ---- 受众三列（INTERNAL 逐 user_ids / EMAIL 逐 emails / SMS 逐 phones，一人一行台账）----
		field.JSON("user_ids", []int64{}).
			Comment("站内信收件用户ID集（INTERNAL 规则必填）").
			Optional(),

		field.JSON("emails", []string{}).
			Comment("邮件收件地址集（EMAIL 规则必填）").
			Optional(),

		field.JSON("phones", []string{}).
			Comment("短信收件号码集（SMS 规则必填）").
			Optional(),
	}
}

// Mixin of the NotificationRule.
func (NotificationRule) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AutoIncrementId64{},
		mixin.TimeAt{},
		mixin.OperatorID64{},
		mixin.IsEnabled{},
		mixin.Remark{},
	}
}

// Indexes of the NotificationRule.
func (NotificationRule) Indexes() []ent.Index {
	return []ent.Index{
		// 同一事件允许多条规则（一事件多渠道扇出）；路由取首条（平台规则排序靠前）。
		// 旧的全局唯一索引 uidx_notification_rule_event_type 由迁移钩子删除（ent 只加不删）。
		index.Fields("tenant_id", "event_type").
			StorageKey("idx_notification_rule_tenant_event"),
	}
}
