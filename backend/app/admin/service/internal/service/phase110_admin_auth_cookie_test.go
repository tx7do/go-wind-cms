package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	ktransport "github.com/go-kratos/kratos/v2/transport"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
)

type fakeAuthClient110 struct {
	authenticationV1.AuthenticationServiceClient
	loginResp   *authenticationV1.LoginResponse
	loginErr    error
	refreshResp *authenticationV1.LoginResponse
}

func (f *fakeAuthClient110) Login(_ context.Context, _ *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return f.loginResp, f.loginErr
}

func (f *fakeAuthClient110) RefreshToken(_ context.Context, _ *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return f.refreshResp, nil
}

func (f *fakeAuthClient110) Logout(_ context.Context, _ *authenticationV1.LogoutRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestAdminAuthCookiesAndHelpers_Phase110(t *testing.T) {
	require.True(t, resolveCookieSecure(nil))
	require.True(t, isCredentialFailure(errors.BadRequest("INVALID_PASSWORD", "bad")))
	require.True(t, isCredentialFailure(errors.BadRequest("USER_NOT_FOUND", "bad")))
	require.False(t, isCredentialFailure(errors.BadRequest("CAPTCHA_INVALID", "bad")))
	require.False(t, isCredentialFailure(nil))

	// No transport context -> no-op / empty
	setRefreshCookies(context.Background(), "rt-1", 3600)
	clearRefreshCookies(context.Background())
	require.Equal(t, "", refreshCookieFromRequest(context.Background()))

	// Real kratos HTTP server context exercises setRefreshCookies, clearRefreshCookies, refreshCookieFromRequest
	var gotCookie string
	var setCookies []string
	var clearedCookies []string

	srv := khttp.NewServer(khttp.Address("127.0.0.1:0"))
	srv.Route("/").POST("/test-cookies", func(ctx khttp.Context) error {
		c := context.Context(ctx)
		setRefreshCookies(c, "rt-abc", 3600)
		if tr, ok := ktransport.FromServerContext(c); ok {
			setCookies = tr.ReplyHeader().Values("Set-Cookie")
		}
		gotCookie = refreshCookieFromRequest(c)
		clearRefreshCookies(c)
		if tr, ok := ktransport.FromServerContext(c); ok {
			clearedCookies = tr.ReplyHeader().Values("Set-Cookie")
		}
		return ctx.String(http.StatusOK, "ok")
	})

	req := httptest.NewRequest(http.MethodPost, "/test-cookies", nil)
	req.AddCookie(&http.Cookie{Name: refreshTokenCookieName, Value: "incoming-rt"})
	req.Header.Set("X-Forwarded-Proto", "https")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "incoming-rt", gotCookie)
	require.Len(t, setCookies, 2)
	require.GreaterOrEqual(t, len(clearedCookies), 4)

	// Login / RefreshToken via real kratos HTTP transport
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	svc := NewAuthenticationService(bctx, &fakeAuthClient110{
		loginResp: &authenticationV1.LoginResponse{
			AccessToken:  "at-1",
			RefreshToken: trans.Ptr("rt-1"),
		},
		refreshResp: &authenticationV1.LoginResponse{
			AccessToken:  "at-2",
			RefreshToken: trans.Ptr("rt-2"),
		},
	}, nil, nil)

	_, err := svc.Login(context.Background(), nil)
	require.Error(t, err)
	resp, err := svc.Login(context.Background(), &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_password,
	})
	require.NoError(t, err)
	require.Equal(t, "at-1", resp.GetAccessToken())
	require.Empty(t, resp.GetRefreshToken())

	_, err = svc.RefreshToken(context.Background(), nil)
	require.Error(t, err)
	rResp, err := svc.RefreshToken(context.Background(), &authenticationV1.LoginRequest{
		RefreshToken: trans.Ptr("rt-1"),
		UserId:       trans.Ptr(int64(1)),
		Jti:          trans.Ptr("jti-1"),
	})
	require.NoError(t, err)
	require.Equal(t, "at-2", rResp.GetAccessToken())
	require.Empty(t, rResp.GetRefreshToken())
}
