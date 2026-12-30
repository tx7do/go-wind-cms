package data

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/ent/notificationrule"
	"go-wind-cms/app/core/service/internal/data/ent/predicate"

	pkgcrypto "github.com/tx7do/go-utils/crypto"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
)

// NotificationRuleRepo 通知路由规则仓储：事件 → 渠道 + 渠道参数 + 订阅者。
//
// 这张表是 SendDirect 每次派发都要读一次的运行时真相，
// 所以查询刻意不带缓存：路由改了立刻生效，比省一次索引查询重要。
// 同一事件允许多行（多渠道扇出）：ListEnabledByEventType 按 tenant_id ASC, id ASC
// 排序，路由解析取首条（平台规则 tenant_id=0 靠前）。
type NotificationRuleRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper             *mapper.CopierMapper[notifyV1.NotificationRule, ent.NotificationRule]
	channelConverter   *mapper.EnumTypeConverter[notifyV1.Channel, notificationrule.Channel]
	eventTypeConverter *mapper.EnumTypeConverter[notifyV1.EventType, notificationrule.EventType]

	repository *entCrud.Repository[
		ent.NotificationRuleQuery, ent.NotificationRuleSelect,
		ent.NotificationRuleCreate, ent.NotificationRuleCreateBulk,
		ent.NotificationRuleUpdate, ent.NotificationRuleUpdateOne,
		ent.NotificationRuleDelete,
		predicate.NotificationRule,
		notifyV1.NotificationRule, ent.NotificationRule,
	]
}

func NewNotificationRuleRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *NotificationRuleRepo {
	repo := &NotificationRuleRepo{
		log:       ctx.NewLoggerHelper("notification-rule/repo/core-service"),
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[notifyV1.NotificationRule, ent.NotificationRule](),
		channelConverter: mapper.NewEnumTypeConverter[notifyV1.Channel, notificationrule.Channel](
			notifyV1.Channel_name, notifyV1.Channel_value,
		),
		eventTypeConverter: mapper.NewEnumTypeConverter[notifyV1.EventType, notificationrule.EventType](
			notifyV1.EventType_name, notifyV1.EventType_value,
		),
	}

	repo.repository = entCrud.NewRepository[
		ent.NotificationRuleQuery, ent.NotificationRuleSelect,
		ent.NotificationRuleCreate, ent.NotificationRuleCreateBulk,
		ent.NotificationRuleUpdate, ent.NotificationRuleUpdateOne,
		ent.NotificationRuleDelete,
		predicate.NotificationRule,
		notifyV1.NotificationRule, ent.NotificationRule,
	](repo.mapper)

	repo.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	repo.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())
	repo.mapper.AppendConverters(repo.channelConverter.NewConverterPair())
	repo.mapper.AppendConverters(repo.eventTypeConverter.NewConverterPair())

	return repo
}

// tenantPredicate 租户谓词：tenantID>0 = 租户视角（只看本租户订阅规则）；
// 0 = 平台/系统视角（看全部）。表不挂 TenantID mixin（异步派发 ctx 无 viewer，
// mixin 会 fail-closed 杀掉扇出链），谓词由调用方按操作者身份显式给。
func tenantPredicate(tenantID int64) predicate.NotificationRule {
	return notificationrule.TenantIDEQ(tenantID)
}

// List 分页查询规则。tenantID>0 = 租户管理员（只见本租户订阅规则）；
// 0 = 平台管理员（平台路由规则 + 全部租户规则，不加过滤）。读侧回填 hasWebhookSecret 并脱敏。
func (r *NotificationRuleRepo) List(ctx context.Context, req *paginationV1.PagingRequest, tenantID int64) (*notifyV1.ListNotificationRuleResponse, error) {
	if req == nil {
		return nil, errors.BadRequest("NOTIFICATION_RULE", "invalid parameter")
	}

	builder := r.entClient.Client().NotificationRule.Query()
	if tenantID > 0 {
		builder = builder.Where(tenantPredicate(tenantID))
	}

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		r.log.Errorf("list notification rules failed: %s", err.Error())
		return nil, errors.InternalServer("NOTIFICATION_RULE", "list notification rules failed")
	}
	if ret == nil {
		return &notifyV1.ListNotificationRuleResponse{Total: 0, Items: nil}, nil
	}

	maskRuleSecret(ret.Items...)

	return &notifyV1.ListNotificationRuleResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

