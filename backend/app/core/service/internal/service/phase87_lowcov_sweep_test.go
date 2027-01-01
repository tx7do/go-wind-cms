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
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/aiprovider"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestLowCovSweep_Phase87(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(2, 5, 0, "", 0))

	// 1. authentication_forgot_password.go
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	vcodeCache := data.NewVCodeCache(rdb)
	cfgRepo := data.NewConfigRepoForTest(entClient)
	credRepo := data.NewUserCredentialRepo(bctx, entClient, password.NewBCryptCrypto(), cfgRepo)
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, data.NewUserOrgUnitRepo(bctx, entClient), data.NewUserPositionRepo(bctx, entClient), nil)
	authSvc := NewAuthenticationService(bctx, nil, credRepo, userRepo, nil, nil, nil, rdb, vcodeCache, nil, nil)
	authSvc.RegisterNotifier(&fakeNotifier84{})

	_, err := authSvc.ForgotPassword(ctx, &authenticationV1.ForgotPasswordRequest{Identifier: trans.Ptr("")})
	require.Error(t, err)
	_, err = authSvc.ForgotPassword(ctx, &authenticationV1.ForgotPasswordRequest{Identifier: trans.Ptr("abc-not-phone")})
	require.Error(t, err)
	_, err = authSvc.ForgotPassword(ctx, &authenticationV1.ForgotPasswordRequest{Identifier: trans.Ptr("nobody@example.com")})
	require.NoError(t, err)
	_, err = authSvc.ForgotPassword(ctx, &authenticationV1.ForgotPasswordRequest{Identifier: trans.Ptr("13800138000")})
	require.NoError(t, err)

	// Seed an email credential and test ForgotPassword + ResetPasswordByCode
	uEnt, err := entClient.Client().User.Create().SetUsername("fp87").SetTenantID(0).Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().UserCredential.Create().
		SetUserID(uEnt.ID).
		SetIdentityType("EMAIL").
		SetIdentifier("fp87@example.com").
		SetCredential("OldPass123!").
		SetCredentialType("PASSWORD_HASH").
		SetStatus("ENABLED").
		Save(ctx)
	require.NoError(t, err)
	_, err = authSvc.ForgotPassword(ctx, &authenticationV1.ForgotPasswordRequest{Identifier: trans.Ptr("fp87@example.com")})
	require.NoError(t, err)

	_, err = authSvc.ResetPasswordByCode(ctx, &authenticationV1.ResetPasswordByCodeRequest{})
	require.Error(t, err)
	_, err = authSvc.ResetPasswordByCode(ctx, &authenticationV1.ResetPasswordByCodeRequest{
		Identifier:  trans.Ptr("fp87@example.com"),
		Code:        trans.Ptr("000000"),
		NewPassword: trans.Ptr("NewStr0ng!87"),
	})
	require.Error(t, err)

	// 2. ai_content_insights.go
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":      "ins-87",
			"object":  "chat.completion",
			"choices": []map[string]any{{"index": 0, "message": map[string]string{"role": "assistant", "content": "All good"}, "finish_reason": "stop"}},
			"usage":   map[string]int{"prompt_tokens": 5, "completion_tokens": 3, "total_tokens": 8},
		})
	}))
	defer srv.Close()
	_, err = entClient.Client().AiProvider.Create().
		SetName("ins-prov-87").
		SetBaseURL(srv.URL + "/v1").
		SetAPIKey("sk-ins-87").
		SetModelName("gpt-4o-mini").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetIsDefault(true).
		SetIsEnabled(true).
		Save(ctx)
	require.NoError(t, err)
	acSvc := NewAiContentService(bctx, data.NewAiProviderRepo(bctx, entClient), data.NewAiUsageLogRepo(bctx, entClient), nil, entClient, nil, nil, nil)
	_, err = acSvc.GetSafetyInsights(tCtx, &aiV1.SafetyInsightsRequest{})
	require.Error(t, err)
	_, _ = acSvc.GetSafetyInsights(uCtx, &aiV1.SafetyInsightsRequest{Lang: trans.Ptr("en-US")})

	// 3. quota_plan_service.go (all 5 RPCs!)
	qpRepo := data.NewQuotaPlanRepo(bctx, entClient)
	tqRepo := data.NewTenantQuotaRepo(bctx, entClient)
	tqSvc := NewTenantQuotaService(bctx, tqRepo, qpRepo)
	_, err = tqSvc.ListQuotaPlans(uCtx, &identityV1.ListQuotaPlansRequest{})
	require.NoError(t, err)
	_, err = tqSvc.CreateQuotaPlan(uCtx, &identityV1.CreateQuotaPlanRequest{})
	require.Error(t, err)
	_, err = tqSvc.CreateQuotaPlan(uCtx, &identityV1.CreateQuotaPlanRequest{Data: &identityV1.QuotaPlan{Name: "empty"}})
	require.Error(t, err)
	plan, err := tqSvc.CreateQuotaPlan(uCtx, &identityV1.CreateQuotaPlanRequest{
		Data: &identityV1.QuotaPlan{
			Name: "Starter87",
			Items: []*identityV1.QuotaPlanItem{
				{QuotaType: identityV1.TenantQuota_USER_LIMIT, Limit: 50},
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, plan)
	tenEnt, err := entClient.Client().Tenant.Create().SetName("T87").SetCode("t87").Save(ctx)
	require.NoError(t, err)
	_, err = tqSvc.ApplyQuotaPlan(uCtx, &identityV1.ApplyQuotaPlanRequest{PlanId: plan.GetId(), TenantId: tenEnt.ID})
	require.NoError(t, err)
	_, err = tqSvc.DeleteQuotaPlan(uCtx, &identityV1.DeleteQuotaPlanRequest{Id: plan.GetId()})
	require.NoError(t, err)

	// 4. content_model_service.go GetModelByPost & ResolveContentReferences
	cmRepo := data.NewContentModelRepo(bctx, entClient)
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	cmSvc := NewContentModelService(bctx, cmRepo, postRepo, nil)
	_, _ = cmSvc.GetModelByPost(uCtx, &contentV1.GetModelByPostRequest{PostId: 999999})
	_, _ = cmSvc.ResolveContentReferences(uCtx, &contentV1.ResolveContentReferencesRequest{})
}
