package server

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-cms/app/admin/service/internal/service"
)

func TestMcpServer_Phase86(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)

	// Disabled & missing token guards
	t.Setenv("MCP_ADDR", "off")
	require.Nil(t, NewMcpServer(bctx, nil, nil, nil))
	t.Setenv("MCP_ADDR", ":0")
	t.Setenv("MCP_TOKEN", "")
	require.Nil(t, NewMcpServer(bctx, nil, nil, nil))

	// Auth helpers
	require.Error(t, authorizeMcp(context.Background(), ""))
	require.Error(t, authorizeMcp(context.Background(), "secret"))
	authCtx := context.WithValue(context.Background(), mcpTokenCtxKey{}, "Bearer secret-86")
	require.NoError(t, authorizeMcp(authCtx, "secret-86"))
	opCtx, err := mcpAuthz(authCtx, "secret-86")
	require.NoError(t, err)
	require.NotNil(t, opCtx)

	// Enabled MCP server (registers all 7 tools)
	t.Setenv("MCP_TOKEN", "secret-86")
	postSvc := service.NewPostService(bctx, nil, nil, nil)
	socialSvc := service.NewSocialService(bctx, nil)
	commentSvc := service.NewCommentService(bctx, nil)
	srv := NewMcpServer(bctx, postSvc, socialSvc, commentSvc)
	require.NotNil(t, srv)
}
