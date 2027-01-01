package server

import (
	"context"
	"net/http"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-cms/app/admin/service/internal/service"
)

func TestAdminServerHelpers_Phase168(t *testing.T) {
	// traceIDFromHeader
	h := make(http.Header)
	require.Equal(t, "", traceIDFromHeader(h))
	h.Set("X-Request-Id", "req-168")
	require.Equal(t, "req-168", traceIDFromHeader(h))
	h.Set("traceparent", "00-0af7651916cd43dd8448eb211c80319c-b7ad6b7169203331-01")
	require.Equal(t, "0af7651916cd43dd8448eb211c80319c", traceIDFromHeader(h))

	// clientIPFromContext & traceIDFromContext
	require.Equal(t, "", clientIPFromContext(context.Background()))
	require.Equal(t, "", traceIDFromContext(context.Background()))

	// NewGrpcMiddleware & NewSseServer nil cfg guard
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ms := NewGrpcMiddleware(bctx)
	require.NotEmpty(t, ms)
	require.Nil(t, NewSseServer(bctx, nil, nil, nil))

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
	require.NotNil(t, NewSseServer(grpcBctx, &service.InternalMessageService{}, &service.AiChatService{}, &service.AiAgentService{}))
}
