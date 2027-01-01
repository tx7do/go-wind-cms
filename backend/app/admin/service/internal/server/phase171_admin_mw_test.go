package server

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/kratos-authz/engine/noop"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

func TestAdminNewRestMiddleware_Phase171(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ms := NewRestMiddleware(bctx, nil, &noop.State{}, nil, nil, nil, nil, nil, nil)
	require.NotEmpty(t, ms)
}
