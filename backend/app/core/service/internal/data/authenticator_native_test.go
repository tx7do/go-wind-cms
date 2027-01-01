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

func newTestAuthenticator(t *testing.T) (*Authenticator, *miniredis.Miniredis) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	bctx := testBootstrapContext()
	cache := NewUserTokenCache(bctx, rdb)
	cfg := &authenticationV1.AuthenticatorOption{
		Admin: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "test-jwt-secret-key-for-unit-tests-12345",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
		App: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "test-jwt-app-secret-key-for-tests-67890",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
	}
	auth := NewAuthenticator(bctx, cfg, cache)
	require.NotNil(t, auth)
	return auth, mr
}

func TestAuthenticatorNative_TokenLifecycle(t *testing.T) {
	auth, _ := newTestAuthenticator(t)
	ctx := context.Background()

	require.Equal(t, time.Hour, auth.GetAccessTokenExpires(authenticationV1.ClientType_admin))
	require.Equal(t, 24*time.Hour, auth.GetRefreshTokenExpires(authenticationV1.ClientType_admin))

	// CreateUserToken
	payload := &authenticationV1.UserTokenPayload{
		UserId:   42,
		TenantId: trans.Ptr(int64(7)),
		Username: trans.Ptr("alice"),
	}
	access, refresh, jti, err := auth.CreateUserToken(ctx, authenticationV1.ClientType_admin, payload)
	require.NoError(t, err)
	require.NotEmpty(t, access)
	require.NotEmpty(t, refresh)
	require.NotEmpty(t, jti)

	// Authenticate valid token
	valResp, err := auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         access,
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.NoError(t, err)
	require.True(t, valResp.GetIsValid())
	require.Equal(t, int64(42), valResp.GetPayload().GetUserId())

	// SessionMeta & UpdateSessionLoginAt & ListSessionEntries
	now := time.Now().Unix()
	require.NoError(t, auth.UpdateSessionLoginAt(ctx, authenticationV1.ClientType_admin, 42, jti, now))

	meta, err := auth.GetSessionMeta(ctx, authenticationV1.ClientType_admin, 42, jti)
	require.NoError(t, err)
	require.NotNil(t, meta)

	entries, err := auth.ListSessionEntries(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, entries)

	// VerifyRefreshToken
	require.NoError(t, auth.VerifyRefreshToken(ctx, authenticationV1.ClientType_admin, 42, jti, refresh))

	// GetAccessTokens
	_ = auth.GetAccessTokens(ctx, authenticationV1.ClientType_admin, 42)

	// Block & Unblock by JTI (untracked token returns expected error or nil)
	_ = auth.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		UserId:     42,
		ClientType: authenticationV1.ClientType_admin,
		Target:     &authenticationV1.BlockTokenRequest_Jti{Jti: jti},
		Reason:     "test",
	})
	_ = auth.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		UserId:     42,
		ClientType: authenticationV1.ClientType_admin,
		Target:     &authenticationV1.UnblockTokenRequest_Jti{Jti: jti},
	})

	// CreateMachineToken
	mTok, mJti, err := auth.CreateMachineToken(ctx, &authenticationV1.UserTokenPayload{
		UserId:   1,
		TenantId: trans.Ptr(int64(7)),
		Username: trans.Ptr("ak_123"),
	})
	require.NoError(t, err)
	require.NotEmpty(t, mTok)
	require.NotEmpty(t, mJti)

	// RevokeTokenByJti & RevokeUserToken
	ct := authenticationV1.ClientType_admin
	require.NoError(t, auth.RevokeTokenByJti(ctx, &ct, 42, jti))
	require.NoError(t, auth.RevokeUserToken(ctx, authenticationV1.ClientType_admin, 42))

	// Nil payload guard
	_, _, _, err = auth.CreateUserToken(ctx, authenticationV1.ClientType_admin, nil)
	require.Error(t, err)

	// Invalid token fails
	_, err = auth.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:      "not-a-jwt",
		ClientType: authenticationV1.ClientType_admin,
	})
	require.Error(t, err)
}
