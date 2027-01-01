package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestCmsAuxReposNativeSqlite(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. ContentReferenceRepo
	crRepo := NewContentReferenceRepo(bctx, entClient)
	affected, err := crRepo.ReplaceSourceReferences(ctx, "post", 1, []RefTarget{
		{Field: "cover", TargetType: "media_asset", TargetID: 10},
		{Field: "cover", TargetType: "media_asset", TargetID: 10}, // dedup
		{Field: "related", TargetType: "post", TargetID: 2},
	})
	require.NoError(t, err)
	require.NotEmpty(t, affected)

	byTarget, err := crRepo.ListByTarget(ctx, "media_asset", 10)
	require.NoError(t, err)
	require.Len(t, byTarget, 1)

	counts, err := crRepo.CountByTargetIDs(ctx, "media_asset", []int64{10, 99})
	require.NoError(t, err)
	require.Equal(t, 1, counts[10])
	require.Equal(t, 0, counts[99])

	_, err = crRepo.ReplaceSourceReferences(ctx, "post", 1, nil)
	require.NoError(t, err)
	byTarget, err = crRepo.ListByTarget(ctx, "media_asset", 10)
	require.NoError(t, err)
	require.Empty(t, byTarget)

	// 2. SocialStatsHistoryRepo
	shRepo := NewSocialStatsHistoryRepo(bctx, entClient)
	now := time.Now()
	require.NoError(t, shRepo.Record(ctx, StatsRecord{
		DistributionID: 1,
		Likes:          10,
		Replies:        2,
		Reposts:        3,
		RecordedAt:     now,
	}))
	hist, err := shRepo.ListByDistribution(ctx, 1, 10)
	require.NoError(t, err)
	require.Len(t, hist, 1)

	// 3. SocialInboxRepo
	siRepo := NewSocialInboxRepo(bctx, entClient)
	created, err := siRepo.CreateIfAbsent(ctx, &socialV1.SocialInboxItem{
		AccountId:  trans.Ptr(int64(1)),
		Platform:   socialV1.Platform_PLATFORM_MASTODON.Enum(),
		ExternalId: trans.Ptr("notif-1"),
		Content:    trans.Ptr("Hi!"),
	}, 0)
	require.NoError(t, err)
	require.True(t, created)

	created2, err := siRepo.CreateIfAbsent(ctx, &socialV1.SocialInboxItem{
		AccountId:  trans.Ptr(int64(1)),
		Platform:   socialV1.Platform_PLATFORM_MASTODON.Enum(),
		ExternalId: trans.Ptr("notif-1"),
	}, 0)
	require.NoError(t, err)
	require.False(t, created2)

	inboxItems, total, err := siRepo.List(ctx, 0, 0, false, 10)
	require.NoError(t, err)
	require.Equal(t, int64(1), total)
	require.Len(t, inboxItems, 1)

	require.NoError(t, siRepo.MarkRead(ctx, 0, inboxItems[0].ID, now))
}
