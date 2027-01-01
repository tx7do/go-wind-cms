package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/social"
	"go-wind-cms/pkg/task"
)

type fakeStatsProvider156 struct {
	stats    *social.Stats
	statsErr error
	items    []social.InboxItem
	inboxErr error
}

func (f fakeStatsProvider156) ValidateCredentials(context.Context, social.Credentials) error {
	return nil
}
func (f fakeStatsProvider156) Publish(context.Context, social.Credentials, *social.PublishInput) (*social.PublishResult, error) {
	return &social.PublishResult{ExternalID: "e1", ExternalURI: "https://ex/1"}, nil
}
func (f fakeStatsProvider156) FetchStats(context.Context, social.Credentials, string, string) (*social.Stats, error) {
	return f.stats, f.statsErr
}
func (f fakeStatsProvider156) FetchInbox(context.Context, social.Credentials, time.Time) ([]social.InboxItem, error) {
	return f.items, f.inboxErr
}

func TestSocialWorkersAndMedia_Phase156(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	accRepo := data.NewSocialAccountRepo(bctx, entClient)
	distRepo := data.NewSocialDistributionRepo(bctx, entClient)
	histRepo := data.NewSocialStatsHistoryRepo(bctx, entClient)
	mediaRepo := data.NewMediaAssetRepo(bctx, entClient, data.NewMediaVariantRepo(bctx, entClient))
	inboxRepo := data.NewSocialInboxRepo(bctx, entClient)
	svc := NewSocialService(bctx, accRepo, distRepo, histRepo, mediaRepo, data.NewFileRepo(bctx, entClient), nil, nil, nil, nil, inboxRepo)

	// resolveMedia: empty, missing asset, non-image asset, image with no file ref
	require.Nil(t, svc.resolveMedia(sysCtx, nil))
	require.Empty(t, svc.resolveMedia(sysCtx, []int64{99999}))
	vid, err := mediaRepo.Create(sysCtx, &mediaV1.CreateMediaAssetRequest{
		Data: &mediaV1.MediaAsset{MimeType: trans.Ptr("video/mp4"), StoragePath: trans.Ptr("v.mp4")},
	})
	require.NoError(t, err)
	imgNoRef, err := mediaRepo.Create(sysCtx, &mediaV1.CreateMediaAssetRequest{
		Data: &mediaV1.MediaAsset{MimeType: trans.Ptr("image/png")},
	})
	require.NoError(t, err)
	require.Empty(t, svc.resolveMedia(sysCtx, []int64{vid.GetId(), imgNoRef.GetId()}))

	// PublishSweepWorker with no due items
	require.NoError(t, svc.PublishSweepWorker("social.distribution.sweep", &task.PublishSweepPayload{}))

	// Create enabled account & published distribution for StatsSyncWorker / InboxSyncWorker
	social.Register(socialV1.Platform_PLATFORM_MASTODON.String(), fakeStatsProvider156{
		stats: &social.Stats{Likes: 10, Replies: 2, Reposts: 3},
		items: []social.InboxItem{{ExternalID: "in-1", Type: "REPLY", AuthorHandle: "@u", Content: "hi"}},
	})
	acc, err := accRepo.Create(sysCtx, &socialV1.CreateSocialAccountRequest{
		Data: &socialV1.SocialAccount{
			Name:        trans.Ptr("masto-156"),
			Platform:    socialV1.Platform_PLATFORM_MASTODON.Enum(),
			IsEnabled:   trans.Ptr(true),
			Credentials: trans.Ptr(`{"token":"t"}`),
		},
	})
	require.NoError(t, err)
	dist, err := distRepo.Create(sysCtx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{
			AccountId:   trans.Ptr(acc.GetId()),
			Platform:    socialV1.Platform_PLATFORM_MASTODON.Enum(),
			Status:      socialV1.SocialDistribution_STATUS_PUBLISHED.Enum(),
			ExternalId:  trans.Ptr("ext-156"),
			ExternalUri: trans.Ptr("https://masto/156"),
		},
	})
	require.NoError(t, err)
	// Backdate published_at / clear stats_synced_at so it qualifies as a candidate
	_, err = entClient.Client().SocialDistribution.UpdateOneID(dist.GetId()).
		SetPublishedAt(time.Now().Add(-5 * time.Hour)).
		ClearStatsSyncedAt().
		Save(sysCtx)
	require.NoError(t, err)

	// StatsSyncWorker happy path
	require.NoError(t, svc.StatsSyncWorker("social.distribution.stats.sync", &task.StatsSyncPayload{}))

	// StatsSyncWorker ErrStatsUnsupported path
	social.Register(socialV1.Platform_PLATFORM_MASTODON.String(), fakeStatsProvider156{statsErr: social.ErrStatsUnsupported})
	_, err = entClient.Client().SocialDistribution.UpdateOneID(dist.GetId()).ClearStatsSyncedAt().Save(sysCtx)
	require.NoError(t, err)
	require.NoError(t, svc.StatsSyncWorker("social.distribution.stats.sync", &task.StatsSyncPayload{}))

	// StatsSyncWorker generic error path
	social.Register(socialV1.Platform_PLATFORM_MASTODON.String(), fakeStatsProvider156{statsErr: errors.New("rate limit")})
	_, err = entClient.Client().SocialDistribution.UpdateOneID(dist.GetId()).ClearStatsSyncedAt().Save(sysCtx)
	require.NoError(t, err)
	require.NoError(t, svc.StatsSyncWorker("social.distribution.stats.sync", &task.StatsSyncPayload{}))

	// ListSocialDistributionStatsHistory (happy path + nil guard)
	_, err = svc.ListSocialDistributionStatsHistory(sysCtx, nil)
	require.Error(t, err)
	_, err = svc.ListSocialDistributionStatsHistory(sysCtx, &socialV1.ListSocialDistributionStatsHistoryRequest{Id: dist.GetId()})
	require.NoError(t, err)

	// InboxSyncWorker happy path & error path
	social.Register(socialV1.Platform_PLATFORM_MASTODON.String(), fakeStatsProvider156{
		items: []social.InboxItem{{ExternalID: "in-156", Type: "REPLY", AuthorHandle: "@u", Content: "nice"}},
	})
	require.NoError(t, svc.InboxSyncWorker("social.inbox.sync", &task.PublishSweepPayload{}))
	social.Register(socialV1.Platform_PLATFORM_MASTODON.String(), fakeStatsProvider156{inboxErr: errors.New("boom")})
	require.NoError(t, svc.InboxSyncWorker("social.inbox.sync", &task.PublishSweepPayload{}))

	// firstPostTitle helper
	require.Equal(t, "", firstPostTitle(nil))
}
