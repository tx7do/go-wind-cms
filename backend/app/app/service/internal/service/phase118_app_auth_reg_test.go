package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
)

func TestAppAuthRegisterAndCaptcha_Phase118(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	svc := NewAuthenticationService(bctx, nil, nil, nil, nil, nil)

	// GenerateCaptcha without captchaClient
	_, err := svc.GenerateCaptcha(context.Background(), &emptypb.Empty{})
	require.Error(t, err)

	// captchaSupported without client/header
	require.False(t, svc.captchaSupported(context.Background()))

	// verifyLoginCaptcha without rateLimiter
	require.NoError(t, svc.verifyLoginCaptcha(context.Background(), "1.2.3.4", "u1"))

	// isCredentialFailure
	require.True(t, isCredentialFailure(errors.BadRequest("INVALID_PASSWORD", "bad")))
	require.False(t, isCredentialFailure(errors.BadRequest("CAPTCHA_INVALID", "bad")))
	require.False(t, isCredentialFailure(nil))

	// Register validation guards
	_, err = svc.Register(context.Background(), nil)
	require.Error(t, err)
	_, err = svc.Register(context.Background(), &authenticationV1.RegisterUserRequest{
		Username: "a",
		Password: "secret",
	})
	require.Error(t, err)
	_, err = svc.Register(context.Background(), &authenticationV1.RegisterUserRequest{
		Username: "valid_user",
		Password: "123",
	})
	require.Error(t, err)
	_, err = svc.Register(context.Background(), &authenticationV1.RegisterUserRequest{
		Username: "valid_user",
		Password: "strongpassword",
	})
	require.Error(t, err)

	// RefreshToken nil guard
	_, err = svc.RefreshToken(context.Background(), nil)
	require.Error(t, err)
	_ = trans.Ptr("ok")
}
