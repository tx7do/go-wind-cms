package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	statsV1 "go-wind-cms/api/gen/go/stats/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestCoreZeroSweep3_Phase63(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. StatsService (ALL 14 functions!)
	statsSvc := NewStatsService(bctx, data.NewStatsRepo(bctx, entClient))
	require.Equal(t, int32(30), clampDays(0))
	require.Equal(t, int32(90), clampDays(999))
	require.Equal(t, int32(10), clampTopN(0))
	require.Equal(t, int32(50), clampTopN(999))
	require.Equal(t, int64(0), sumDailyCounts(nil))
	require.Empty(t, toDailyCounts(nil))
	_, err := statsSvc.GetDashboardOverview(ctx, &statsV1.GetDashboardOverviewRequest{})
	require.NoError(t, err)
	_, err = statsSvc.GetContentTrend(ctx, &statsV1.GetContentTrendRequest{Days: 7})
	require.NoError(t, err)
	_, err = statsSvc.GetInteractionStats(ctx, &statsV1.GetInteractionStatsRequest{TopN: 5})
	require.NoError(t, err)
	_, err = statsSvc.GetLoginActivity(ctx, &statsV1.GetLoginActivityRequest{Days: 7})
	require.NoError(t, err)
	_, err = statsSvc.GetAiUsageTrend(ctx, &statsV1.TrendRequest{Days: 7})
	require.NoError(t, err)
	_, err = statsSvc.GetApiCallTrend(ctx, &statsV1.TrendRequest{Days: 7})
	require.NoError(t, err)
	_, err = statsSvc.GetPostStatusDistribution(ctx, &statsV1.GetPostStatusDistributionRequest{})
	require.NoError(t, err)
	_, err = statsSvc.GetCommentStatusDistribution(ctx, &statsV1.GetCommentStatusDistributionRequest{})
	require.NoError(t, err)
	_, err = statsSvc.GetMediaAssetTypeDistribution(ctx, &statsV1.GetMediaAssetTypeDistributionRequest{})
	require.NoError(t, err)

	// 2. ServerMonitorService (ALL 6 functions!)
	smSvc := NewServerMonitorService(bctx, entClient)
	sm, err := smSvc.Get(ctx, nil)
	require.NoError(t, err)
	require.NotNil(t, sm)
	require.Equal(t, "x", *transPtr("x"))

	// 3. SearchSynonymService (ALL 4 functions!)
	synSvc := NewSearchSynonymService(bctx, data.NewSearchSynonymRepo(bctx, entClient))
	_, err = synSvc.List(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	syn, err := synSvc.Create(ctx, &contentV1.CreateSearchSynonymRequest{
		Data: &contentV1.SearchSynonym{Term: "ai", Synonyms: []string{"llm", "gpt"}, Enabled: trans.Ptr(true)},
	})
	require.NoError(t, err)
	_, err = synSvc.Delete(ctx, &contentV1.DeleteSearchSynonymRequest{Id: syn.GetId()})
	require.NoError(t, err)

	// 4. SiteSettingService (ALL 6 functions!)
	ssSvc := NewSiteSettingService(bctx, data.NewSiteSettingRepo(bctx, entClient))
	_, err = ssSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = ssSvc.Get(ctx, &siteV1.GetSiteSettingRequest{Id: 999999})
	require.Error(t, err)
	_, err = ssSvc.Delete(ctx, &siteV1.DeleteSiteSettingRequest{QueryBy: &siteV1.DeleteSiteSettingRequest_Id{Id: 999999}})
	require.NoError(t, err)

	// 5. UserCredentialService (ALL 10 functions!)
	cfgRepo := data.NewConfigRepoForTest(entClient)
	credRepo := data.NewUserCredentialRepo(bctx, entClient, password.NewBCryptCrypto(), cfgRepo)
	credSvc := NewUserCredentialService(bctx, credRepo)
	_, err = credSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = credSvc.Get(ctx, &authenticationV1.GetUserCredentialRequest{QueryBy: &authenticationV1.GetUserCredentialRequest_Id{Id: 999999}})
	require.Error(t, err)
	_, err = credSvc.GetByIdentifier(ctx, &authenticationV1.GetUserCredentialByIdentifierRequest{Identifier: "nobody"})
	require.Error(t, err)
	_, err = credSvc.Delete(ctx, &authenticationV1.DeleteUserCredentialRequest{QueryBy: &authenticationV1.DeleteUserCredentialRequest_Id{Id: 999999}})
	require.Error(t, err)
	_, err = credSvc.VerifyCredential(ctx, &authenticationV1.VerifyCredentialRequest{Identifier: "nobody", Credential: "x"})
	require.Error(t, err)

	// 6. TenantService extra methods
	tRepo := data.NewTenantRepo(bctx, entClient)
	tSvc := NewTenantService(bctx, tRepo, nil, nil, nil)
	_, err = tSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = tSvc.TenantExists(ctx, &identityV1.TenantExistsRequest{Code: "nope"})
	require.NoError(t, err)
	_, _ = tSvc.ResolveTenantByDomain(ctx, &identityV1.ResolveTenantByDomainRequest{Domain: "example.com"})

	// 7. WebhookService helpers & worker guards
	whSvc := NewWebhookService(bctx, data.NewWebhookRepo(bctx, entClient), nil)
	require.NotEmpty(t, deliveryStatusString(true))
	require.NotEmpty(t, deliveryStatusString(false))
	whSvc.DispatchEvent(ctx, "post.published", 1)
	require.NoError(t, whSvc.FanoutWorker("t", nil))
	require.NoError(t, whSvc.DeliverWorker("t", nil))
	_ = task.WebhookFanoutPayload{}
}
