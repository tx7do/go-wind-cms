package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/constants"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestAuthenticationService_Phase41Deep(t *testing.T) {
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
			Key:                 "test-auth-svc-secret-key-for-admin-phase41",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
		App: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "test-auth-svc-secret-key-for-app-phase41",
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
	svc.RegisterNotifier(nil)

	// resolveRegionFromIP
	require.Equal(t, "", svc.resolveRegionFromIP(""))
	require.Equal(t, "", svc.resolveRegionFromIP("127.0.0.1"))

	// doGrantTypeClientCredentials
	_, err := svc.doGrantTypeClientCredentials(ctx, &authenticationV1.LoginRequest{})
	require.Error(t, err)

	// RegisterUser guards
	_, err = svc.RegisterUser(ctx, nil)
	require.Error(t, err)
	_, err = svc.RegisterUser(ctx, &authenticationV1.RegisterUserRequest{Username: "  "})
	require.Error(t, err)

	// Seed tenant + default tenant user role + register user
	tenant, err := tenantRepo.Create(ctx, &identityV1.Tenant{
		Name:   trans.Ptr("T41"),
		Code:   trans.Ptr("t41"),
		Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)

	perm1, err := entClient.Client().Permission.Create().
		SetName("Access Backend").
		SetCode(constants.SystemAccessBackendPermissionCode).
		SetStatus("ON").
		Save(ctx)
	require.NoError(t, err)
	perm2, err := entClient.Client().Permission.Create().
		SetName("Platform Admin").
		SetCode(constants.SystemPlatformAdminPermissionCode).
		SetStatus("ON").
		Save(ctx)
	require.NoError(t, err)

	_, err = roleRepo.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			TenantId:      tenant.Id,
			Name:          trans.Ptr("Tenant User"),
			Code:          trans.Ptr(constants.TenantUserRoleCode),
			Status:        permissionV1.Role_ON.Enum(),
			Permissions:   []int64{perm1.ID, perm2.ID},
		},
	})
	require.NoError(t, err)

	regResp, err := svc.RegisterUser(ctx, &authenticationV1.RegisterUserRequest{
		Username:   "reg41",
		Password:   "Str0ng!Pass41",
		Email:      trans.Ptr("reg41@example.com"),
		TenantCode: "t41",
	})
	require.NoError(t, err)
	uid := regResp.GetUserId()
	require.NotZero(t, uid)

	// WhoAmI without & with viewer
	_, err = svc.WhoAmI(ctx, &emptypb.Empty{})
	require.Error(t, err)
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(uid, 0, 0, "", 0))
	who, err := svc.WhoAmI(uCtx, &emptypb.Empty{})
	require.NoError(t, err)
	require.Equal(t, "reg41", who.GetUsername())

	// RefreshToken wrong grant type
	_, err = svc.RefreshToken(ctx, &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_password,
	})
	require.Error(t, err)

	// Login to get tokens
	loginResp, err := svc.Login(ctx, &authenticationV1.LoginRequest{
		GrantType:  authenticationV1.GrantType_password,
		ClientType: authenticationV1.ClientType_admin.Enum(),
		Identifier: &authenticationV1.LoginRequest_Username{Username: "reg41"},
		Password:   trans.Ptr(encryptTestLoginPassword(t, "Str0ng!Pass41")),
	})
	require.NoError(t, err)
	require.NotEmpty(t, loginResp.GetAccessToken())
	require.NotEmpty(t, loginResp.GetRefreshToken())

	// ValidateToken to extract JTI for RefreshToken
	valResp, err := svc.ValidateToken(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         loginResp.GetAccessToken(),
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.NoError(t, err)
	jti := valResp.GetPayload().GetJti()

	// RefreshToken happy path
	refResp, err := svc.RefreshToken(ctx, &authenticationV1.LoginRequest{
		GrantType:    authenticationV1.GrantType_refresh_token,
		ClientType:   authenticationV1.ClientType_admin.Enum(),
		UserId:       trans.Ptr(uid),
		Jti:          trans.Ptr(jti),
		RefreshToken: trans.Ptr(loginResp.GetRefreshToken()),
	})
	require.NoError(t, err)
	require.NotEmpty(t, refResp.GetAccessToken())

	// GetAccessTokens
	toks, err := svc.GetAccessTokens(ctx, &authenticationV1.GetAccessTokensRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     uid,
	})
	require.NoError(t, err)
	require.NotEmpty(t, toks.GetAccessTokens())

	// BlockToken / UnblockToken
	_, _ = svc.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		Target:   &authenticationV1.BlockTokenRequest_Jti{Jti: jti},
		UserId:   uid,
		Duration: durationpb.New(time.Minute),
	})

	_, _ = svc.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		Target: &authenticationV1.UnblockTokenRequest_Jti{Jti: jti},
	})

	// RevokeTokenById
	_, err = svc.RevokeTokenById(ctx, nil)
	require.Error(t, err)
	_, err = svc.RevokeTokenById(ctx, &authenticationV1.RevokeTokenByIdRequest{
		ClientType: authenticationV1.ClientType_admin.Enum(),
		UserId:     trans.Ptr(uid),
		Jti:        jti,
	})
	require.NoError(t, err)

	// Logout
	_, err = svc.Logout(ctx, &authenticationV1.LogoutRequest{
		ClientType: authenticationV1.ClientType_admin,
		UserId:     uid,
	})
	require.NoError(t, err)
}
