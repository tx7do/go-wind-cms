package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestOidcAuthFlow_WaveI(t *testing.T) {
	// Unconfigured OIDC returns false
	t.Setenv("OIDC_ISSUER", "")
	_, ok := loadOidcConfig("")
	require.False(t, ok)

	// Mock IdP server
	idp := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/token":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "idp-access-tok",
				"id_token":     "idp-id-tok",
				"token_type":   "Bearer",
			})
		case "/userinfo":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sub":                "oidc-sub-42",
				"email":              "oidc@example.com",
				"preferred_username": "oidc_user",
				"name":               "OIDC User",
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(idp.Close)

	t.Setenv("OIDC_ISSUER", idp.URL)
	t.Setenv("OIDC_CLIENT_ID", "cid-1")
	t.Setenv("OIDC_CLIENT_SECRET", "csec-1")
	t.Setenv("OIDC_AUTHORIZE_URL", idp.URL+"/authorize")
	t.Setenv("OIDC_TOKEN_URL", idp.URL+"/token")
	t.Setenv("OIDC_USERINFO_URL", idp.URL+"/userinfo")
	t.Setenv("OIDC_AUTO_PROVISION", "true")

	cfg, ok := loadOidcConfig("")
	require.True(t, ok)
	require.Equal(t, "cid-1", cfg.ClientID)

	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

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

	svc := NewAuthenticationService(bctx, nil, credRepo, userRepo, roleRepo, tenantRepo, permRepo, rdb, vcodeCache, lpRepo, nil)

	// Missing redirect_uri -> error
	_, err := svc.GetOidcAuthorizeUrl(ctx, &authenticationV1.GetOidcAuthorizeUrlRequest{})
	require.Error(t, err)

	// Valid GetOidcAuthorizeUrl
	authURLResp, err := svc.GetOidcAuthorizeUrl(ctx, &authenticationV1.GetOidcAuthorizeUrlRequest{
		RedirectUri: trans.Ptr("https://app.example.com/callback"),
	})
	require.NoError(t, err)
	require.Contains(t, authURLResp.GetAuthorizeUrl(), idp.URL+"/authorize")

	// Missing code / state -> error
	_, err = svc.Login(ctx, &authenticationV1.LoginRequest{
		GrantType: authenticationV1.GrantType_authorization_code,
	})
	require.Error(t, err)

	// Invalid state -> error
	_, err = svc.Login(ctx, &authenticationV1.LoginRequest{
		GrantType:   authenticationV1.GrantType_authorization_code,
		Code:        trans.Ptr("code-123"),
		OidcState:   trans.Ptr("bad-state"),
		RedirectUri: trans.Ptr("https://app.example.com/callback"),
	})
	require.Error(t, err)

	// Direct exchange + userinfo + provision against mock IdP
	accessTok, err := svc.oidcExchangeCode(ctx, cfg, "code-123", "https://app.example.com/callback")
	require.NoError(t, err)
	require.Equal(t, "idp-access-tok", accessTok)

	info, err := svc.oidcFetchUserinfo(ctx, cfg.UserinfoURL, accessTok)
	require.NoError(t, err)
	require.Equal(t, "oidc-sub-42", info.Sub)

	uid, err := svc.oidcProvisionUser(ctx, cfg.Issuer, info)
	require.NoError(t, err)
	require.NotZero(t, uid)

	// State store & consume (single-use)
	st, err := randomState()
	require.NoError(t, err)
	require.NotEmpty(t, st)
	require.Contains(t, oidcStateKey(st), st)
	require.NoError(t, rdb.Set(ctx, oidcStateKey(st), "1", oidcStateTTL).Err())
	require.NoError(t, svc.oidcConsumeState(ctx, st))
	require.Error(t, svc.oidcConsumeState(ctx, st), "state must be single-use")

	// Helpers
	require.Equal(t, "b", firstNonEmptyStr("", "b", "c"))
}

func TestAiContentIndexAndAgentEngine_WaveI(t *testing.T) {
	// AiContentService.IndexPostWorker nil/zero guard
	svc := &AiContentService{}
	require.NoError(t, svc.IndexPostWorker("ai.post.index", nil))
	require.NoError(t, svc.IndexPostWorker("ai.post.index", &task.AiPostIndexPayload{PostID: 0}))

	// agentGraph edge cases
	g, err := parseAgentGraph(`{
		"nodes": [
			{"id":"s","type":"start","data":{"inputs":["x"]}},
			{"id":"c","type":"condition","data":{"expr":"x == \"yes\""}},
			{"id":"e1","type":"end","data":{"output":"YES"}},
			{"id":"e2","type":"end","data":{"output":"NO"}}
		],
		"edges": [
			{"id":"1","source":"s","target":"c"},
			{"id":"2","source":"c","target":"e1","branch":"true"},
			{"id":"3","source":"c","target":"e2","branch":"false"}
		]
	}`)
	require.NoError(t, err)
	require.NoError(t, validateAgentGraph(g))

	// ResumeAgentGraphFrom rejects non-approval node
	_, _, _, err = ResumeAgentGraphFrom(context.Background(), g, map[string]map[string]string{
		"s": {"x": "yes"},
	}, "e1", map[string]string{"x": "yes"}, &agentEngineDeps{})
	require.Error(t, err)

	// Invalid condition expression
	_, err = evalAgentCondition("invalid !!! syntax", map[string]map[string]string{})
	require.Error(t, err)

	// Empty graph invalid
	_, err = parseAgentGraph("{bad")
	require.Error(t, err)
}
