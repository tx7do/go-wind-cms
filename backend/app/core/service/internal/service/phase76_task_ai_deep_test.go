package service

import (
	"context"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"

	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
	"go-wind-cms/pkg/task"
)

func TestTaskAndAiHelpers_Phase76(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))

	taskRepo := data.NewTaskRepo(bctx, entClient)
	fs := &fakeTaskScheduler{}
	svc := NewTaskService(bctx, taskRepo, nil, nil, nil, nil)
	svc.RegisterTaskScheduler(fs)

	// Pure DTO/sort helpers
	dto := failureToDTO(&asynq.TaskInfo{ID: "id1", Type: "backup", Queue: "default", LastErr: "boom", Retried: 2, MaxRetry: 3}, "retry")
	require.NotNil(t, dto)
	require.Nil(t, failureTime(nil))
	sortFailures([]*taskV1.SystemTaskFailure{
		{},
		{},
	})
	_ = scheduleEntryToDTO(&asynq.SchedulerEntry{ID: "e1", Spec: "* * * * *", Task: asynq.NewTask("backup", nil)})

	// Create a periodic task & exercise convertTaskOption / startTask / stopTask / ControlTask / StartAll / StopAll / RestartAll
	_, err := svc.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			TypeName:    trans.Ptr("backup"),
			Type:        taskV1.Task_PERIODIC.Enum(),
			CronSpec:    trans.Ptr("0 * * * *"),
			Enable:      trans.Ptr(true),
			TaskPayload: trans.Ptr(`{"foo":"bar"}`),
			TaskOptions: &taskV1.TaskOption{
				MaxRetry: trans.Ptr(uint32(3)),
				Timeout:  durationpb.New(30 * time.Second),
			},
		},
	})
	require.NoError(t, err)

	opts, payload := svc.convertTaskOption(&taskV1.Task{
		TypeName:    trans.Ptr("backup"),
		TaskPayload: trans.Ptr(`{"foo":"bar"}`),
		TaskOptions: &taskV1.TaskOption{
			MaxRetry: trans.Ptr(uint32(3)),
			Timeout:  durationpb.New(30 * time.Second),
		},
	})
	require.NotEmpty(t, opts)
	require.NotNil(t, payload)

	_, err = svc.StartAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = svc.StopAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = svc.RestartAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)

	tasks, err := entClient.Client().Task.Query().All(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, tasks)
	_, err = svc.ControlTask(ctx, &taskV1.ControlTaskRequest{TypeName: "backup", ControlType: taskV1.ControlTaskRequest_Stop})
	require.NoError(t, err)
	_, err = svc.ControlTask(ctx, &taskV1.ControlTaskRequest{TypeName: "backup", ControlType: taskV1.ControlTaskRequest_Start})
	require.NoError(t, err)
	_, err = svc.ControlTask(ctx, &taskV1.ControlTaskRequest{TypeName: "backup", ControlType: taskV1.ControlTaskRequest_Restart})
	require.NoError(t, err)

	// Inspector unavailable guards
	_, err = svc.InspectSystemTasks(ctx, &taskV1.InspectSystemTasksRequest{})
	require.Error(t, err)
	_, err = svc.ListTaskExecutions(ctx, &taskV1.ListTaskExecutionsRequest{})
	require.Error(t, err)

	// ai_content_service pure helper
	require.NotNil(t, paginationV1PagingNoLimit())
	ac := &AiContentService{}
	opID, tid := ac.operatorIds(uCtx)
	require.Equal(t, int64(1), opID)
	require.Equal(t, int64(0), tid)

	// ai_query_service helpers & empty payload guard
	aq := &AiQueryService{log: bctx.NewLoggerHelper("aq-test")}
	require.Equal(t, int64(1), aq.operatorID(uCtx))
	require.Error(t, aq.AsyncAiQueryRun("ai.query.run", nil))
	require.Error(t, aq.AsyncAiQueryRun("ai.query.run", &task.AiQueryRunPayload{}))
}
