package data

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

func TestLoginRateLimiter_Phase130(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	rl := NewLoginRateLimiter(bctx, rdb)
	ctx := context.Background()

	// nil limiter fail-open
	var nilRL *LoginRateLimiter
	locked, _, _, err := nilRL.CheckAndIncr(ctx, "1.1.1.1", "u")
	require.NoError(t, err)
	require.False(t, locked)
	locked, err = nilRL.IsLocked(ctx, "1.1.1.1", "u")
	require.NoError(t, err)
	require.False(t, locked)
	require.Equal(t, 0, nilRL.FailureAttempts(ctx, "1.1.1.1", "u"))
	nilRL.Reset(ctx, "1.1.1.1", "u")

	// Normal increment to lock threshold
	require.Equal(t, 0, rl.FailureAttempts(ctx, "1.2.3.4", "alice"))
	for i := 0; i < loginFailThreshold; i++ {
		locked, _, _, err = rl.CheckAndIncr(ctx, "1.2.3.4", "alice")
		require.NoError(t, err)
		require.False(t, locked)
	}
	locked, _, _, err = rl.CheckAndIncr(ctx, "1.2.3.4", "alice")
	require.NoError(t, err)
	require.True(t, locked)
	locked, err = rl.IsLocked(ctx, "1.2.3.4", "alice")
	require.NoError(t, err)
	require.True(t, locked)
	require.GreaterOrEqual(t, rl.FailureAttempts(ctx, "1.2.3.4", "alice"), loginFailThreshold)

	rl.Reset(ctx, "1.2.3.4", "alice")
	require.Equal(t, 0, rl.FailureAttempts(ctx, "1.2.3.4", "alice"))
	require.NotNil(t, NewLoginRateLimiterForTest(rdb))
}
