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

func TestAppDataFactories_Phase167(t *testing.T) {
	require.Equal(t, authenticationV1.ClientType_app, NewClientType())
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

	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	var disc registry.Discovery = dummyDiscovery167{}

	require.NotNil(t, NewAuthenticationServiceClient(bctx, disc))
	require.NotNil(t, NewUserCredentialServiceClient(bctx, disc))
	require.NotNil(t, NewUserServiceClient(bctx, disc))
	require.NotNil(t, NewTenantServiceClient(bctx, disc))
	require.NotNil(t, NewRoleServiceClient(bctx, disc))
	require.NotNil(t, NewOrgUnitServiceClient(bctx, disc))
	require.NotNil(t, NewPositionServiceClient(bctx, disc))
	require.NotNil(t, NewFileServiceClient(bctx, disc))
	require.NotNil(t, NewCommentServiceClient(bctx, disc))
	require.NotNil(t, NewInteractionServiceClient(bctx, disc))
	require.NotNil(t, NewCategoryServiceClient(bctx, disc))
	require.NotNil(t, NewRedirectServiceClient(bctx, disc))
	require.NotNil(t, NewExperimentServiceClient(bctx, disc))
	require.NotNil(t, NewFormSubmissionServiceClient(bctx, disc))
	require.NotNil(t, NewPageServiceClient(bctx, disc))
	require.NotNil(t, NewContentModelServiceClient(bctx, disc))
	require.NotNil(t, NewPostServiceClient(bctx, disc))
	require.NotNil(t, NewTagServiceClient(bctx, disc))
	require.NotNil(t, NewNavigationServiceClient(bctx, disc))
	require.NotNil(t, NewSiteSettingServiceClient(bctx, disc))
	require.NotNil(t, NewSiteServiceClient(bctx, disc))
	require.NotNil(t, NewMediaAssetServiceClient(bctx, disc))
	require.NotNil(t, NewApiAuditLogServiceClient(bctx, disc))
	require.NotNil(t, NewLoginAuditLogServiceClient(bctx, disc))

	// Error branch on nil discovery
	require.NotNil(t, NewAuthenticationServiceClient(bctx, nil))
}
