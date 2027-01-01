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

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	"go-wind-cms/app/admin/service/internal/data"
)

func TestAdminAuthCaptcha_Phase135(t *testing.T) {
	mr, err := miniredis.Run()
	require.NoError(t, err)
	defer mr.Close()

	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer func() { _ = rdb.Close() }()

	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	capCli := captcha.NewCaptcha(rdb,
		captcha.WithDriverType(captcha.DriverString),
		captcha.WithExpire(10*time.Minute),
		captcha.WithKeyPrefix("test:captcha"),
	)
	rl := data.NewLoginRateLimiter(bctx, rdb)
	svc := NewAuthenticationService(bctx, &fakeAuthClient110{}, capCli, rl)
	ctx := context.Background()

	// GenerateCaptcha + VerifyCaptcha happy path
	genResp, err := svc.GenerateCaptcha(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	require.NotEmpty(t, genResp.GetCaptchaId())
	require.NotEmpty(t, genResp.GetImageBase64())

	vResp, err := svc.VerifyCaptcha(ctx, &authenticationV1.VerifyCaptchaRequest{
		CaptchaId: genResp.GetCaptchaId(),
		UserInput: "WRONG",
	})
	require.NoError(t, err)
	require.False(t, vResp.GetValid())

	// verifyLoginCaptcha: below threshold -> nil
	require.NoError(t, svc.verifyLoginCaptcha(ctx, "10.0.0.1", "alice"))

	// Trigger failure count >= threshold (1)
	_, _, _, err = rl.CheckAndIncr(ctx, "10.0.0.1", "alice")
	require.NoError(t, err)

	// No transport header -> ErrorCaptchaRequired
	require.Error(t, svc.verifyLoginCaptcha(ctx, "10.0.0.1", "alice"))

	// Seed a known captcha directly in Redis so we can test valid & invalid paths
	require.NoError(t, capCli.Save(ctx, "cid-ok", "ABCD"))
	require.NoError(t, capCli.Save(ctx, "cid-bad", "WXYZ"))

	runWithHeaders := func(hdrs map[string]string) error {
		var gotErr error
		srv := khttp.NewServer(khttp.Address("127.0.0.1:0"))
		srv.Route("/").POST("/cap", func(c khttp.Context) error {
			gotErr = svc.verifyLoginCaptcha(c, "10.0.0.1", "alice")
			return c.String(http.StatusOK, "ok")
		})
		req := httptest.NewRequest(http.MethodPost, "/cap", nil)
		for k, v := range hdrs {
			req.Header.Set(k, v)
		}
		srv.ServeHTTP(httptest.NewRecorder(), req)
		return gotErr
	}

	require.Error(t, runWithHeaders(map[string]string{}))
	require.Error(t, runWithHeaders(map[string]string{headerCaptchaID: "cid-bad", headerCaptchaValue: "NOPE"}))
	require.NoError(t, runWithHeaders(map[string]string{headerCaptchaID: "cid-ok", headerCaptchaValue: "ABCD"}))

	// Close redis -> Save/Verify error paths
	mr.Close()
	_, err = svc.GenerateCaptcha(ctx, &emptypb.Empty{})
	require.Error(t, err)
	_, err = svc.VerifyCaptcha(ctx, &authenticationV1.VerifyCaptchaRequest{CaptchaId: "x", UserInput: "y"})
	require.Error(t, err)
}