// Get 查规则详情。tenantID>0 时查无本租户行与查无行同形返回 NotFound（不泄露存在性）。
func (r *NotificationRuleRepo) Get(ctx context.Context, id int64, tenantID int64) (*notifyV1.NotificationRule, error) {
	if id == 0 {
		return nil, errors.BadRequest("NOTIFICATION_RULE", "id is required")
	}

	query := r.entClient.Client().NotificationRule.Query().Where(notificationrule.IDEQ(id))
	if tenantID > 0 {
		query = query.Where(tenantPredicate(tenantID))
	}
	entity, err := query.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("NOTIFICATION_RULE", "notification rule not found")
		}
		r.log.Errorf("get notification rule [%d] failed: %s", id, err.Error())
		return nil, errors.InternalServer("NOTIFICATION_RULE", "get notification rule failed")
	}

	dto := r.mapper.ToDTO(entity)
	maskRuleSecret(dto)
	return dto, nil
}

// ListEnabledByEventType 取某事件全部启用的规则，按 tenant_id ASC, id ASC 排序
//（平台规则在前，同租户内按创建序）。路由解析取首条；扇出逐条消费。
// 查询失败与"没有规则"严格分开：前者上抛（基础设施故障），后者返回空集（配置事实）。
func (r *NotificationRuleRepo) ListEnabledByEventType(ctx context.Context, eventType notifyV1.EventType) ([]*notifyV1.NotificationRule, error) {
	return r.listEnabledByEventType(ctx, eventType, nil)
}

// ListEnabledByEventTypeForTenant 同上，只取指定租户自己的订阅规则。
func (r *NotificationRuleRepo) ListEnabledByEventTypeForTenant(ctx context.Context, tenantID int64, eventType notifyV1.EventType) ([]*notifyV1.NotificationRule, error) {
	if tenantID <= 0 {
		return nil, nil
	}
	query := r.entClient.Client().NotificationRule.Query().
		Where(
			notificationrule.EventTypeEQ(r.eventTypeString(eventType)),
			notificationrule.IsEnabledEQ(true),
			notificationrule.TenantIDEQ(tenantID),
		)

	entities, err := query.
		Order(ent.Asc(notificationrule.FieldTenantID, notificationrule.FieldID)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query notification rules of tenant [%d] event type [%s] failed: %s", tenantID, eventType.String(), err.Error())
		return nil, errors.InternalServer("NOTIFICATION_RULE", "query notification rules failed")
	}

	dtos := make([]*notifyV1.NotificationRule, 0, len(entities))
	for _, entity := range entities {
		dtos = append(dtos, r.mapper.ToDTO(entity))
	}
	return dtos, nil
}

func (r *NotificationRuleRepo) listEnabledByEventType(ctx context.Context, eventType notifyV1.EventType, tenantID *int64) ([]*notifyV1.NotificationRule, error) {
	query := r.entClient.Client().NotificationRule.Query().
		Where(
			notificationrule.EventTypeEQ(r.eventTypeString(eventType)),
			notificationrule.IsEnabledEQ(true),
		)
	if tenantID != nil {
		query = query.Where(notificationrule.TenantIDEQ(*tenantID))
	}

	entities, err := query.
		Order(ent.Asc(notificationrule.FieldTenantID, notificationrule.FieldID)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query notification rules of event type [%s] failed: %s", eventType.String(), err.Error())
		return nil, errors.InternalServer("NOTIFICATION_RULE", "query notification rules failed")
	}

	dtos := make([]*notifyV1.NotificationRule, 0, len(entities))
	for _, entity := range entities {
		dtos = append(dtos, r.mapper.ToDTO(entity))
	}
	return dtos, nil
}

