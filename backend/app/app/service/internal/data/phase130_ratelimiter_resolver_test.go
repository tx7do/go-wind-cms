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
	"google.golang.org/grpc"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
)

type fakeTenantCli130 struct {
	identityV1.TenantServiceClient
	resp *identityV1.ResolveTenantByDomainResponse
	err  error
}

func (f fakeTenantCli130) ResolveTenantByDomain(context.Context, *identityV1.ResolveTenantByDomainRequest, ...grpc.CallOption) (*identityV1.ResolveTenantByDomainResponse, error) {
	return f.resp, f.err
}

func TestAppDataRateLimiterAndResolver_Phase130(t *testing.T) {
	// 1. TenantResolver
	require.Nil(t, NewTenantResolver(nil))
	r := NewTenantResolver(fakeTenantCli130{resp: &identityV1.ResolveTenantByDomainResponse{TenantId: 7}})
	tid, err := r.ResolveTenantIDByDomain(context.Background(), "demo.local")
	require.NoError(t, err)
	require.Equal(t, int64(7), tid)

	rNil := NewTenantResolver(fakeTenantCli130{resp: nil})
	tid, err = rNil.ResolveTenantIDByDomain(context.Background(), "empty.local")
	require.NoError(t, err)
	require.Equal(t, int64(0), tid)

	// 2. LoginRateLimiter
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	rl := NewLoginRateLimiter(bctx, rdb)
	ctx := context.Background()

	var nilRL *LoginRateLimiter
	require.Equal(t, 0, nilRL.FailureAttempts(ctx, "1.1.1.1", "u"))
	nilRL.Reset(ctx, "1.1.1.1", "u")

	for i := 0; i < loginFailThreshold; i++ {
		_, _, _, err = rl.CheckAndIncr(ctx, "1.2.3.4", "bob")
		require.NoError(t, err)
	}
	locked, err := rl.IsLocked(ctx, "1.2.3.4", "bob")
	require.NoError(t, err)
	require.True(t, locked)
	rl.Reset(ctx, "1.2.3.4", "bob")
	require.Equal(t, 0, rl.FailureAttempts(ctx, "1.2.3.4", "bob"))
}
