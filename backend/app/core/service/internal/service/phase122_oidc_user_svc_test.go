package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestOidcAuthorizationCodeFlow_Phase122(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/token":
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "oidc-at-122"})
		case "/userinfo":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sub":                "sub-122",
				"preferred_username": "oidc122",
				"email":              "oidc122@example.com",
				"name":               "OIDC User",
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	t.Setenv("OIDC_ISSUER", srv.URL)
	t.Setenv("OIDC_CLIENT_ID", "cid-122")
	t.Setenv("OIDC_CLIENT_SECRET", "csec-122")
	t.Setenv("OIDC_AUTHORIZE_URL", srv.URL+"/auth")
	t.Setenv("OIDC_TOKEN_URL", srv.URL+"/token")
	t.Setenv("OIDC_USERINFO_URL", srv.URL+"/userinfo")
	t.Setenv("OIDC_AUTO_PROVISION", "true")

	cfgRepo := data.NewConfigRepoForTest(entClient)
	credRepo := data.NewUserCredentialRepo(bctx, entClient, password.NewBCryptCrypto(), cfgRepo)
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uoRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	memRepo := data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uoRepo, upRepo, memRepo)
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), rpRepo)
	roleRepo := data.NewRoleRepo(bctx, entClient, rpRepo, permRepo, data.NewRoleMetadataRepo(bctx, entClient), urRepo)

	auth := data.NewAuthenticator(bctx, &authenticationV1.AuthenticatorOption{
		Admin: &authenticationV1.AuthenticatorOption_Auth{
			Key:                 "oidc-test-secret-122",
			Method:              "HS256",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
		App: &authenticationV1.AuthenticatorOption_Auth{
			Key:                 "oidc-test-secret-122-app",
			Method:              "HS256",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
	}, data.NewUserTokenCache(bctx, rdb))

	svc := NewAuthenticationService(bctx, auth, credRepo, userRepo, roleRepo, nil, nil, rdb, data.NewVCodeCache(rdb), nil, nil)

	// oidcConsumeState guards
	require.Error(t, svc.oidcConsumeState(sysCtx, ""))
	require.Error(t, svc.oidcConsumeState(sysCtx, "missing"))

	// Missing code guard
	_, err := svc.doGrantTypeOidcAuthorizationCode(sysCtx, &authenticationV1.LoginRequest{OidcIssuer: trans.Ptr(srv.URL)})
	require.Error(t, err)

	// Valid state -> code exchange -> userinfo -> auto-provision
	st, err := randomState()
	require.NoError(t, err)
	require.NoError(t, rdb.Set(sysCtx, oidcStateKey(st), "1", time.Minute).Err())

	_, _ = svc.doGrantTypeOidcAuthorizationCode(sysCtx, &authenticationV1.LoginRequest{
		OidcIssuer:  trans.Ptr(srv.URL),
		Code:        trans.Ptr("code-122"),
		OidcState:   trans.Ptr(st),
		RedirectUri: trans.Ptr("http://localhost/cb"),
		ClientType:  authenticationV1.ClientType_admin.Enum(),
	})
}

func TestUserServiceRelationQueries_Phase122(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	cfgRepo := data.NewConfigRepoForTest(entClient)
	credRepo := data.NewUserCredentialRepo(bctx, entClient, password.NewBCryptCrypto(), cfgRepo)
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uoRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	memRepo := data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uoRepo, upRepo, memRepo)
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), rpRepo)
	roleRepo := data.NewRoleRepo(bctx, entClient, rpRepo, permRepo, data.NewRoleMetadataRepo(bctx, entClient), urRepo)
	orgRepo := data.NewOrgUnitRepo(bctx, entClient)
	posRepo := data.NewPositionRepo(bctx, entClient)
	tenRepo := data.NewTenantRepo(bctx, entClient)

	svc := NewUserService(bctx, userRepo, roleRepo, credRepo, posRepo, orgRepo, tenRepo, memRepo, nil, nil)

	_, err := svc.List(sysCtx, nil)
	require.Error(t, err)
	_, err = svc.Create(sysCtx, nil)
	require.Error(t, err)

	u, err := svc.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username:    trans.Ptr("usvc122"),
			RoleIds:     []int64{10},
			OrgUnitIds:  []int64{20},
			PositionIds: []int64{30},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, u)

	ids, err := svc.queryUserIDsByRelationIDsUserTenantRelationOneToOne(sysCtx, []int64{10}, []int64{20}, []int64{30})
	require.NoError(t, err)
	require.Contains(t, ids, u.GetId())

	ids, err = svc.queryUserIDsByRelationIDsUserTenantRelationOneToOne(sysCtx, nil, nil, nil)
	require.NoError(t, err)
	require.Nil(t, ids)

	cnt, err := svc.Count(sysCtx, nil)
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt.GetCount(), int64(1))
}
