package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	webhookV1 "go-wind-cms/api/gen/go/webhook/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestWebhookRepoSqlite_CRUDAndDeliveries(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewWebhookRepo(testBootstrapContext(), entClient)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &webhookV1.Webhook{
		Url:         trans.Ptr("https://example.com/hook"),
		Secret:      trans.Ptr("s3cr3t"),
		Events:      []string{"post.published", "post.deleted"},
		Enabled:     trans.Ptr(true),
		Description: trans.Ptr("publish hook"),
	})
	require.NoError(t, err)
	whID := created.GetId()
	require.NotZero(t, whID)

	got, err := repo.Get(ctx, whID)
	require.NoError(t, err)
	require.Equal(t, "https://example.com/hook", got.GetUrl())

	items, total, err := repo.List(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Len(t, items, 1)

	matched, err := repo.ListEnabledForEvent(ctx, 0, "post.published")
	require.NoError(t, err)
	require.Len(t, matched, 1)

	unmatched, err := repo.ListEnabledForEvent(ctx, 0, "comment.created")
	require.NoError(t, err)
	require.Empty(t, unmatched)

	// Delivery lifecycle
	deliveryID, err := repo.CreateDelivery(ctx, whID, "post.published", 101, 0)
	require.NoError(t, err)
	require.NotZero(t, deliveryID)

	require.NoError(t, repo.UpdateDeliveryResult(ctx, deliveryID, true, 200, "", 42))

	deliveries, dTotal, err := repo.ListDeliveries(ctx, whID, 10)
	require.NoError(t, err)
	require.Equal(t, 1, dTotal)
	require.Len(t, deliveries, 1)

	pruned, err := repo.PruneDeliveriesOlderThan(ctx, time.Now().Add(time.Hour), 100)
	require.NoError(t, err)
	require.Equal(t, 1, pruned)

	// Update
	updated, err := repo.Update(ctx, whID, &webhookV1.Webhook{
		Url:     trans.Ptr("https://example.com/hook-v2"),
		Enabled: trans.Ptr(false),
		Events:  []string{"post.published"},
	})
	require.NoError(t, err)
	require.Equal(t, "https://example.com/hook-v2", updated.GetUrl())

	// Delete
	require.NoError(t, repo.Delete(ctx, whID))
	_, err = repo.Get(ctx, whID)
	require.Error(t, err)
}
