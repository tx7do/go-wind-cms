package service

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestTaskServiceInspectorAndExecutions_Phase111(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	mr := miniredis.RunT(t)
	taskRepo := data.NewTaskRepo(bctx, entClient)
	svc := NewTaskService(bctx, taskRepo, nil, nil, nil, nil)

	// No scheduler guards
	_, err := svc.ListTaskTypeName(ctx, nil)
	require.Error(t, err)
	require.Error(t, svc.NewTask("x", nil))

	// No URI -> error
	_, err = svc.getAsynqInspector()
	require.Error(t, err)
	_, err = svc.ListTaskExecutions(ctx, &taskV1.ListTaskExecutionsRequest{})
	require.Error(t, err)
	_, err = svc.InspectSystemTasks(ctx, &taskV1.InspectSystemTasksRequest{})
	require.Error(t, err)

	// Invalid URI -> error
	svc.asynqRedisURI = "://bad-uri"
	_, err = svc.getAsynqInspector()
	require.Error(t, err)

	// Valid miniredis URI
	svc.asynqRedisURI = "redis://" + mr.Addr()
	insp, err := svc.getAsynqInspector()
	require.NoError(t, err)
	require.NotNil(t, insp)
	t.Cleanup(func() { _ = insp.Close() })

	// Enqueue one pending task so ListTaskExecutions & InspectSystemTasks hit item loops
	cli := asynq.NewClient(asynq.RedisClientOpt{Addr: mr.Addr()})
	t.Cleanup(func() { _ = cli.Close() })
	_, err = cli.Enqueue(asynq.NewTask("demo.job", []byte(`{"a":1}`)), asynq.Queue("default"))
	require.NoError(t, err)

	execResp, err := svc.ListTaskExecutions(ctx, &taskV1.ListTaskExecutionsRequest{
		Page:     1,
		PageSize: 10,
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, execResp.GetTotal(), int64(1))

	filtered, err := svc.ListTaskExecutions(ctx, &taskV1.ListTaskExecutionsRequest{
		TypeName: trans.Ptr("no.such.job"),
	})
	require.NoError(t, err)
	require.Equal(t, int64(0), filtered.GetTotal())

	// InspectSystemTasks hits summarizeQueues on miniredis
	insResp, err := svc.InspectSystemTasks(ctx, &taskV1.InspectSystemTasksRequest{})
	require.NoError(t, err)
	require.Equal(t, "default", insResp.GetQueue())
	require.NotEmpty(t, insResp.GetSummaries())
}

func TestSocialServiceGuards_Phase111(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	acctRepo := data.NewSocialAccountRepo(bctx, entClient)
	distRepo := data.NewSocialDistributionRepo(bctx, entClient)
	svc := NewSocialService(bctx, acctRepo, distRepo, nil, nil, nil, nil, nil, nil, nil, nil)

	// UpdateSocialAccount / DeleteSocialAccount guards
	_, err := svc.UpdateSocialAccount(ctx, nil)
	require.Error(t, err)
	_, err = svc.DeleteSocialAccount(ctx, nil)
	require.Error(t, err)

	// CreateSocialDistribution validation guards
	_, err = svc.CreateSocialDistribution(ctx, nil)
	require.Error(t, err)
	_, err = svc.CreateSocialDistribution(ctx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{},
	})
	require.Error(t, err)
	_, err = svc.CreateSocialDistribution(ctx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{
			Platform: socialV1.Platform_PLATFORM_DEVTO.Enum(),
		},
	})
	require.Error(t, err)
	_, err = svc.CreateSocialDistribution(ctx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{
			Platform:  socialV1.Platform_PLATFORM_DEVTO.Enum(),
			AccountId: trans.Ptr(int64(1)),
		},
	})
	require.Error(t, err)
	_, err = svc.CreateSocialDistribution(ctx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{
			Platform:     socialV1.Platform_PLATFORM_DEVTO.Enum(),
			AccountId:    trans.Ptr(int64(1)),
			OverrideText: trans.Ptr("body"),
		},
	})
	require.Error(t, err)
	_, err = svc.CreateSocialDistribution(ctx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{
			Platform:     socialV1.Platform_PLATFORM_DEVTO.Enum(),
			AccountId:    trans.Ptr(int64(99999)),
			Title:        trans.Ptr("Hello"),
			OverrideText: trans.Ptr("body"),
		},
	})
	require.Error(t, err)
	_, err = svc.CreateSocialDistribution(ctx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{
			Platform:     socialV1.Platform_PLATFORM_BLUESKY.Enum(),
			AccountId:    trans.Ptr(int64(1)),
			OverrideText: trans.Ptr("body"),
			MediaIds:     []int64{1, 2, 3, 4, 5},
		},
	})
	require.Error(t, err)
	_, err = svc.CreateSocialDistribution(ctx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{
			Platform:     socialV1.Platform_PLATFORM_DEVTO.Enum(),
			AccountId:    trans.Ptr(int64(1)),
			Title:        trans.Ptr("T"),
			OverrideText: trans.Ptr("body"),
			MediaIds:     []int64{1},
		},
	})
	require.Error(t, err)

	// Helpers
	_, _, err = svc.resolveProvider(ctx, &socialV1.SocialDistribution{Platform: socialV1.Platform_PLATFORM_UNSPECIFIED.Enum()})
	require.Error(t, err)
}
