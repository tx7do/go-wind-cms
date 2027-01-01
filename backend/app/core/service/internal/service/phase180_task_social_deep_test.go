package service

import (
	"context"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/socialdistribution"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestTaskUpdateAndControl_Phase180(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	taskRepo := data.NewTaskRepo(bctx, entClient)
	svc := &TaskService{
		log:           bctx.NewLoggerHelper("task/test"),
		taskRepo:      taskRepo,
		taskScheduler: stubTaskScheduler179{},
	}

	// validateTaskFields
	require.Error(t, validateTaskFields(nil))
	require.Error(t, validateTaskFields(&taskV1.Task{}))
	require.Error(t, validateTaskFields(&taskV1.Task{TypeName: trans.Ptr("t"), Type: taskV1.Task_PERIODIC.Enum()}))
	require.NoError(t, validateTaskFields(&taskV1.Task{TypeName: trans.Ptr("t"), Type: taskV1.Task_PERIODIC.Enum(), CronSpec: trans.Ptr("* * * * *")}))

	// Update guards
	_, err := svc.Update(ctx, nil)
	require.Error(t, err)
	_, err = svc.Update(ctx, &taskV1.UpdateTaskRequest{Data: &taskV1.Task{}})
	require.Error(t, err)

	// Create a periodic task, then Update + ControlTask (Start, Stop, Restart)
	created, err := entClient.Client().Task.Create().
		SetTypeName("job.phase180").
		SetType("PERIODIC").
		SetCronSpec("* * * * *").
		SetEnable(true).
		Save(ctx)
	require.NoError(t, err)

	_, err = svc.Update(ctx, &taskV1.UpdateTaskRequest{
		Id:         created.ID,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"cron_spec", "enable"}},
		Data: &taskV1.Task{
			TypeName: trans.Ptr("job.phase180"),
			Type:     taskV1.Task_PERIODIC.Enum(),
			CronSpec: trans.Ptr("*/5 * * * *"),
			Enable:   trans.Ptr(true),
		},
	})
	require.NoError(t, err)

	_, err = svc.ControlTask(ctx, &taskV1.ControlTaskRequest{
		TypeName:    "job.phase180",
		ControlType: taskV1.ControlTaskRequest_Restart,
	})
	require.NoError(t, err)
	_, err = svc.ControlTask(ctx, &taskV1.ControlTaskRequest{
		TypeName:    "job.phase180",
		ControlType: taskV1.ControlTaskRequest_Stop,
	})
	require.NoError(t, err)
	_, err = svc.ControlTask(ctx, &taskV1.ControlTaskRequest{
		TypeName:    "job.phase180",
		ControlType: taskV1.ControlTaskRequest_Start,
	})
	require.NoError(t, err)
}

func TestSocialWorkersWithCandidates_Phase180(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	distRepo := data.NewSocialDistributionRepo(bctx, entClient)
	acctRepo := data.NewSocialAccountRepo(bctx, entClient)
	taskSvc := &TaskService{
		log:           bctx.NewLoggerHelper("task/test"),
		taskScheduler: stubTaskScheduler179{},
	}
	svc := &SocialService{
		log:              bctx.NewLoggerHelper("social/test"),
		distributionRepo: distRepo,
		accountRepo:      acctRepo,
		taskService:      taskSvc,
	}

	// Due scheduled distribution re-enqueued
	_, err := entClient.Client().SocialDistribution.Create().
		SetTenantID(1).
		SetPostID(1).
		SetAccountID(1).
		SetPlatform("PLATFORM_BLUESKY").
		SetStatus(socialdistribution.Status("STATUS_SCHEDULED")).
		SetPublishTime(time.Now().Add(-time.Minute)).
		Save(ctx)
	require.NoError(t, err)
	require.NoError(t, svc.PublishSweepWorker("social.distribution.sweep", nil))

	// Stats sync candidate with missing account hits resolveProvider failure path cleanly
	_, err = entClient.Client().SocialDistribution.Create().
		SetTenantID(1).
		SetPostID(2).
		SetAccountID(999999).
		SetPlatform("PLATFORM_BLUESKY").
		SetStatus(socialdistribution.Status("STATUS_PUBLISHED")).
		SetPublishedAt(time.Now().Add(-24 * time.Hour)).
		Save(ctx)
	require.NoError(t, err)
	require.NoError(t, svc.StatsSyncWorker("social.distribution.stats.sync", nil))

	// resolveProvider missing account error
	_, _, err = svc.resolveProvider(ctx, &socialV1.SocialDistribution{AccountId: trans.Ptr(int64(999999))})
	require.Error(t, err)
}