// GetFirstEnabledWebhookRule 取某事件首条启用的 WEBHOOK 规则（attachWebhookRuleParams 用）：
// 直发请求点了 WEBHOOK 渠道却没带规则参数时，参数跟着规则走——从该事件首条 WEBHOOK 规则回填。
// 找不到返回 (nil, nil)（配置事实：该事件没有 webhook 规则，调用方回落渠道行遗留语义）。
func (r *NotificationRuleRepo) GetFirstEnabledWebhookRule(ctx context.Context, eventType notifyV1.EventType) (*notifyV1.NotificationRule, error) {
	entities, err := r.entClient.Client().NotificationRule.Query().
		Where(
			notificationrule.EventTypeEQ(r.eventTypeString(eventType)),
			notificationrule.IsEnabledEQ(true),
			notificationrule.ChannelEQ(notificationrule.ChannelWebhook),
		).
		Order(ent.Asc(notificationrule.FieldTenantID, notificationrule.FieldID)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query webhook rule of event type [%s] failed: %s", eventType.String(), err.Error())
		return nil, errors.InternalServer("NOTIFICATION_RULE", "query notification rule failed")
	}
	if len(entities) == 0 {
		return nil, nil
	}
	return r.mapper.ToDTO(entities[0]), nil
}

// GetRuleForDispatch 异步重放取规则行：不脱敏（secret 密文原样返回，发送侧解密）。
// 找不到（行被删了）返回 (nil, nil)：重放侧据此放弃规则参数、按遗留渠道行语义兜底。
func (r *NotificationRuleRepo) GetRuleForDispatch(ctx context.Context, ruleID int64) (*notifyV1.NotificationRule, error) {
	if ruleID == 0 {
		return nil, nil
	}
	entity, err := r.entClient.Client().NotificationRule.Get(ctx, ruleID)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		r.log.Errorf("query notification rule [%d] for dispatch failed: %s", ruleID, err.Error())
		return nil, errors.InternalServer("NOTIFICATION_RULE", "query notification rule failed")
	}
	return r.mapper.ToDTO(entity), nil
}

// eventTypeString 把 proto 枚举换成实体枚举字面量（两者同名，见 ent schema 的 NamedValues）。
// 不在受支持取值内（含 UNSPECIFIED）返回空串，让索引那一侧的查询自然落空。
func (r *NotificationRuleRepo) eventTypeString(eventType notifyV1.EventType) notificationrule.EventType {
	if name, ok := notifyV1.EventType_name[int32(eventType)]; ok && eventType != notifyV1.EventType_EVENT_TYPE_UNSPECIFIED {
		return notificationrule.EventType(name)
	}
	return ""
}

// Count 规则总行数：播种守卫用（只在空表播，删行不复活是特性）。
func (r *NotificationRuleRepo) Count(ctx context.Context) (int, error) {
	count, err := r.entClient.Client().NotificationRule.Query().Count(ctx)
	if err != nil {
		r.log.Errorf("count notification rules failed: %s", err.Error())
		return 0, errors.InternalServer("NOTIFICATION_RULE", "count notification rules failed")
	}
	return count, nil
}

