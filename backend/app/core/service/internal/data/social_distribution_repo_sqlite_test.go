package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestSocialDistributionRepoSqlite_Lifecycle(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewSocialDistributionRepo(testBootstrapContext(), entClient)
	ctx := enttest.NewSystemContext(context.Background())

	past := time.Now().Add(-time.Minute)
	created, err := repo.Create(ctx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{
			Platform:     socialV1.Platform_PLATFORM_MASTODON.Enum(),
			AccountId:    trans.Ptr(int64(1)),
			PostId:       trans.Ptr(int64(42)),
			OverrideText: trans.Ptr("Check out this post"),
			Status:       socialV1.SocialDistribution_STATUS_SCHEDULED.Enum(),
			PublishTime:  timestamppb.New(past),
		},
	})
	require.NoError(t, err)
	distID := created.GetId()
	require.NotZero(t, distID)

	got, err := repo.Get(ctx, &socialV1.GetSocialDistributionRequest{Id: distID})
	require.NoError(t, err)
	require.Equal(t, int64(42), got.GetPostId())

	byID, err := repo.GetByID(ctx, distID)
	require.NoError(t, err)
	require.Equal(t, distID, byID.GetId())

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	due, err := repo.ListDueScheduledIDs(ctx, time.Now())
	require.NoError(t, err)
	require.Contains(t, due, distID)

	cnt, err := repo.CountUnfinishedByAccount(ctx, 1)
	require.NoError(t, err)
	require.Equal(t, 1, cnt)

	locked, err := repo.TryLockPublishing(ctx, distID)
	require.NoError(t, err)
	require.True(t, locked)

	_, err = repo.MarkFailed(ctx, distID, "timeout")
	require.NoError(t, err)

	repo.MarkPublishing(ctx, distID)
	require.NoError(t, repo.MarkPublished(ctx, distID, "ext-123", "https://mastodon.social/@a/123"))

	now := time.Now()
	require.NoError(t, repo.UpdateStats(ctx, distID, 10, 2, 5, now))
	require.NoError(t, repo.TouchStatsSyncedAt(ctx, distID, now))

	_, err = repo.ListStatsSyncCandidates(ctx, now.Add(-24*time.Hour), now.Add(time.Hour), 10)
	require.NoError(t, err)

	summary, err := repo.Summary(ctx, 0, now.Add(-7*24*time.Hour))
	require.NoError(t, err)
	require.NotNil(t, summary)

	_, err = repo.Update(ctx, &socialV1.UpdateSocialDistributionRequest{
		Id: distID,
		Data: &socialV1.SocialDistribution{
			OverrideText: trans.Ptr("Updated text"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"override_text"}},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Delete(ctx, &socialV1.DeleteSocialDistributionRequest{
		QueryBy: &socialV1.DeleteSocialDistributionRequest_Id{Id: distID},
	}))
}
