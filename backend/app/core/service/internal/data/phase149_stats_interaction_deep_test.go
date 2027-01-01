package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	interactionV1 "go-wind-cms/api/gen/go/interaction/service/v1"
	"go-wind-cms/app/core/service/internal/data/ent/post"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestStatsAndInteractionDeep_Phase149(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	sysCtx := enttest.NewSystemContext(context.Background())
	tCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(10, 5, 0, "", identityV1.DataScope_ALL))

	// Seed published post + trashed post + translation + view counters in tenant 5
	p1, err := entClient.Client().Post.Create().
		SetTenantID(5).
		SetStatus(post.StatusPostStatusPublished).
		Save(tCtx)
	require.NoError(t, err)
	_, err = entClient.Client().PostTranslation.Create().
		SetTenantID(5).
		SetPostID(p1.ID).
		SetLanguageCode("zh-CN").
		SetTitle("Top Viewed Post 149").
		Save(tCtx)
	require.NoError(t, err)

	pTrash, err := entClient.Client().Post.Create().
		SetTenantID(5).
		SetStatus(post.StatusPostStatusTrashed).
		Save(tCtx)
	require.NoError(t, err)

	_, err = entClient.Client().InteractionCounter.Create().
		SetTenantID(5).
		SetTargetType(uint8(interactionV1.TargetType_TARGET_TYPE_POST)).
		SetTargetID(p1.ID).
		SetMetric(uint8(interactionV1.CounterMetric_COUNTER_METRIC_VIEW)).
		SetCount(42).
		Save(tCtx)
	require.NoError(t, err)
	_, err = entClient.Client().InteractionCounter.Create().
		SetTenantID(5).
		SetTargetType(uint8(interactionV1.TargetType_TARGET_TYPE_POST)).
		SetTargetID(pTrash.ID).
		SetMetric(uint8(interactionV1.CounterMetric_COUNTER_METRIC_VIEW)).
		SetCount(99).
		Save(tCtx)
	require.NoError(t, err)

	sRepo := NewStatsRepo(bctx, entClient)
	top, err := sRepo.GetTopViewedPosts(tCtx, 5)
	require.NoError(t, err)
	require.Len(t, top, 1)
	require.Equal(t, p1.ID, top[0].TargetID)
	require.Equal(t, "Top Viewed Post 149", top[0].Title)
	require.Equal(t, int64(42), top[0].LikeCount)

	// InteractionRepo: Watch, Unwatch (idempotent + real), ResetCounter (all branches)
	iRepo := NewInteractionRepo(bctx, entClient)
	unwatched, cnt, err := iRepo.Unwatch(tCtx, 10, p1.ID)
	require.NoError(t, err)
	require.False(t, unwatched)
	require.Equal(t, int32(0), cnt)

	watched, cnt, err := iRepo.Watch(tCtx, 10, p1.ID)
	require.NoError(t, err)
	require.True(t, watched)
	require.Equal(t, int32(1), cnt)

	unwatched, cnt, err = iRepo.Unwatch(tCtx, 10, p1.ID)
	require.NoError(t, err)
	require.False(t, unwatched)
	require.Equal(t, int32(0), cnt)

	// Re-watch so ResetCounter sets > 0
	_, _, err = iRepo.Watch(tCtx, 10, p1.ID)
	require.NoError(t, err)
	rc, err := iRepo.ResetCounter(tCtx, interactionV1.TargetType_TARGET_TYPE_POST, p1.ID, interactionV1.CounterMetric_COUNTER_METRIC_WATCH)
	require.NoError(t, err)
	require.Equal(t, int64(1), rc)

	rc, err = iRepo.ResetCounter(tCtx, interactionV1.TargetType_TARGET_TYPE_POST, p1.ID, interactionV1.CounterMetric_COUNTER_METRIC_LIKE)
	require.NoError(t, err)
	require.Equal(t, int64(0), rc)

	rc, err = iRepo.ResetCounter(tCtx, interactionV1.TargetType_TARGET_TYPE_COMMENT, 999, interactionV1.CounterMetric_COUNTER_METRIC_LIKE)
	require.NoError(t, err)
	require.Equal(t, int64(0), rc)

	_, err = iRepo.ResetCounter(tCtx, interactionV1.TargetType_TARGET_TYPE_UNSPECIFIED, p1.ID, interactionV1.CounterMetric_COUNTER_METRIC_LIKE)
	require.Error(t, err)

	_, err = iRepo.ResetCounter(sysCtx, interactionV1.TargetType_TARGET_TYPE_POST, p1.ID, interactionV1.CounterMetric_COUNTER_METRIC_LIKE)
	require.Error(t, err)
}