// Create 建一条规则；operatorID 为 0 表示系统播种（没有操作人）。
// tenantID 由服务层按操作者身份定好传入（平台=0，租户=本租户），客户端传值不生效。
//
// created_at 显式写入：mixin 的列没有 DB 默认值，留给 NULL 会让
// "按创建时间排序"的列表页出现一排空行。
func (r *NotificationRuleRepo) Create(ctx context.Context, req *notifyV1.NotificationRule, operatorID int64, tenantID int64) (int64, error) {
	if req == nil {
		return 0, errors.BadRequest("NOTIFICATION_RULE", "invalid request")
	}
	if req.GetEventType() == notifyV1.EventType_EVENT_TYPE_UNSPECIFIED {
		return 0, errors.BadRequest("NOTIFICATION_RULE", "event_type is required")
	}
	if req.GetChannel() == notifyV1.Channel_CHANNEL_UNSPECIFIED {
		return 0, errors.BadRequest("NOTIFICATION_RULE", "channel is required")
	}

	builder := r.entClient.Client().NotificationRule.Create().
		SetTenantID(tenantID).
		SetNillableEventType(r.eventTypeConverter.ToEntity(req.EventType)).
		SetNillableChannel(r.channelConverter.ToEntity(req.Channel)).
		SetNillableChannelID(req.ChannelId).
		SetNillableWebhookURL(req.WebhookUrl).
		SetNillableWebhookSignStyle(ruleSignStyleToEntity(req.WebhookSignStyle)).
		SetNillableWebhookPayloadTemplate(req.WebhookPayloadTemplate).
		SetNillableSmsTemplateCode(req.SmsTemplateCode).
		SetUserIds(req.UserIds).
		SetEmails(req.Emails).
		SetPhones(req.Phones).
		SetNillableIsAsync(req.IsAsync).
		SetNillableIsEnabled(req.IsEnabled).
		SetNillableRemark(req.Remark).
		SetCreatedAt(time.Now())

	if operatorID != 0 {
		builder.SetCreatedBy(operatorID)
	}

	// 签名密钥：明文进、密文落（与渠道行 SMTP/webhook 密钥同一条 EncryptIfNeeded 缝）。
	if secret := req.GetWebhookSecret(); secret != "" {
		encrypted, err := pkgcrypto.EncryptIfNeeded(secret)
		if err != nil {
			r.log.Errorf("encrypt webhook secret failed: %s", err.Error())
			return 0, errors.InternalServer("NOTIFICATION_RULE", "encrypt webhook secret failed")
		}
		builder.SetWebhookSecret(encrypted)
	}

	created, err := builder.Save(ctx)
	if err != nil {
		r.log.Errorf("insert notification rule failed: %s", err.Error())
		return 0, errors.InternalServer("NOTIFICATION_RULE", "insert notification rule failed")
	}

	return created.ID, nil
}

