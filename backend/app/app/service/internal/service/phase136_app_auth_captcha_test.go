package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/captcha"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-cms/app/app/service/internal/data"
)

func TestAppAuthCaptcha_Phase136(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer func() { _ = rdb.Close() }()

	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	capCli := captcha.NewCaptcha(rdb,
		captcha.WithDriverType(captcha.DriverString),
		captcha.WithExpire(10*time.Minute),
		captcha.WithKeyPrefix("test:app:captcha"),
	)
	rl := data.NewLoginRateLimiter(bctx, rdb)
	svc := NewAuthenticationService(bctx, nil, nil, nil, capCli, rl)
	ctx := context.Background()

	// GenerateCaptcha happy path
	genResp, err := svc.GenerateCaptcha(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	require.NotEmpty(t, genResp.GetCaptchaId())
	require.NotEmpty(t, genResp.GetImageBase64())

	// captchaSupported: missing header -> false, "1" -> true
	require.False(t, svc.captchaSupported(ctx))

	// verifyLoginCaptcha below threshold -> nil
	require.NoError(t, svc.verifyLoginCaptcha(ctx, "10.0.0.2", "bob"))

	// Trigger failure count >= threshold (1)
	_, _, _, err = rl.CheckAndIncr(ctx, "10.0.0.2", "bob")
	require.NoError(t, err)

	// No header -> ErrorCaptchaRequired
	require.Error(t, svc.verifyLoginCaptcha(ctx, "10.0.0.2", "bob"))

	// Seed known captchas
	require.NoError(t, capCli.Save(ctx, "app-ok", "ABCD"))
	require.NoError(t, capCli.Save(ctx, "app-bad", "WXYZ"))

	runWithHeaders := func(hdrs map[string]string) (bool, error) {
		var supported bool
		var gotErr error
		srv := khttp.NewServer(khttp.Address("127.0.0.1:0"))
		srv.Route("/").POST("/cap", func(c khttp.Context) error {
			supported = svc.captchaSupported(c)
			gotErr = svc.verifyLoginCaptcha(c, "10.0.0.2", "bob")
			return c.String(http.StatusOK, "ok")
		})
		req := httptest.NewRequest(http.MethodPost, "/cap", nil)
		for k, v := range hdrs {
			req.Header.Set(k, v)
		}
		srv.ServeHTTP(httptest.NewRecorder(), req)
		return supported, gotErr
	}

	sup, err := runWithHeaders(map[string]string{headerCaptchaSupported: "1"})
	require.True(t, sup)
	require.Error(t, err)

	sup, err = runWithHeaders(map[string]string{headerCaptchaSupported: "1", headerCaptchaID: "app-bad", headerCaptchaValue: "NOPE"})
	require.True(t, sup)
	require.Error(t, err)

	sup, err = runWithHeaders(map[string]string{headerCaptchaSupported: "1", headerCaptchaID: "app-ok", headerCaptchaValue: "ABCD"})
	require.True(t, sup)
	require.NoError(t, err)

	// Closed redis -> GenerateCaptcha fails; verifyLoginCaptcha fails open (FailureAttempts returns 0)
	mr.Close()
	_, err = svc.GenerateCaptcha(ctx, &emptypb.Empty{})
	require.Error(t, err)
	require.NoError(t, runWithHeadersNoSupport(svc, map[string]string{headerCaptchaID: "x", headerCaptchaValue: "y"}))
}

func runWithHeadersNoSupport(svc *AuthenticationService, hdrs map[string]string) error {
	var gotErr error
	srv := khttp.NewServer(khttp.Address("127.0.0.1:0"))
	srv.Route("/").POST("/cap2", func(c khttp.Context) error {
		gotErr = svc.verifyLoginCaptcha(c, "10.0.0.2", "bob")
		return c.String(http.StatusOK, "ok")
	})
	req := httptest.NewRequest(http.MethodPost, "/cap2", nil)
	for k, v := range hdrs {
		req.Header.Set(k, v)
	}
	srv.ServeHTTP(httptest.NewRecorder(), req)
	return gotErr
}
