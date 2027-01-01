package data

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
)

func TestAuthenticatorLifecycle_Phase120(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	bctx := testBootstrapContext()
	ctx := context.Background()

	require.Nil(t, NewAuthenticator(bctx, nil, nil))

	auth := NewAuthenticator(bctx, &authenticationV1.AuthenticatorOption{
		Admin: &authenticationV1.AuthenticatorOption_Auth{
			Key:                 "secret-key-phase120-admin",
			Method:              "HS256",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
		App: &authenticationV1.AuthenticatorOption_Auth{
			Key:                 "secret-key-phase120-app",
			Method:              "HS256",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
	}, NewUserTokenCache(bctx, rdb))
	require.NotNil(t, auth)

	// Guards
	_, err := auth.Authenticate(ctx, nil)
	require.Error(t, err)
	_, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{})
	require.Error(t, err)
	_, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{Token: "x", ClientType: authenticationV1.ClientType(99)})
	require.Error(t, err)
	_, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{Token: "x", ClientType: authenticationV1.ClientType_admin, TokenCategory: authenticationV1.TokenCategory_TOKEN_CATEGORY_UNSPECIFIED})
	require.Error(t, err)

	// Create token pair
	access, refresh, jti, err := auth.CreateUserToken(ctx, authenticationV1.ClientType_admin, &authenticationV1.UserTokenPayload{
		UserId:   42,
		TenantId: trans.Ptr(int64(1)),
		Username: trans.Ptr("alice"),
	})
	require.NoError(t, err)
	require.NotEmpty(t, access)
	require.NotEmpty(t, refresh)
	require.NotEmpty(t, jti)

	// Authenticate ACCESS valid
	vResp, err := auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         access,
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.NoError(t, err)
	require.True(t, vResp.GetIsValid())
	require.Equal(t, int64(42), vResp.GetPayload().GetUserId())

	// Authenticate REFRESH valid & invalid
	rvResp, err := auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         refresh,
		UserId:        trans.Ptr(int64(42)),
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_REFRESH,
	})
	require.NoError(t, err)
	require.True(t, rvResp.GetIsValid())
	_, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         "wrong-refresh",
		UserId:        trans.Ptr(int64(42)),
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_REFRESH,
	})
	require.Error(t, err)

	// Session meta get & update
	meta, err := auth.GetSessionMeta(ctx, authenticationV1.ClientType_admin, 42, jti)
	require.NoError(t, err)
	require.NotNil(t, meta)
	require.NoError(t, auth.UpdateSessionLoginAt(ctx, authenticationV1.ClientType_admin, 42, jti, 1234567890))
	require.NoError(t, auth.UpdateSessionLoginAt(ctx, authenticationV1.ClientType_admin, 42, "no-such-jti", 1234567890))

	// BlockToken by invalid / missing / jti
	require.Error(t, auth.BlockToken(ctx, &authenticationV1.BlockTokenRequest{UserId: 42, ClientType: authenticationV1.ClientType_admin}))
	require.Error(t, auth.BlockToken(ctx, &authenticationV1.BlockTokenRequest{UserId: 42, ClientType: authenticationV1.ClientType_admin, Target: &authenticationV1.BlockTokenRequest_Jti{Jti: "missing"}}))
	require.NoError(t, auth.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		UserId:     42,
		ClientType: authenticationV1.ClientType_admin,
		Target:     &authenticationV1.BlockTokenRequest_Jti{Jti: jti},
		Reason:     "sec",
		Duration:   durationpb.New(time.Minute),
	}))

	// Now Authenticate returns blocked error
	_, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         access,
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.Error(t, err)

	// UnblockToken by invalid / missing / jti
	require.Error(t, auth.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{UserId: 42, ClientType: authenticationV1.ClientType_admin}))
	require.Error(t, auth.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{UserId: 42, ClientType: authenticationV1.ClientType_admin, Target: &authenticationV1.UnblockTokenRequest_Jti{Jti: "missing"}}))
	require.NoError(t, auth.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		UserId:     42,
		ClientType: authenticationV1.ClientType_admin,
		Target:     &authenticationV1.UnblockTokenRequest_Jti{Jti: jti},
	}))

	// Machine token
	mTok, exp, err := auth.CreateMachineToken(ctx, &authenticationV1.UserTokenPayload{
		UserId:   0,
		TenantId: trans.Ptr(int64(1)),
		Username: trans.Ptr("ak:test"),
		Roles:    []string{"machine"},
	})
	require.NoError(t, err)
	require.NotEmpty(t, mTok)
	require.Greater(t, exp, time.Duration(0))
}
