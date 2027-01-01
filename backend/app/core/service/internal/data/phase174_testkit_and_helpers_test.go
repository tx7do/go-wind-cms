package data

import (
	"context"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestRepoTestkitAll_Phase174(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)

	require.NotNil(t, NewAccessKeyRepoForTest(entClient))
	require.NotNil(t, NewAiAgentAppRepoForTest(entClient))
	require.NotNil(t, NewAiAgentRunRepoForTest(entClient))
	require.NotNil(t, NewAiConversationRepoForTest(entClient))
	require.NotNil(t, NewAiMessageRepoForTest(entClient))
	require.NotNil(t, NewAiProviderRepoForTest(entClient))
	require.NotNil(t, NewAiUsageLogRepoForTest(entClient))
	require.NotNil(t, NewApiRepoForTest(entClient))
	require.NotNil(t, NewConfigRepoForTest(entClient))
	require.NotNil(t, NewFileRepoForTest(entClient))
	require.NotNil(t, NewInternalMessageCategoryRepoForTest(entClient))
	require.NotNil(t, NewInternalMessageRecipientRepoForTest(entClient))
	require.NotNil(t, NewLanguageRepoForTest(entClient))
	require.NotNil(t, NewLoginPolicyRepoForTest(entClient))
	require.NotNil(t, NewMenuRepoForTest(entClient))
	require.NotNil(t, NewMonitorAlertRuleRepoForTest(entClient))
	require.NotNil(t, NewNotificationChannelRepoForTest(entClient))
	require.NotNil(t, NewNotificationDeliveryRepoForTest(entClient))
	require.NotNil(t, NewNotificationPreferenceRepoForTest(entClient))
	require.NotNil(t, NewNotificationRuleRepoForTest(entClient))
	require.NotNil(t, NewNotificationTemplateRepoForTest(entClient))
	require.NotNil(t, NewOrgUnitRepoForTest(entClient))
	require.NotNil(t, NewPermissionMenuRepoForTest(entClient))
	require.NotNil(t, NewPositionRepoForTest(entClient))
	require.NotNil(t, NewRoleFieldPermissionRepoForTest(entClient))
	require.NotNil(t, NewTaskRepoForTest(entClient))
	require.NotNil(t, NewTenantRepoForTest(entClient))
	require.NotNil(t, NewDictEntryRepoForTest(entClient))
	require.NotNil(t, NewDictTypeRepoForTest(entClient))
	require.NotNil(t, NewInternalMessageRepoForTest(entClient))
	require.NotNil(t, NewPermissionGroupRepoForTest(entClient))
}

func TestSmallRepoHelpers_Phase174(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	errClient := newErrEntClient152(t, "phase174")
	ctx := enttest.NewSystemContext(context.Background())

	// ruleSignStyleToEntity
	require.Nil(t, ruleSignStyleToEntity(nil))
	require.Nil(t, ruleSignStyleToEntity(trans.Ptr("")))
	require.NotNil(t, ruleSignStyleToEntity(trans.Ptr("CUSTOM")))
	require.NotNil(t, ruleSignStyleToEntity(trans.Ptr("DINGTALK")))
	require.Nil(t, ruleSignStyleToEntity(trans.Ptr("UNKNOWN_STYLE")))

	// quotaTypeProtoToEnt
	_ = quotaTypeProtoToEnt(identityV1.TenantQuota_USER_LIMIT)
	_ = quotaTypeProtoToEnt(identityV1.TenantQuota_QUOTA_TYPE_UNSPECIFIED)
	_ = quotaTypeProtoToEnt(identityV1.TenantQuota_QuotaType(99))

	// TenantQuotaRepo.Delete error
	tqRepo := NewTenantQuotaRepo(bctx, errClient)
	require.Error(t, tqRepo.Delete(ctx, 1))

	// SocialStatsHistoryRepo.PruneOlderThan error
	sshRepo := NewSocialStatsHistoryRepo(bctx, errClient)
	_, err := sshRepo.PruneOlderThan(ctx, time.Now(), 100)
	require.Error(t, err)

	// TenantRepo.FinishTx nil safe
	tr := NewTenantRepo(bctx, errClient)
	tr.FinishTx(nil, nil)
	tr.FinishTx(nil, context.Canceled)
}
