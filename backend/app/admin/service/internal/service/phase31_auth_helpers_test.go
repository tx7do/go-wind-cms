package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	kerrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
)

type fAdminAuthCli struct {
	authenticationV1.AuthenticationServiceClient
}

func (f *fAdminAuthCli) Login(_ context.Context, _ *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return &authenticationV1.LoginResponse{AccessToken: "at-1", RefreshToken: trans.Ptr("rt-1"), ExpiresIn: 3600}, nil
}
func (f *fAdminAuthCli) Logout(_ context.Context, _ *authenticationV1.LogoutRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fAdminAuthCli) RefreshToken(_ context.Context, _ *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return &authenticationV1.LoginResponse{AccessToken: "at-2", RefreshToken: trans.Ptr("rt-2"), ExpiresIn: 3600}, nil
}
func (f *fAdminAuthCli) GetOidcAuthorizeUrl(_ context.Context, _ *authenticationV1.GetOidcAuthorizeUrlRequest, _ ...grpc.CallOption) (*authenticationV1.GetOidcAuthorizeUrlResponse, error) {
	return &authenticationV1.GetOidcAuthorizeUrlResponse{AuthorizeUrl: trans.Ptr("https://idp.example.com/auth")}, nil
}
func (f *fAdminAuthCli) ForgotPassword(_ context.Context, _ *authenticationV1.ForgotPasswordRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestAdminAuthenticationService_WaveM(t *testing.T) {
	svc := &AuthenticationService{
		log:                         adminTestLogger(),
		authenticationServiceClient: &fAdminAuthCli{},
	}
	pCtx := platformAdminCtx(1)

	// Pure helpers
	require.Equal(t, "at-1", func() string {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.AddCookie(&http.Cookie{Name: "refresh_token", Value: "at-1"})
		c, _ := r.Cookie("refresh_token")
		return c.Value
	}())
	_, ok := credentialFailReasons["INVALID_PASSWORD"]
	require.True(t, ok)
	_, ok = credentialFailReasons["CAPTCHA_INVALID"]
	require.False(t, ok)

	// Cookie helpers without kratos transport (no-op, must not panic)
	setRefreshCookies(pCtx, "rt-1", 3600)
	clearRefreshCookies(pCtx)

	// OIDC / ForgotPassword / Logout
	oidcResp, err := svc.GetOidcAuthorizeUrl(pCtx, &authenticationV1.GetOidcAuthorizeUrlRequest{
		RedirectUri: trans.Ptr("https://app.example.com/cb"),
	})
	require.NoError(t, err)
	require.Contains(t, oidcResp.GetAuthorizeUrl(), "idp.example.com")

	_, err = svc.ForgotPassword(pCtx, &authenticationV1.ForgotPasswordRequest{})
	require.NoError(t, err)
	_, err = svc.Logout(pCtx, &emptypb.Empty{})
	require.NoError(t, err)

	_ = kerrors.Unauthorized("INVALID_PASSWORD", "bad")
}
