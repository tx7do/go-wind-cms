package service

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	"go-wind-cms/app/app/service/internal/data"
	"go-wind-cms/pkg/middleware/auth"
)

type fakeAppAuthCli94 struct {
	authenticationV1.AuthenticationServiceClient
	loginErr error
}

func (f *fakeAppAuthCli94) Login(context.Context, *authenticationV1.LoginRequest, ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	if f.loginErr != nil {
		return nil, f.loginErr
	}
	return &authenticationV1.LoginResponse{AccessToken: "app-acc-94", RefreshToken: trans.Ptr("app-ref-94")}, nil
}
func (f *fakeAppAuthCli94) Logout(context.Context, *authenticationV1.LogoutRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeAppAuthCli94) RefreshToken(context.Context, *authenticationV1.LoginRequest, ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return &authenticationV1.LoginResponse{AccessToken: "app-acc-94-r"}, nil
}
func (f *fakeAppAuthCli94) RegisterUser(context.Context, *authenticationV1.RegisterUserRequest, ...grpc.CallOption) (*authenticationV1.RegisterUserResponse, error) {
	return &authenticationV1.RegisterUserResponse{UserId: 10}, nil
}

func TestAppAuthDeep_Phase94(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	rl := data.NewLoginRateLimiter(bctx, rdb)
	cli := &fakeAppAuthCli94{}
	svc := NewAuthenticationService(bctx, cli, nil, nil, nil, rl)
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, Jti: trans.Ptr("jti-94")})

	// nil guard
	_, err := svc.Login(ctx, nil)
	require.Error(t, err)

	// password happy path
	resp, err := svc.Login(ctx, &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_password,
		ClientIp:  trans.Ptr("1.2.3.4"),
	})
	require.NoError(t, err)
	require.Equal(t, "app-acc-94", resp.GetAccessToken())

	// refresh_token grant
	_, err = svc.Login(ctx, &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_refresh_token,
	})
	require.NoError(t, err)

	// credential failure & rate limiter lock
	cli.loginErr = authenticationV1.ErrorUnauthorized("bad")
	for i := 0; i < 6; i++ {
		_, err = svc.Login(ctx, &authenticationV1.LoginRequest{
			GrantType: authenticationV1.GrantType_password,
			ClientIp:  trans.Ptr("5.6.7.8"),
		})
		require.Error(t, err)
	}
	cli.loginErr = nil

	// RefreshToken & Logout & Register
	_, err = svc.RefreshToken(ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_refresh_token})
	require.NoError(t, err)
	_, err = svc.Logout(ctx, &emptypb.Empty{})
	require.NoError(t, err)
}
