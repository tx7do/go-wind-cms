package data

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestPhase9ReposNative(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. QuotaPlanRepo
	qpRepo := NewQuotaPlanRepo(bctx, entClient)
	qpID, err := qpRepo.Create(ctx, &identityV1.QuotaPlan{
		Name: "Pro Plan",
	}, 1)
	require.NoError(t, err)
	require.NotZero(t, qpID)

	got, err := qpRepo.Get(ctx, qpID)
	require.NoError(t, err)
	require.Equal(t, "Pro Plan", got.GetName())

	list, err := qpRepo.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)

	require.NoError(t, qpRepo.Delete(ctx, qpID))

	// 2. AccessKeyRateLimiter (miniredis)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	rl := NewAccessKeyRateLimiter(bctx, rdb)
	locked, err := rl.IsLocked(ctx, "1.2.3.4", "ak_1")
	require.NoError(t, err)
	require.False(t, locked)

	for i := 0; i < 6; i++ {
		_, _, _, err = rl.CheckAndIncr(ctx, "1.2.3.4", "ak_1")
		require.NoError(t, err)
	}
	locked, err = rl.IsLocked(ctx, "1.2.3.4", "ak_1")
	require.NoError(t, err)
	require.True(t, locked)

	rl.Reset(ctx, "1.2.3.4", "ak_1")
	locked, err = rl.IsLocked(ctx, "1.2.3.4", "ak_1")
	require.NoError(t, err)
	require.False(t, locked)

	// 3. VCodeCache (miniredis)
	vc := NewVCodeCache(rdb)
	require.NoError(t, vc.Save(ctx, "login", "user@example.com", "123456", time.Minute))
	require.True(t, vc.Verify(ctx, "login", "user@example.com", "123456"))
	require.False(t, vc.Verify(ctx, "login", "user@example.com", "123456"), "consumed after verify")
	require.False(t, vc.Verify(ctx, "login", "user@example.com", "999999"))
}
