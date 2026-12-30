package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/tx7do/go-crud/entgo/mixin"
)

// NotificationChannel holds the schema definition for the NotificationChannel entity.
// 通知渠道花名册：tenant_id=0 为平台全局渠道（全类型，平台管理员维护）；
// tenant_id>0 为租户自有渠道（租户管理员仅可自建 WEBHOOK/EXT_* 类型，自管本租户渠道）。
// 故意不挂 TenantID mixin：异步派发的 ctx 没有 viewer，mixin 的 fail-closed 策略会杀掉投递链
// （密码重置邮件还要跨租户读平台 SMTP 池）；tenant_id 是普通列，租户谓词由服务层手工加。
type NotificationChannel struct {
	ent.Schema
}

func (NotificationChannel) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{
			Table:     "notification_channels",
			Charset:   "utf8mb4",
			Collation: "utf8mb4_bin",
		},
		entsql.WithComments(true),
		schema.Comment("通知渠道表（EMAIL/SMS/WEBHOOK/EXT 花名册；0=平台全局 >0=租户自有）"),
	}
}

// Fields of the NotificationChannel.
func (NotificationChannel) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("tenant_id").
			Comment("归属租户：0=平台全局；>0=租户自有（仅 WEBHOOK/EXT_* 类型）").
			Default(0),

		field.String("name").
			Comment("渠道名称（(tenant_id, name) 内唯一）").
			NotEmpty(),
		field.Enum("type").
			Comment("渠道类型（成员名与 proto Type 枚举逐字相同；Nillable 与全域枚举列同规：copier 枚举转换是指针↔指针对）。EXT_* 扩展渠道的配置整包存 settings 列").
			NamedValues(
				"Email", "EMAIL",
				"Webhook", "WEBHOOK",
				"Sms", "SMS",
				// ---- 扩展渠道（EXT：settings 列承载配置，proto Type 段位 100+）----
				"WecomApp", "WECOM_APP", "DingtalkApp", "DINGTALK_APP", "FeishuApp", "FEISHU_APP", "Wechat", "WECHAT",
				"Telegram", "TELEGRAM", "Slack", "SLACK", "Discord", "DISCORD", "Teams", "TEAMS",
				"Gchat", "GCHAT", "Webex", "WEBEX", "Line", "LINE", "Matrix", "MATRIX",
				"Mattermost", "MATTERMOST", "Rocketchat", "ROCKETCHAT", "Zulip", "ZULIP",
				"Bark", "BARK", "Ntfy", "NTFY", "Gotify", "GOTIFY", "Serverchan", "SERVERCHAN",
				"Wxpusher", "WXPUSHER", "Pushover", "PUSHOVER", "Pushbullet", "PUSHBULLET", "Pushdeer", "PUSHDEER",
				"Jpush", "JPUSH", "Getui", "GETUI",
				"Huaweisms", "HUAWEISMS", "Yunpian", "YUNPIAN", "Twilio", "TWILIO", "Vonage", "VONAGE",
				"Whatsapp", "WHATSAPP",
				"Mailgun", "MAILGUN", "Sendgrid", "SENDGRID", "Postmark", "POSTMARK",
				"Ifttt", "IFTTT", "Join", "JOIN", "Homeassistant", "HOMEASSISTANT",
				"Datadog", "DATADOG", "Opsgenie", "OPSGENIE", "Pagerduty", "PAGERDUTY",
			).
			Default("EMAIL").
			Optional().
			Nillable(),
		field.String("smtp_host").
			Comment("SMTP 服务器地址").
			Optional().
			Nillable(),
		field.Uint32("smtp_port").
			Comment("SMTP 端口（25/465/587）").
			Optional().
			Nillable(),
		field.String("smtp_username").
			Comment("SMTP 用户名").
			Optional().
			Nillable(),
		field.String("smtp_password").
			Comment("SMTP 密码/授权码（AES-GCM 加密存储）").
			Sensitive().
			Optional().
			Nillable(),
		field.String("smtp_from").
			Comment("发件人地址").
			Optional().
			Nillable(),
		field.String("smtp_from_name").
			Comment("发件人显示名（收件客户端直接显示该名）").
			Optional().
			Nillable(),
		field.Enum("smtp_tls").
			Comment("加密方式").
			NamedValues(
				"None", "NONE",
				"StartTls", "START_TLS",
				"Ssl", "SSL",
			).
			Default("START_TLS").
			Optional().
			Nillable(),

		// WEBHOOK 渠道的四列（Deprecated 2026-12 订阅并入路由规则：参数跟着规则走，
		// 服务层路由不再读取本四列；列保留兼容存量数据，sender 遗留回退路径仍可读）。
		field.String("webhook_url").
			Comment("Webhook 回调地址（仅 WEBHOOK 渠道；已废弃，参数在规则行）").
			Optional().
			Nillable(),
		field.String("webhook_secret").
			Comment("Webhook 签名密钥（AES-GCM 加密存储；已废弃，参数在规则行）").
			Sensitive().
			Optional().
			Nillable(),
		// 出站风格与载荷模板：同属"这一条 webhook 到底发成什么形状"。
		field.Enum("webhook_sign_style").
			Comment("Webhook 出站风格（已废弃，参数在规则行）").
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
			Comment("Webhook 载荷模板（{{占位符}} 渲染；已废弃，参数在规则行）").
			Optional().
			Nillable(),
		field.Enum("sms_provider").
			Comment("短信服务商（Type=SMS 专用）").
			NamedValues(
				"Aliyun", "ALIYUN",
				"Tencent", "TENCENT",
			).
			Optional().
			Nillable(),
		field.String("sms_access_key_id").
			Comment("服务商访问密钥 ID").
			Optional().
			Nillable(),
		field.String("sms_access_secret").
			Comment("SMS 访问密钥（AES-GCM 加密落库）").
			Optional().
			Nillable(),
		field.String("sms_sign_name").
			Comment("短信签名").
			Optional().
			Nillable(),
		field.String("sms_template_code").
			Comment("验证码模板 Code（服务商侧审核）").
			Optional().
			Nillable(),
		field.String("sms_app_id").
			Comment("腾讯云 SmsAppId（阿里云不使用）").
			Optional().
			Nillable(),
		field.String("sms_region").
			Comment("腾讯云地域（阿里云不使用）").
			Optional().
			Nillable(),
		field.String("settings").
			Comment("扩展渠道（EXT_* 类型）配置整包：JSON，sensitive 字段加密落库；EMAIL/WEBHOOK 不使用").
			Optional().
			Nillable(),
	}
}

// Mixin of the NotificationChannel.
func (NotificationChannel) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixin.AutoIncrementId64{},
		mixin.TimeAt{},
		mixin.OperatorID64{},
		mixin.Remark{},
		mixin.SwitchStatus{},
	}
}

// Indexes of the NotificationChannel.
func (NotificationChannel) Indexes() []ent.Index {
	return []ent.Index{
		// 渠道名唯一性按 (tenant_id, name) 收敛：平台与各租户可同名。
		// 旧的全局唯一索引 uidx_notification_channel_name 由迁移钩子删除（ent 只加不删）。
		index.Fields("tenant_id", "name").Unique().
			StorageKey("uidx_notification_channel_tenant_name"),
	}
}
