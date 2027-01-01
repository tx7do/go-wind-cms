package data

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	entCrud "github.com/tx7do/go-crud/entgo"
	crudViewer "github.com/tx7do/go-crud/viewer"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data/ent"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func testBootstrapContext() *bootstrap.Context {
	return bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
}

func newTenantViewerContext(uid, tid int64) context.Context {
	return crudViewer.WithContext(context.Background(), appViewer.NewUserViewer(uid, tid, 0, "", identityV1.DataScope_ALL))
}

func NewAccessKeyRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *AccessKeyRepo {
	return NewAccessKeyRepo(testBootstrapContext(), entClient)
}

func NewAiAgentAppRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *AiAgentAppRepo {
	return NewAiAgentAppRepo(testBootstrapContext(), entClient)
}

func NewAiAgentRunRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *AiAgentRunRepo {
	return NewAiAgentRunRepo(testBootstrapContext(), entClient)
}

func NewAiConversationRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *AiConversationRepo {
	return NewAiConversationRepo(testBootstrapContext(), entClient)
}

func NewAiMessageRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *AiMessageRepo {
	return NewAiMessageRepo(testBootstrapContext(), entClient)
}

func NewAiProviderRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *AiProviderRepo {
	return NewAiProviderRepo(testBootstrapContext(), entClient)
}

func NewAiUsageLogRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *AiUsageLogRepo {
	return NewAiUsageLogRepo(testBootstrapContext(), entClient)
}

func NewApiRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *ApiRepo {
	return NewApiRepo(testBootstrapContext(), entClient)
}

func NewConfigRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *ConfigRepo {
	return NewConfigRepo(testBootstrapContext(), entClient, nil)
}

func NewFileRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *FileRepo {
	return NewFileRepo(testBootstrapContext(), entClient)
}

func NewInternalMessageCategoryRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *InternalMessageCategoryRepo {
	return NewInternalMessageCategoryRepo(testBootstrapContext(), entClient)
}

func NewInternalMessageRecipientRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *InternalMessageRecipientRepo {
	return NewInternalMessageRecipientRepo(testBootstrapContext(), entClient)
}

func NewLanguageRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *LanguageRepo {
	return NewLanguageRepo(testBootstrapContext(), entClient)
}

func NewLoginPolicyRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *LoginPolicyRepo {
	return NewLoginPolicyRepo(testBootstrapContext(), entClient)
}

func NewMenuRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *MenuRepo {
	return NewMenuRepo(testBootstrapContext(), entClient)
}

func NewMonitorAlertRuleRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *MonitorAlertRuleRepo {
	return NewMonitorAlertRuleRepo(testBootstrapContext(), entClient)
}

func NewNotificationChannelRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *NotificationChannelRepo {
	return NewNotificationChannelRepo(testBootstrapContext(), entClient)
}

func NewNotificationDeliveryRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *NotificationDeliveryRepo {
	return NewNotificationDeliveryRepo(testBootstrapContext(), entClient)
}

func NewNotificationPreferenceRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *NotificationPreferenceRepo {
	return NewNotificationPreferenceRepo(testBootstrapContext(), entClient)
}

func NewNotificationRuleRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *NotificationRuleRepo {
	return NewNotificationRuleRepo(testBootstrapContext(), entClient)
}

func NewNotificationTemplateRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *NotificationTemplateRepo {
	return NewNotificationTemplateRepo(testBootstrapContext(), entClient)
}

func NewOrgUnitRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *OrgUnitRepo {
	return NewOrgUnitRepo(testBootstrapContext(), entClient)
}

func NewPermissionMenuRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *PermissionMenuRepo {
	return NewPermissionMenuRepo(testBootstrapContext(), entClient)
}

func NewPositionRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *PositionRepo {
	return NewPositionRepo(testBootstrapContext(), entClient)
}

func NewRoleFieldPermissionRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *RoleFieldPermissionRepo {
	return NewRoleFieldPermissionRepo(testBootstrapContext(), entClient)
}

func NewTaskRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *TaskRepo {
	return NewTaskRepo(testBootstrapContext(), entClient)
}

func NewTenantRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *TenantRepo {
	return NewTenantRepo(testBootstrapContext(), entClient)
}

func NewDictEntryRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *DictEntryRepo {
	bctx := testBootstrapContext()
	return NewDictEntryRepo(bctx, entClient, NewDictEntryI18nRepo(bctx, entClient))
}

func NewDictTypeRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *DictTypeRepo {
	bctx := testBootstrapContext()
	return NewDictTypeRepo(bctx, entClient, NewDictEntryRepoForTest(entClient))
}

func NewInternalMessageRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *InternalMessageRepo {
	bctx := testBootstrapContext()
	return NewInternalMessageRepo(bctx, entClient, NewInternalMessageRecipientRepo(bctx, entClient))
}

func NewPermissionGroupRepoForTest(entClient *entCrud.EntClient[*ent.Client]) *PermissionGroupRepo {
	return NewPermissionGroupRepo(testBootstrapContext(), entClient)
}
