package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/socialaccount"
	"go-wind-cms/app/core/service/internal/data/ent/socialdistribution"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestSocialPublishAndRefreshGuards_Phase188(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	svc := &SocialService{
		log:              bctx.NewLoggerHelper("social/test"),
		accountRepo:      data.NewSocialAccountRepo(bctx, entClient),
		distributionRepo: data.NewSocialDistributionRepo(bctx, entClient),
	}

	// nil / zero id guards
	_, err := svc.PublishSocialDistribution(ctx, nil)
	require.Error(t, err)
	_, err = svc.RefreshSocialDistributionStats(ctx, nil)
	require.Error(t, err)

	// Missing distribution
	_, err = svc.PublishSocialDistribution(ctx, &socialV1.PublishSocialDistributionRequest{Id: 999999})
	require.Error(t, err)
	_, err = svc.RefreshSocialDistributionStats(ctx, &socialV1.RefreshSocialDistributionStatsRequest{Id: 999999})
	require.Error(t, err)

	// Published distribution: Publish rejected, Refresh fails at resolveProvider (malformed creds)
	acctDisabled, err := entClient.Client().SocialAccount.Create().
		SetTenantID(1).
		SetPlatform(socialaccount.Platform("PLATFORM_BLUESKY")).
		SetName("acct188_dis").
		SetHandle("h188_dis").
		SetIsEnabled(false).
		SetCredentials("not-json").
		Save(ctx)
	require.NoError(t, err)

	distPub, err := entClient.Client().SocialDistribution.Create().
		SetTenantID(1).
		SetPostID(1).
		SetAccountID(acctDisabled.ID).
		SetPlatform("PLATFORM_BLUESKY").
		SetStatus(socialdistribution.Status("STATUS_PUBLISHED")).
		SetExternalID("ext-188").
		Save(ctx)
	require.NoError(t, err)

	_, err = svc.PublishSocialDistribution(ctx, &socialV1.PublishSocialDistributionRequest{Id: distPub.ID})
	require.Error(t, err)
	_, err = svc.RefreshSocialDistributionStats(ctx, &socialV1.RefreshSocialDistributionStatsRequest{Id: distPub.ID})
	require.Error(t, err)

	// Draft distribution with disabled account -> AccountDisabled
	distDraftDis, err := entClient.Client().SocialDistribution.Create().
		SetTenantID(1).
		SetPostID(1).
		SetAccountID(acctDisabled.ID).
		SetPlatform("PLATFORM_BLUESKY").
		SetStatus(socialdistribution.Status("STATUS_DRAFT")).
		Save(ctx)
	require.NoError(t, err)

	_, err = svc.PublishSocialDistribution(ctx, &socialV1.PublishSocialDistributionRequest{Id: distDraftDis.ID})
	require.Error(t, err)
	_, err = svc.RefreshSocialDistributionStats(ctx, &socialV1.RefreshSocialDistributionStatsRequest{Id: distDraftDis.ID})
	require.Error(t, err)

	// Draft distribution with missing account -> AccountNotFound
	distNoAcct, err := entClient.Client().SocialDistribution.Create().
		SetTenantID(1).
		SetPostID(1).
		SetAccountID(999999).
		SetPlatform("PLATFORM_BLUESKY").
		SetStatus(socialdistribution.Status("STATUS_DRAFT")).
		Save(ctx)
	require.NoError(t, err)

	_, err = svc.PublishSocialDistribution(ctx, &socialV1.PublishSocialDistributionRequest{Id: distNoAcct.ID})
	require.Error(t, err)

	// Draft distribution with enabled account & nil taskService -> enqueuePublish error & MarkFailed
	acctEnabled, err := entClient.Client().SocialAccount.Create().
		SetTenantID(1).
		SetPlatform(socialaccount.Platform("PLATFORM_BLUESKY")).
		SetName("acct188_en").
		SetHandle("h188_en").
		SetIsEnabled(true).
		SetCredentials("{}").
		Save(ctx)
	require.NoError(t, err)

	distDraftEn, err := entClient.Client().SocialDistribution.Create().
		SetTenantID(1).
		SetPostID(1).
		SetAccountID(acctEnabled.ID).
		SetPlatform("PLATFORM_BLUESKY").
		SetStatus(socialdistribution.Status("STATUS_DRAFT")).
		Save(ctx)
	require.NoError(t, err)

	// Draft distribution with enabled account & nil taskService -> enqueuePublish is a no-op, returns locked record
	got, err := svc.PublishSocialDistribution(ctx, &socialV1.PublishSocialDistributionRequest{Id: distDraftEn.ID})
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, socialV1.SocialDistribution_STATUS_PUBLISHING, got.GetStatus())
}
