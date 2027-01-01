package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/social"
	"go-wind-cms/pkg/task"
)

type fakeSocialProvider struct {
	pubRes   *social.PublishResult
	pubErr   error
	statsRes *social.Stats
	statsErr error
}

func (f *fakeSocialProvider) ValidateCredentials(_ context.Context, _ social.Credentials) error {
	return nil
}
func (f *fakeSocialProvider) Publish(_ context.Context, _ social.Credentials, _ *social.PublishInput) (*social.PublishResult, error) {
	return f.pubRes, f.pubErr
}
func (f *fakeSocialProvider) FetchStats(_ context.Context, _ social.Credentials, _, _ string) (*social.Stats, error) {
	return f.statsRes, f.statsErr
}

func TestSocialService_Phase39Deep(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	acctRepo := data.NewSocialAccountRepo(bctx, entClient)
	distRepo := data.NewSocialDistributionRepo(bctx, entClient)
	inboxRepo := data.NewSocialInboxRepo(bctx, entClient)
	histRepo := data.NewSocialStatsHistoryRepo(bctx, entClient)

	svc := NewSocialService(bctx, acctRepo, distRepo, histRepo, nil, nil, nil, nil, nil, nil, inboxRepo)

	// Register a fake provider for PLATFORM_DEVTO
	fp := &fakeSocialProvider{
		pubRes:   &social.PublishResult{ExternalID: "ext-39", ExternalURI: "https://example.com/39"},
		statsRes: &social.Stats{Likes: 5, Replies: 2, Reposts: 1},
	}
	social.Register(socialV1.Platform_PLATFORM_DEVTO.String(), fp)

	// Seed account (DecryptIfNeeded accepts raw JSON when not encrypted)
	acct, err := entClient.Client().SocialAccount.Create().
		SetTenantID(1).
		SetPlatform("PLATFORM_DEVTO").
		SetName("TestAcct").
		SetIsEnabled(true).
		SetCredentials(`{"api_key":"k123"}`).
		Save(ctx)
	require.NoError(t, err)

	// notifyPublishResult nil/0 guard
	svc.notifyPublishResult(&socialV1.SocialDistribution{}, "acct", true, "url")
	svc.recordStatsHistory(ctx, 1, nil, time.Now())

	// PublishDistributionWorker nil/0 & missing
	require.NoError(t, svc.PublishDistributionWorker("t", nil))
	require.NoError(t, svc.PublishDistributionWorker("t", &task.SocialDistributionPublishPayload{DistributionID: 0}))
	require.NoError(t, svc.PublishDistributionWorker("t", &task.SocialDistributionPublishPayload{DistributionID: 999999}))

	// Already published
	pubDist, err := entClient.Client().SocialDistribution.Create().
		SetTenantID(1).
		SetAccountID(acct.ID).
		SetPlatform("PLATFORM_DEVTO").
		SetStatus("STATUS_PUBLISHED").
		SetOverrideText("hi").
		SetExternalID("ext-1").
		SetExternalURI("https://example.com/1").
		Save(ctx)
	require.NoError(t, err)
	require.NoError(t, svc.PublishDistributionWorker("t", &task.SocialDistributionPublishPayload{DistributionID: pubDist.ID}))

	// RefreshSocialDistributionStats guards + happy path
	_, err = svc.RefreshSocialDistributionStats(ctx, nil)
	require.Error(t, err)
	refreshed, err := svc.RefreshSocialDistributionStats(ctx, &socialV1.RefreshSocialDistributionStatsRequest{Id: pubDist.ID})
	require.NoError(t, err)
	require.Equal(t, uint32(5), refreshed.GetLikes())

	// Rescheduled future task skipped
	schedDist, err := entClient.Client().SocialDistribution.Create().
		SetTenantID(1).
		SetAccountID(acct.ID).
		SetPlatform("PLATFORM_DEVTO").
		SetStatus("STATUS_SCHEDULED").
		SetOverrideText("later").
		SetPublishTime(time.Now().Add(time.Hour)).
		Save(ctx)
	require.NoError(t, err)
	require.NoError(t, svc.PublishDistributionWorker("t", &task.SocialDistributionPublishPayload{DistributionID: schedDist.ID}))

	// Happy path publish
	draftDist, err := entClient.Client().SocialDistribution.Create().
		SetTenantID(1).
		SetAccountID(acct.ID).
		SetPlatform("PLATFORM_DEVTO").
		SetStatus("STATUS_DRAFT").
		SetOverrideText("hello world").
		SetTitle("Hello Title").
		Save(ctx)
	require.NoError(t, err)
	require.NoError(t, svc.PublishDistributionWorker("t", &task.SocialDistributionPublishPayload{DistributionID: draftDist.ID}))
	gotDist, err := distRepo.GetByID(ctx, draftDist.ID)
	require.NoError(t, err)
	require.Equal(t, socialV1.SocialDistribution_STATUS_PUBLISHED, gotDist.GetStatus())
	require.Equal(t, "ext-39", gotDist.GetExternalId())

	// Permanent failure (ErrInvalidCredentials) returns nil
	fp.pubErr = social.ErrInvalidCredentials
	failDist, err := entClient.Client().SocialDistribution.Create().
		SetTenantID(1).
		SetAccountID(acct.ID).
		SetPlatform("PLATFORM_DEVTO").
		SetStatus("STATUS_DRAFT").
		SetOverrideText("fail").
		Save(ctx)
	require.NoError(t, err)
	require.NoError(t, svc.PublishDistributionWorker("t", &task.SocialDistributionPublishPayload{DistributionID: failDist.ID}))

	// Transient failure returns error
	fp.pubErr = errors.New("network blip")
	require.Error(t, svc.PublishDistributionWorker("t", &task.SocialDistributionPublishPayload{DistributionID: failDist.ID}))
	fp.pubErr = nil

	// Disabled account marks failed and returns nil
	disAcct, err := entClient.Client().SocialAccount.Create().
		SetTenantID(1).
		SetPlatform("PLATFORM_DEVTO").
		SetName("Disabled").
		SetIsEnabled(false).
		Save(ctx)
	require.NoError(t, err)
	disDist, err := entClient.Client().SocialDistribution.Create().
		SetTenantID(1).
		SetAccountID(disAcct.ID).
		SetPlatform("PLATFORM_DEVTO").
		SetStatus("STATUS_DRAFT").
		SetOverrideText("x").
		Save(ctx)
	require.NoError(t, err)
	require.NoError(t, svc.PublishDistributionWorker("t", &task.SocialDistributionPublishPayload{DistributionID: disDist.ID}))

	// Platform mismatch marks failed and returns nil
	misDist, err := entClient.Client().SocialDistribution.Create().
		SetTenantID(1).
		SetAccountID(acct.ID).
		SetPlatform("PLATFORM_BLUESKY").
		SetStatus("STATUS_DRAFT").
		SetOverrideText("x").
		Save(ctx)
	require.NoError(t, err)
	require.NoError(t, svc.PublishDistributionWorker("t", &task.SocialDistributionPublishPayload{DistributionID: misDist.ID}))

	// Inbox list & mark read
	inRow, err := entClient.Client().SocialInboxItem.Create().
		SetTenantID(1).
		SetAccountID(acct.ID).
		SetPlatform("PLATFORM_DEVTO").
		SetType("reply").
		SetExternalID("in-1").
		SetAuthorName("Alice").
		SetAuthorHandle("@alice").
		SetContent("Nice!").
		SetURL("https://example.com/in/1").
		SetOccurredAt(time.Now()).
		Save(ctx)
	require.NoError(t, err)

	inboxList, err := svc.ListSocialInbox(ctx, &socialV1.ListSocialInboxRequest{Limit: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(inboxList.GetItems()), 1)

	_, err = svc.MarkSocialInboxRead(ctx, nil)
	require.Error(t, err)
	_, err = svc.MarkSocialInboxRead(ctx, &socialV1.MarkSocialInboxReadRequest{Id: inRow.ID})
	require.NoError(t, err)

	// Refresh stats error on draft
	_, err = svc.RefreshSocialDistributionStats(ctx, &socialV1.RefreshSocialDistributionStatsRequest{Id: failDist.ID})
	require.Error(t, err)

	// StatsSyncWorker
	require.NoError(t, svc.StatsSyncWorker("t", &task.StatsSyncPayload{}))

	// MoveSocialDistribution guards
	_, err = svc.MoveSocialDistribution(ctx, nil)
	require.Error(t, err)
	_, err = svc.MoveSocialDistribution(ctx, &socialV1.MoveSocialDistributionRequest{
		Id:           draftDist.ID,
		TargetStatus: socialV1.SocialDistribution_STATUS_PUBLISHED,
	})
	require.Error(t, err)
	_ = timestamppb.Now()
}