func (r *NotificationRuleRepo) Update(ctx context.Context, req *notifyV1.UpdateNotificationRuleRequest, operatorID int64) (*notifyV1.NotificationRule, error) {
	if req == nil || req.Data == nil {
		return nil, errors.BadRequest("NOTIFICATION_RULE", "invalid request")
	}
	if req.GetId() == 0 {
		return nil, errors.BadRequest("NOTIFICATION_RULE", "id is required")
	}

	exist, err := r.entClient.Client().NotificationRule.Query().
		Where(notificationrule.IDEQ(req.GetId())).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("NOTIFICATION_RULE", "notification rule not found")
		}
		r.log.Errorf("get notification rule [%d] failed: %s", req.GetId(), err.Error())
		return nil, errors.InternalServer("NOTIFICATION_RULE", "update notification rule failed")
	}

	// event_type 刻意不在更新面里：路由锚不随编辑漂移（与上游一致）。
	// webhook_secret 只在传了非空明文时覆盖（空串/缺省 = 保留存量密文）。
	builder := r.entClient.Client().NotificationRule.UpdateOneID(exist.ID)
	if req.Data.Channel != nil {
		builder.SetNillableChannel(r.channelConverter.ToEntity(req.Data.Channel))
	}
	if req.Data.ChannelId != nil {
		builder.SetNillableChannelID(req.Data.ChannelId)
	}
	if req.Data.WebhookUrl != nil {
		builder.SetNillableWebhookURL(req.Data.WebhookUrl)
	}
	if req.Data.WebhookSignStyle != nil {
		builder.SetNillableWebhookSignStyle(ruleSignStyleToEntity(req.Data.WebhookSignStyle))
	}
	if req.Data.WebhookPayloadTemplate != nil {
		builder.SetNillableWebhookPayloadTemplate(req.Data.WebhookPayloadTemplate)
	}
	if req.Data.SmsTemplateCode != nil {
		builder.SetNillableSmsTemplateCode(req.Data.SmsTemplateCode)
	}
	if req.Data.UserIds != nil {
		builder.SetUserIds(req.Data.UserIds)
	}
	if req.Data.Emails != nil {
		builder.SetEmails(req.Data.Emails)
	}
	if req.Data.Phones != nil {
		builder.SetPhones(req.Data.Phones)
	}
	if req.Data.IsAsync != nil {
		builder.SetNillableIsAsync(req.Data.IsAsync)
	}
	if req.Data.IsEnabled != nil {
		builder.SetNillableIsEnabled(req.Data.IsEnabled)
	}
	if req.Data.Remark != nil {
		builder.SetNillableRemark(req.Data.Remark)
	}
	if secret := req.Data.GetWebhookSecret(); secret != "" {
		encrypted, encErr := pkgcrypto.EncryptIfNeeded(secret)
		if encErr != nil {
			r.log.Errorf("encrypt webhook secret failed: %s", encErr.Error())
			return nil, errors.InternalServer("NOTIFICATION_RULE", "encrypt webhook secret failed")
		}
		builder.SetWebhookSecret(encrypted)
	}
	if operatorID != 0 {
		builder.SetUpdatedBy(operatorID)
	}
	builder.SetUpdatedAt(time.Now())

	if _, err := builder.Save(ctx); err != nil {
		r.log.Errorf("update notification rule [%d] failed: %s", req.GetId(), err.Error())
		return nil, errors.InternalServer("NOTIFICATION_RULE", "update notification rule failed")
	}

	return r.Get(ctx, req.GetId(), 0)
}

func (r *NotificationRuleRepo) Delete(ctx context.Context, id int64) error {
	if id == 0 {
		return errors.BadRequest("NOTIFICATION_RULE", "id is required")
	}

	if err := r.entClient.Client().NotificationRule.DeleteOneID(id).Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return errors.NotFound("NOTIFICATION_RULE", "notification rule not found")
		}
		r.log.Errorf("delete notification rule [%d] failed: %s", id, err.Error())
		return errors.InternalServer("NOTIFICATION_RULE", "delete notification rule failed")
	}

	return nil
}

// maskRuleSecret 读侧脱敏：密文永不出服务（DTO 的 webhookSecret 置 nil），
// "有没有配过"用 hasWebhookSecret 布尔表达（前端以此显示"留空保留已存密钥"占位）。
func maskRuleSecret(dtos ...*notifyV1.NotificationRule) {
	for _, dto := range dtos {
		if dto == nil {
			continue
		}
		if dto.WebhookSecret != nil {
			dto.HasWebhookSecret = trans.Ptr(true)
			dto.WebhookSecret = nil
		}
	}
}

// ruleSignStyleToEntity 规则上的签名风格是 proto string（自由文本），实体列是白名单枚举：
// 非法值不静默采纳也不 500，落 nil = 库默认 CUSTOM（写路径的宽进窄出，读侧无从区分）。
func ruleSignStyleToEntity(style *string) *notificationrule.WebhookSignStyle {
	if style == nil || *style == "" {
		return nil
	}
	v := notificationrule.WebhookSignStyle(*style)
	switch v {
	case notificationrule.WebhookSignStyleCustom,
		notificationrule.WebhookSignStyleNone,
		notificationrule.WebhookSignStyleDingtalk,
		notificationrule.WebhookSignStyleFeishu,
		notificationrule.WebhookSignStyleWecom:
		return &v
	default:
		return nil
	}
}
