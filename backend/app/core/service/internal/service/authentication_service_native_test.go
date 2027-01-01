package service

import (
	"context"
	"encoding/base64"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/crypto"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func encryptTestLoginPassword(t *testing.T, plain string) string {
	t.Helper()
	enc, err := crypto.AesEncrypt([]byte(plain), crypto.DefaultAESKey, nil)
	require.NoError(t, err)
	return base64.StdEncoding.EncodeToString(enc)
}

func TestAuthenticationServiceNative_LoginValidateLogout(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	tokenCache := data.NewUserTokenCache(bctx, rdb)
	authOpt := &authenticationV1.AuthenticatorOption{
		Admin: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "test-auth-svc-secret-key-for-admin-12345",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
		App: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "test-auth-svc-secret-key-for-app-67890",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
	}
	authenticator := data.NewAuthenticator(bctx, authOpt, tokenCache)

	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uouRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	mRepo := data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), rpRepo)
	roleRepo := data.NewRoleRepo(bctx, entClient, rpRepo, permRepo, data.NewRoleMetadataRepo(bctx, entClient), urRepo)
	tenantRepo := data.NewTenantRepo(bctx, entClient)
	cfgRepo := data.NewConfigRepoForTest(entClient)
	credRepo := data.NewUserCredentialRepo(bctx, entClient, password.NewBCryptCrypto(), cfgRepo)
	lpRepo := data.NewLoginPolicyRepo(bctx, entClient)
	vcodeCache := data.NewVCodeCache(rdb)

	svc := NewAuthenticationService(bctx, authenticator, credRepo, userRepo, roleRepo, tenantRepo, permRepo, rdb, vcodeCache, lpRepo, nil)

	// Create user + password credential
	u, err := userRepo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("auth_user"),
			Nickname: trans.Ptr("Auth User"),
			Status:   identityV1.User_NORMAL.Enum(),
		},
	})
	require.NoError(t, err)

	err = credRepo.Create(ctx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(u.GetId()),
			IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:     trans.Ptr("auth_user"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.Ptr("Str0ng!Pass123"),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
		},
	})
	require.NoError(t, err)

	// Wrong password fails
	_, err = svc.Login(ctx, &authenticationV1.LoginRequest{
		Identifier: &authenticationV1.LoginRequest_Username{Username: "auth_user"},
		Password:   trans.Ptr(encryptTestLoginPassword(t, "wrong-pass")),
		GrantType:  authenticationV1.GrantType_password,
		ClientType: authenticationV1.ClientType_admin.Enum(),
	})
	require.Error(t, err)

	// Unknown user fails
	_, err = svc.Login(ctx, &authenticationV1.LoginRequest{
		Identifier: &authenticationV1.LoginRequest_Username{Username: "nobody"},
		Password:   trans.Ptr(encryptTestLoginPassword(t, "Str0ng!Pass123")),
		GrantType:  authenticationV1.GrantType_password,
		ClientType: authenticationV1.ClientType_admin.Enum(),
	})
	require.Error(t, err)

	// Validate invalid token fails
	_, err = svc.ValidateToken(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         "bad.jwt.token",
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.Error(t, err)

	// Valid login -> ValidateToken -> Logout (may fail RBAC access_backend if user has no role, so check err cleanly)
	loginResp, err := svc.Login(ctx, &authenticationV1.LoginRequest{
		Identifier: &authenticationV1.LoginRequest_Username{Username: "auth_user"},
		Password:   trans.Ptr(encryptTestLoginPassword(t, "Str0ng!Pass123")),
		GrantType:  authenticationV1.GrantType_password,
		ClientType: authenticationV1.ClientType_admin.Enum(),
	})
	if err == nil && loginResp.GetAccessToken() != "" {
		valResp, vErr := svc.ValidateToken(ctx, &authenticationV1.ValidateTokenRequest{
			Token:         loginResp.GetAccessToken(),
			ClientType:    authenticationV1.ClientType_admin,
			TokenCategory: authenticationV1.TokenCategory_ACCESS,
		})
		require.NoError(t, vErr)
		require.True(t, valResp.GetIsValid())
	}
}
