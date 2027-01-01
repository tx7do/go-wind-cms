package service

import (
	"context"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

type fakeTaskScheduler struct {
	added   []string
	removed []string
	tasks   []string
}

func (f *fakeTaskScheduler) TaskTypeExists(taskType string) bool {
	return taskType == "backup" || taskType == "social.publish.sweep"
}

func (f *fakeTaskScheduler) NewTask(typeName string, _ any, _ ...asynq.Option) error {
	f.tasks = append(f.tasks, typeName)
	return nil
}

func (f *fakeTaskScheduler) NewWaitResultTask(typeName string, _ any, _ ...asynq.Option) error {
	f.tasks = append(f.tasks, typeName)
	return nil
}

func (f *fakeTaskScheduler) NewPeriodicTask(_, taskType string, _ any, _ ...asynq.Option) (string, error) {
	f.added = append(f.added, taskType)
	return "entry-" + taskType, nil
}

func (f *fakeTaskScheduler) RemovePeriodicTask(id string) error {
	f.removed = append(f.removed, id)
	return nil
}

func (f *fakeTaskScheduler) RemoveAllPeriodicTask() {
	f.removed = append(f.removed, "ALL")
}

func (f *fakeTaskScheduler) GetRegisteredTaskTypes() []string {
	return []string{"backup", "social.publish.sweep"}
}

func TestTaskServiceDeep_SchedulerAndHelpers(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	taskRepo := data.NewTaskRepo(bctx, entClient)
	svc := NewTaskService(bctx, taskRepo, nil, nil, nil, nil)
	sched := &fakeTaskScheduler{}
	svc.RegisterTaskScheduler(sched)

	// Helpers
	require.ElementsMatch(t, []string{"a", "b"}, tableNamesOf(map[string]any{"b": 1, "a": 2}))
	gz, err := gzipBytes([]byte("hello backup data"))
	require.NoError(t, err)
	require.NotEmpty(t, gz)

	entryDTO := scheduleEntryToDTO(&asynq.SchedulerEntry{
		ID:   "e1",
		Spec: "0 * * * *",
		Task: asynq.NewTask("social.publish.sweep", nil),
		Next: time.Now(),
		Prev: time.Now(),
	})
	require.Equal(t, "social.publish.sweep", entryDTO.GetTaskType())

	now := time.Now()
	f1 := failureToDTO(&asynq.TaskInfo{
		ID:            "t1",
		Type:          "backup",
		Queue:         "default",
		Retried:       2,
		MaxRetry:      3,
		LastErr:       "boom",
		LastFailedAt:  now,
		CompletedAt:   now,
	}, "retry")
	f2 := failureToDTO(&asynq.TaskInfo{
		ID:           "t2",
		Type:         "backup",
		Queue:        "default",
		LastFailedAt: now.Add(-time.Minute),
	}, "archived")
	require.NotNil(t, failureTime(f1))
	failures := []*taskV1.SystemTaskFailure{f2, f1}
	sortFailures(failures)
	require.Equal(t, "retry", failures[0].GetState())

	// validateTaskFields
	require.Error(t, validateTaskFields(&taskV1.Task{}))
	require.NoError(t, validateTaskFields(&taskV1.Task{
		Type:     taskV1.Task_PERIODIC.Enum(),
		TypeName: trans.Ptr("backup"),
		CronSpec: trans.Ptr("0 * * * *"),
	}))

	// ListTaskTypeName
	typeResp, err := svc.ListTaskTypeName(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	require.NotEmpty(t, typeResp.GetTypeNames())

	// Create task & convertTaskOption & start/stop/control
	_, err = svc.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			Type:     taskV1.Task_PERIODIC.Enum(),
			TypeName: trans.Ptr("backup"),
			CronSpec: trans.Ptr("0 * * * *"),
			Enable:   trans.Ptr(true),
			TaskPayload: trans.Ptr(`{"retention_days":7}`),
			TaskOptions: &taskV1.TaskOption{
				MaxRetry: trans.Ptr(uint32(3)),
			},
		},
	})
	require.NoError(t, err)

	list, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.NotEmpty(t, list.Items)
	taskID := list.Items[0].GetId()
	taskDTO := list.Items[0]

	opts, _ := svc.convertTaskOption(taskDTO)
	require.NotNil(t, opts)

	// Start/Stop/Control
	require.NoError(t, svc.startTask(taskDTO))
	require.NoError(t, svc.stopTask(taskDTO))

	_, err = svc.ControlTask(ctx, &taskV1.ControlTaskRequest{
		TypeName:    taskDTO.GetTypeName(),
		ControlType: taskV1.ControlTaskRequest_Stop,
	})
	require.NoError(t, err)
	_, err = svc.ControlTask(ctx, &taskV1.ControlTaskRequest{
		TypeName:    taskDTO.GetTypeName(),
		ControlType: taskV1.ControlTaskRequest_Start,
	})
	require.NoError(t, err)

	// StartAll / StopAll / RestartAll
	_, err = svc.StartAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = svc.StopAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	rResp, err := svc.RestartAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	require.NotNil(t, rResp)

	// NewTask delegates to scheduler
	require.NoError(t, svc.NewTask("backup", map[string]any{"x": 1}))

	// Delete
	_, err = svc.Delete(ctx, &taskV1.DeleteTaskRequest{
		QueryBy: &taskV1.DeleteTaskRequest_Id{Id: taskID},
	})
	require.NoError(t, err)
}
