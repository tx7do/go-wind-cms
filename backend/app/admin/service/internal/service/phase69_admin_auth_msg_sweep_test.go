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
	"go-wind-cms/app/admin/service/internal/data"
	"go-wind-cms/pkg/middleware/auth"
)

type fakeAuthCli69 struct {
	authenticationV1.AuthenticationServiceClient
	loginErr error
}

func (f *fakeAuthCli69) GetOidcAuthorizeUrl(context.Context, *authenticationV1.GetOidcAuthorizeUrlRequest, ...grpc.CallOption) (*authenticationV1.GetOidcAuthorizeUrlResponse, error) {
	return &authenticationV1.GetOidcAuthorizeUrlResponse{AuthorizeUrl: trans.Ptr("https://idp.example.com/auth")}, nil
}
func (f *fakeAuthCli69) GetTenantBranding(context.Context, *authenticationV1.GetTenantBrandingRequest, ...grpc.CallOption) (*authenticationV1.GetTenantBrandingResponse, error) {
	return &authenticationV1.GetTenantBrandingResponse{}, nil
}
func (f *fakeAuthCli69) ForgotPassword(context.Context, *authenticationV1.ForgotPasswordRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeAuthCli69) ResetPasswordByCode(context.Context, *authenticationV1.ResetPasswordByCodeRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeAuthCli69) Login(context.Context, *authenticationV1.LoginRequest, ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	if f.loginErr != nil {
		return nil, f.loginErr
	}
	return &authenticationV1.LoginResponse{
		AccessToken:  "access-69",
		RefreshToken: trans.Ptr("refresh-69"),
		ExpiresIn:    3600,
	}, nil
}
func (f *fakeAuthCli69) Logout(context.Context, *authenticationV1.LogoutRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeAuthCli69) RefreshToken(context.Context, *authenticationV1.LoginRequest, ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return &authenticationV1.LoginResponse{
		AccessToken:  "access-69-refreshed",
		RefreshToken: trans.Ptr("refresh-69-refreshed"),
		ExpiresIn:    3600,
	}, nil
}

func TestAdminAuthSweep_Phase69(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	rl := data.NewLoginRateLimiter(bctx, rdb)
	cli := &fakeAuthCli69{}
	svc := NewAuthenticationService(bctx, cli, nil, rl)
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1})

	urlResp, err := svc.GetOidcAuthorizeUrl(ctx, &authenticationV1.GetOidcAuthorizeUrlRequest{})
	require.NoError(t, err)
	require.Equal(t, "https://idp.example.com/auth", urlResp.GetAuthorizeUrl())

	_, err = svc.GetTenantBranding(ctx, &authenticationV1.GetTenantBrandingRequest{})
	require.NoError(t, err)
	_, err = svc.ForgotPassword(ctx, &authenticationV1.ForgotPasswordRequest{})
	require.NoError(t, err)
	_, err = svc.ResetPasswordByCode(ctx, &authenticationV1.ResetPasswordByCodeRequest{})
	require.NoError(t, err)

	// verifyLoginCaptcha fail-open when captchaClient == nil
	require.NoError(t, svc.verifyLoginCaptcha(ctx, "127.0.0.1", "admin"))

	// Login happy path (password grant)
	loginResp, err := svc.Login(ctx, &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_password,
	})
	require.NoError(t, err)
	require.Equal(t, "access-69", loginResp.GetAccessToken())

	// Login with credential failure increments rate limiter
	cli.loginErr = authenticationV1.ErrorUnauthorized("wrong")
	_, err = svc.Login(ctx, &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_password,
	})
	require.Error(t, err)
	cli.loginErr = nil

	// Login with refresh_token grant delegates to RefreshToken
	_, err = svc.RefreshToken(ctx, &authenticationV1.LoginRequest{
		GrantType:    authenticationV1.GrantType_refresh_token,
		RefreshToken: trans.Ptr("refresh-69"),
	})
	require.NoError(t, err)

	// RefreshToken with empty token forwards to core client
	_, err = svc.RefreshToken(ctx, &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_refresh_token,
	})
	require.NoError(t, err)

	// Logout
	_, err = svc.Logout(ctx, &emptypb.Empty{})
	require.NoError(t, err)
}
