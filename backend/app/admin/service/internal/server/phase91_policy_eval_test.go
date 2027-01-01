package server

import (
	"context"
	"net/http"
	"testing"

	"github.com/go-kratos/kratos/v2/transport"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	authzEngine "github.com/tx7do/kratos-authz/engine"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

type fakeAuthzEngine91 struct {
	authzEngine.Engine
	allowed bool
	err     error
}

func (f *fakeAuthzEngine91) Name() string { return "fake" }
func (f *fakeAuthzEngine91) IsAuthorized(context.Context, authzEngine.Subject, authzEngine.Action, authzEngine.Resource, authzEngine.Project) (bool, error) {
	return f.allowed, f.err
}

type fakePolicyEvalCli91 struct {
	permissionV1.PolicyEvaluationLogServiceClient
	created  int
	resolved int
}

func (f *fakePolicyEvalCli91) Create(context.Context, *permissionV1.CreatePolicyEvaluationLogRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	f.created++
	return &emptypb.Empty{}, nil
}
func (f *fakePolicyEvalCli91) ResolvePermissionPolicyByRoute(context.Context, *permissionV1.ResolvePermissionPolicyByRouteRequest, ...grpc.CallOption) (*permissionV1.ResolvePermissionPolicyByRouteResponse, error) {
	f.resolved++
	return &permissionV1.ResolvePermissionPolicyByRouteResponse{PermissionId: 10, PolicyId: 20}, nil
}

type fakeHdr91 http.Header

func (h fakeHdr91) Get(k string) string      { return http.Header(h).Get(k) }
func (h fakeHdr91) Set(k, v string)          { http.Header(h).Set(k, v) }
func (h fakeHdr91) Add(k, v string)          { http.Header(h).Add(k, v) }
func (h fakeHdr91) Keys() []string           { return nil }
func (h fakeHdr91) Values(k string) []string { return http.Header(h).Values(k) }

type fakeKHTTPTrans91 struct {
	hdr http.Header
}

func (f *fakeKHTTPTrans91) Kind() transport.Kind            { return transport.KindHTTP }
func (f *fakeKHTTPTrans91) Endpoint() string                { return "" }
func (f *fakeKHTTPTrans91) Operation() string               { return "/op" }
func (f *fakeKHTTPTrans91) RequestHeader() transport.Header { return fakeHdr91(f.hdr) }
func (f *fakeKHTTPTrans91) ReplyHeader() transport.Header   { return fakeHdr91(http.Header{}) }

func TestPolicyEvalLoggingEngine_Phase91(t *testing.T) {
	require.Nil(t, newEvalLoggingEngine(nil, nil))
	inner := &fakeAuthzEngine91{allowed: true}
	require.Equal(t, inner, newEvalLoggingEngine(inner, nil))

	cli := &fakePolicyEvalCli91{}
	eng := newEvalLoggingEngine(inner, cli)
	require.NotNil(t, eng)

	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(2))})
	hdr := http.Header{}
	hdr.Set("X-Forwarded-For", "1.2.3.4, 5.6.7.8")
	hdr.Set("X-Trace-Id", "trace-91")
	ctx = transport.NewServerContext(ctx, &fakeKHTTPTrans91{hdr: hdr})

	ok, err := eng.IsAuthorized(ctx, "admin", "GET", "/admin/v1/posts", "0")
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, 1, cli.created)
	require.Equal(t, 1, cli.resolved)

	// Second call hits resolve cache (resolved stays 1)
	ok, err = eng.IsAuthorized(ctx, "admin", "GET", "/admin/v1/posts", "0")
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, 2, cli.created)
	require.Equal(t, 1, cli.resolved)

	// Denied case
	inner.allowed = false
	ok, err = eng.IsAuthorized(ctx, "guest", "DELETE", "/admin/v1/posts", "0")
	require.NoError(t, err)
	require.False(t, ok)
}
