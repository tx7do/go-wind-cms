package data

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	interactionV1 "go-wind-cms/api/gen/go/interaction/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestInteractionAndExpErrPaths_Phase185(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	errClient := newErrEntClient152(t, "phase185")
	ctx := enttest.NewSystemContext(context.Background())

	iRepo := NewInteractionRepo(bctx, errClient)
	_, _, err := iRepo.Watch(ctx, 1, 1)
	require.Error(t, err)
	_, _, err = iRepo.Unwatch(ctx, 1, 1)
	require.Error(t, err)
	_, err = iRepo.ResetCounter(ctx, interactionV1.TargetType(1), 1, interactionV1.CounterMetric(1))
	require.Error(t, err)
}
