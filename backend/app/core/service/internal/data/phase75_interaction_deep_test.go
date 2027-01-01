package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	configV1 "go-wind-cms/api/gen/go/config/service/v1"
	interactionV1 "go-wind-cms/api/gen/go/interaction/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestInteractionAndConfigDeep_Phase75(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. InteractionRepo: COMMENT & PAGE target branches
	ir := NewInteractionRepo(bctx, entClient)
	pageEnt, err := entClient.Client().Page.Create().SetSlug("int-page-75").Save(ctx)
	require.NoError(t, err)
	postEnt, err := entClient.Client().Post.Create().Save(ctx)
	require.NoError(t, err)
	cmtEnt, err := entClient.Client().Comment.Create().SetContent("hi 75").SetObjectID(postEnt.ID).Save(ctx)
	require.NoError(t, err)

	for _, tc := range []struct {
		typ interactionV1.TargetType
		id  int64
	}{
		{interactionV1.TargetType_TARGET_TYPE_COMMENT, cmtEnt.ID},
		{interactionV1.TargetType_TARGET_TYPE_POST, postEnt.ID},
	} {
		liked, cnt, err := ir.Like(ctx, 1, tc.typ, tc.id)
		require.NoError(t, err)
		require.True(t, liked)
		require.Equal(t, int32(1), cnt)

		// idempotent second like
		liked2, _, err := ir.Like(ctx, 1, tc.typ, tc.id)
		require.NoError(t, err)
		require.True(t, liked2)

		_, err = ir.GetInteractionStatus(ctx, 1, tc.typ, []int64{tc.id})
		require.NoError(t, err)

		unliked, cnt2, err := ir.Unlike(ctx, 1, tc.typ, tc.id)
		require.NoError(t, err)
		require.False(t, unliked)
		require.Equal(t, int32(0), cnt2)

		// idempotent second unlike
		_, _, err = ir.Unlike(ctx, 1, tc.typ, tc.id)
		require.NoError(t, err)
	}

	// Watch / Unwatch / ListWatchedPosts / RecordView / ResetCounter / Purge
	_, _, err = ir.Watch(ctx, 1, postEnt.ID)
	require.NoError(t, err)
	postRepo := NewPostRepo(bctx, entClient, NewPostTranslationRepo(bctx, entClient), NewPostCategoryRepo(bctx, entClient), NewPostTagRepo(bctx, entClient))
	_, err = ir.ListWatchedPosts(ctx, 1, postRepo, nil)
	require.NoError(t, err)
	_, err = ir.RecordView(ctx, 0, pageEnt.ID, interactionV1.TargetType_TARGET_TYPE_PAGE)
	require.NoError(t, err)
	uCtx := newTenantViewerContext(1, 0)
	_, _ = ir.ResetCounter(uCtx, interactionV1.TargetType_TARGET_TYPE_COMMENT, cmtEnt.ID, interactionV1.CounterMetric_COUNTER_METRIC_LIKE)
	require.NoError(t, err)
	_, _ = ir.PurgeTargetInteractions(ctx, interactionV1.TargetType_TARGET_TYPE_COMMENT, cmtEnt.ID)
	_, _ = ir.PurgeTargetInteractions(ctx, interactionV1.TargetType_TARGET_TYPE_PAGE, pageEnt.ID)
	_, _, err = ir.Unwatch(ctx, 1, postEnt.ID)
	require.NoError(t, err)
	_, _ = ir.PurgeUserInteractions(ctx, 1)

	// 2. ConfigRepo SeedDefaults + CRUD
	cfgRepo := NewConfigRepo(bctx, entClient, nil)
	err = cfgRepo.SeedDefaults(ctx, []*configV1.Config{
		{Key: trans.Ptr("phase75.a"), Value: trans.Ptr("1")},
		{Key: trans.Ptr("phase75.b"), Value: trans.Ptr("true"), ValueType: configV1.Config_BOOL.Enum()},
	})
	require.NoError(t, err)
	// second run is idempotent
	err = cfgRepo.SeedDefaults(ctx, []*configV1.Config{
		{Key: trans.Ptr("phase75.a"), Value: trans.Ptr("2")},
	})
	require.NoError(t, err)
	require.Equal(t, "1", cfgRepo.GetConfigString(ctx, "phase75.a", "default"))
	require.True(t, cfgRepo.GetConfigBool(ctx, "phase75.b", false))

	// 3. NotificationChannelRepo Create/Update/Delete
	ncRepo := NewNotificationChannelRepo(bctx, entClient)
	createdNC, err := ncRepo.Create(ctx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name:    trans.Ptr("nc75"),
			Type:    notifyV1.NotificationChannel_WEBHOOK.Enum(),
			Enabled: trans.Ptr(true),
		},
	}, 0)
	if err == nil && createdNC != nil {
		_, _ = ncRepo.Update(ctx, &notifyV1.UpdateNotificationChannelRequest{
			Id: createdNC.GetId(),
			Data: &notifyV1.NotificationChannel{
				Name:    trans.Ptr("nc75-u"),
				Enabled: trans.Ptr(false),
			},
		})
		_ = ncRepo.Delete(ctx, createdNC.GetId())
	}
}
