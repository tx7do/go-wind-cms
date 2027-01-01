package data

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/registry"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
)

type dummyWatcher167 struct{ ch chan struct{} }

func (w dummyWatcher167) Next() ([]*registry.ServiceInstance, error) {
	<-w.ch
	return nil, context.Canceled
}
func (w dummyWatcher167) Stop() error {
	select {
	case <-w.ch:
	default:
		close(w.ch)
	}
	return nil
}

type dummyDiscovery167 struct{}

func (dummyDiscovery167) GetService(context.Context, string) ([]*registry.ServiceInstance, error) {
	return nil, nil
}
func (dummyDiscovery167) Watch(context.Context, string) (registry.Watcher, error) {
	return dummyWatcher167{ch: make(chan struct{})}, nil
}

func TestAdminDataFactories_Phase167(t *testing.T) {
	require.Equal(t, authenticationV1.ClientType_admin, NewClientType())
	require.NotNil(t, NewAuthorizer())
	require.NotNil(t, NewCaptcha(nil))

	// nil config guards
	nilBctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, nil, log.DefaultLogger)
	cli, cleanup, err := NewRedisClient(nilBctx)
	require.NoError(t, err)
	require.Nil(t, cli)
	cleanup()
	require.Nil(t, NewDiscovery(nilBctx))
	require.Nil(t, NewMinIoClient(nilBctx))
	_ = NewTranslator(nilBctx)

	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	var disc registry.Discovery = dummyDiscovery167{}

	require.NotNil(t, NewAuthenticationServiceClient(bctx, disc))
	require.NotNil(t, NewReviewLogServiceClient(bctx, disc))
	require.NotNil(t, NewSearchSynonymServiceClient(bctx, disc))
	require.NotNil(t, NewBackupArchiveServiceClient(bctx, disc))
	require.NotNil(t, NewMFAServiceClient(bctx, disc))
	require.NotNil(t, NewUserCredentialServiceClient(bctx, disc))
	require.NotNil(t, NewLoginPolicyServiceClient(bctx, disc))
	require.NotNil(t, NewUserServiceClient(bctx, disc))
	require.NotNil(t, NewTenantServiceClient(bctx, disc))
	require.NotNil(t, NewRoleServiceClient(bctx, disc))
	require.NotNil(t, NewOrgUnitServiceClient(bctx, disc))
	require.NotNil(t, NewPositionServiceClient(bctx, disc))
	require.NotNil(t, NewInternalMessageCategoryServiceClient(bctx, disc))
	require.NotNil(t, NewInternalMessageServiceClient(bctx, disc))
	require.NotNil(t, NewInternalMessageRecipientServiceClient(bctx, disc))
	require.NotNil(t, NewFileServiceClient(bctx, disc))
	require.NotNil(t, NewPermissionGroupServiceClient(bctx, disc))
	require.NotNil(t, NewPermissionServiceClient(bctx, disc))
	require.NotNil(t, NewApiServiceClient(bctx, disc))
	require.NotNil(t, NewMenuServiceClient(bctx, disc))
	require.NotNil(t, NewPermissionAuditLogServiceClient(bctx, disc))
	require.NotNil(t, NewPolicyEvaluationLogServiceClient(bctx, disc))
	require.NotNil(t, NewApiAuditLogServiceClient(bctx, disc))
	require.NotNil(t, NewDataAccessAuditLogServiceClient(bctx, disc))
	require.NotNil(t, NewLoginAuditLogServiceClient(bctx, disc))
	require.NotNil(t, NewOperationAuditLogServiceClient(bctx, disc))
	require.NotNil(t, NewDictEntryServiceClient(bctx, disc))
	require.NotNil(t, NewDictTypeServiceClient(bctx, disc))
	require.NotNil(t, NewLanguageServiceClient(bctx, disc))
	require.NotNil(t, NewTaskServiceClient(bctx, disc))
	require.NotNil(t, NewMonitorAlertServiceClient(bctx, disc))
	require.NotNil(t, NewOnlineSessionServiceClient(bctx, disc))
	require.NotNil(t, NewAccessKeyServiceClient(bctx, disc))
	require.NotNil(t, NewTenantQuotaServiceClient(bctx, disc))
	require.NotNil(t, NewConfigServiceClient(bctx, disc))
	require.NotNil(t, NewAiAgentServiceClient(bctx, disc))
	require.NotNil(t, NewServerMonitorServiceClient(bctx, disc))
	require.NotNil(t, NewRedisCacheMonitorServiceClient(bctx, disc))
	require.NotNil(t, NewCommentServiceClient(bctx, disc))
	require.NotNil(t, NewInteractionAdminServiceClient(bctx, disc))
	require.NotNil(t, NewStatsServiceClient(bctx, disc))
	require.NotNil(t, NewAiChatServiceClient(bctx, disc))
	require.NotNil(t, NewAiConversationServiceClient(bctx, disc))
	require.NotNil(t, NewAiQueryServiceClient(bctx, disc))
	require.NotNil(t, NewAiUsageLogServiceClient(bctx, disc))
	require.NotNil(t, NewAiKnowledgeBaseServiceClient(bctx, disc))
	require.NotNil(t, NewAiMessageServiceClient(bctx, disc))
	require.NotNil(t, NewAiProviderServiceClient(bctx, disc))
	require.NotNil(t, NewAiContentServiceClient(bctx, disc))
	require.NotNil(t, NewCategoryServiceClient(bctx, disc))
	require.NotNil(t, NewPageServiceClient(bctx, disc))
	require.NotNil(t, NewPostServiceClient(bctx, disc))
	require.NotNil(t, NewContentModelServiceClient(bctx, disc))
	require.NotNil(t, NewTagServiceClient(bctx, disc))
	require.NotNil(t, NewNavigationServiceClient(bctx, disc))
	require.NotNil(t, NewNavigationItemServiceClient(bctx, disc))
	require.NotNil(t, NewSiteSettingServiceClient(bctx, disc))
	require.NotNil(t, NewSiteServiceClient(bctx, disc))
	require.NotNil(t, NewMediaAssetServiceClient(bctx, disc))
	require.NotNil(t, NewFormSubmissionServiceClient(bctx, disc))
	require.NotNil(t, NewNotificationServiceClient(bctx, disc))
	require.NotNil(t, NewNotificationChannelServiceClient(bctx, disc))
	require.NotNil(t, NewNotificationRuleServiceClient(bctx, disc))
	require.NotNil(t, NewNotificationTemplateServiceClient(bctx, disc))
	require.NotNil(t, NewNotificationPreferenceServiceClient(bctx, disc))
	require.NotNil(t, NewRedirectServiceClient(bctx, disc))
	require.NotNil(t, NewExperimentServiceClient(bctx, disc))
	require.NotNil(t, NewEditLockServiceClient(bctx, disc))
	require.NotNil(t, NewCollabDocStateServiceClient(bctx, disc))
	require.NotNil(t, NewFlowRuleServiceClient(bctx, disc))
	require.NotNil(t, NewWebhookServiceClient(bctx, disc))
	require.NotNil(t, NewSocialServiceClient(bctx, disc))

	// Error branch on nil discovery
	require.NotNil(t, NewAuthenticationServiceClient(bctx, nil))
}
