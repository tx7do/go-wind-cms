package client

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
)

func TestClientNilConfigGuards_Phase168(t *testing.T) {
	nilBctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, nil, log.DefaultLogger)

	require.Nil(t, NewDiscovery(nilBctx))
	require.Nil(t, NewMinIoClient(nilBctx))

	cli, cleanup, err := NewRedisClient(nilBctx)
	require.NoError(t, err)
	require.Nil(t, cli)
	cleanup()

	esCli, esCleanup, esErr := NewElasticSearchClient(nilBctx)
	require.NoError(t, esErr)
	require.Nil(t, esCli)
	esCleanup()
}
