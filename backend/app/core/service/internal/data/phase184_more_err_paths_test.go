package data

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/password"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestUserCredAndInteractionErrPaths_Phase184(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	errClient := newErrEntClient152(t, "phase184")
	ctx := enttest.NewSystemContext(context.Background())

	pwCrypto, err := password.CreateCrypto("bcrypt")
	require.NoError(t, err)
	credRepo := NewUserCredentialRepo(bctx, errClient, pwCrypto, nil)

	_, err = credRepo.GetTOTPCredential(ctx, 1)
	require.Error(t, err)
	_, err = credRepo.HasTOTPCredential(ctx, 1)
	require.Error(t, err)
	_, err = credRepo.DeleteTOTPCredentials(ctx, 1)
	require.Error(t, err)
	_, err = credRepo.IsExist(ctx, 1)
	require.Error(t, err)
	require.Error(t, credRepo.DeleteByIdentifier(ctx, authenticationV1.UserCredential_USERNAME, "u1"))
}
