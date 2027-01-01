package service

import (
	"context"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/socialaccount"
	"go-wind-cms/app/core/service/internal/data/ent/socialdistribution"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestSocialStatsSyncAndNotifyMarkResult_Phase186(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	// Social account with malformed credentials + distribution candidate
	acct, err := entClient.Client().SocialAccount.Create().
		SetTenantID(1).
		SetPlatform(socialaccount.Platform("PLATFORM_BLUESKY")).
		SetName("acct186").
		SetHandle("h186").
		SetCredentials("not-json").
		Save(ctx)
	require.NoError(t, err)

	_, err = entClient.Client().SocialDistribution.Create().
		SetTenantID(1).
		SetPostID(1).
		SetAccountID(acct.ID).
		SetPlatform("PLATFORM_BLUESKY").
		SetStatus(socialdistribution.Status("STATUS_PUBLISHED")).
		SetPublishedAt(time.Now().Add(-24 * time.Hour)).
		Save(ctx)
	require.NoError(t, err)

	socSvc := &SocialService{
		log:              bctx.NewLoggerHelper("social/test"),
		accountRepo:      data.NewSocialAccountRepo(bctx, entClient),
		distributionRepo: data.NewSocialDistributionRepo(bctx, entClient),
	}
	require.NoError(t, socSvc.StatsSyncWorker("social.distribution.stats.sync", nil))

	// resolveProvider with valid account & invalid platform
	_, _, err = socSvc.resolveProvider(ctx, &socialV1.SocialDistribution{
		AccountId: trans.Ptr(acct.ID),
		Platform:  socialV1.Platform_PLATFORM_UNSPECIFIED.Enum(),
	})
	require.Error(t, err)

	// NotificationService.markResult with real delivery row
	deliv, err := entClient.Client().NotificationDelivery.Create().
		SetEventType("PASSWORD_RESET_CODE").
		SetChannel("INTERNAL").
		SetTarget("a@example.com").
		SetStatus("SENDING").
		Save(ctx)
	require.NoError(t, err)

	nSvc := &NotificationService{
		log:          bctx.NewLoggerHelper("notify/test"),
		deliveryRepo: data.NewNotificationDeliveryRepo(bctx, entClient),
	}
	require.NoError(t, nSvc.markResult(ctx, deliv.ID, &data.DeliveryOutcome{
		Status:   notifyV1.DeliveryStatus_SENT,
		Attempts: trans.Ptr(uint32(1)),
	}))
}
