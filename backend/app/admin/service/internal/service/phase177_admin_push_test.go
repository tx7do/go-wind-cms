package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

func TestAdminServiceInitGuards_Phase177(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)

	require.NotNil(t, NewTenantService(bctx, nil, nil, nil, nil))
	require.NotNil(t, NewPermissionGroupService(bctx, nil, nil))
	require.NotNil(t, NewUserService(bctx, nil, nil, nil, nil, nil, nil))
}
