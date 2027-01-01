package server

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

func TestAppServerHelpers_Phase168(t *testing.T) {
	require.Len(t, hashToken("secret-token-168"), 16)
	require.Equal(t, hashToken("abc"), hashToken("abc"))
	require.NotEqual(t, hashToken("abc"), hashToken("xyz"))

	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ms := NewGrpcMiddleware(bctx)
	require.NotEmpty(t, ms)
	require.Nil(t, NewSseServer(bctx, nil))

	srv, err := NewGrpcServer(bctx, ms)
	require.NoError(t, err)
	require.Nil(t, srv)

	grpcBctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{
		Server: &conf.Server{
			Grpc: &conf.Server_GRPC{Addr: "127.0.0.1:0"},
			Sse:  &conf.Server_SSE{Addr: "127.0.0.1:0"},
		},
	}, log.DefaultLogger)
	srv, err = NewGrpcServer(grpcBctx, ms)
	require.NoError(t, err)
	require.NotNil(t, srv)
	require.NotNil(t, NewSseServer(grpcBctx, nil))
	require.NotNil(t, NewGraphqlServer(bctx, nil, nil, nil, nil))
	t.Setenv("GRAPHQL_ADDR", "off")
	require.Nil(t, NewGraphqlServer(bctx, nil, nil, nil, nil))
}
