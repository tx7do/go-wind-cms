package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
	"go-wind-cms/pkg/task"
)

func TestTaskOptionsAndAgentResume_Phase157(t *testing.T) {
	bctx := testSvcBootstrapCtx()
	ctx := context.Background()

	ts := &TaskService{log: bctx.NewLoggerHelper("task/test")}

	// convertTaskOption: nil + all options + default retention
	opts, payload := ts.convertTaskOption(nil)
	require.Nil(t, opts)
	require.Nil(t, payload)

	fullTask := &taskV1.Task{
		TaskPayload: trans.Ptr(`{"k":"v"}`),
		TaskOptions: &taskV1.TaskOption{
			MaxRetry:  trans.Ptr(uint32(3)),
			Timeout:   durationpb.New(30 * time.Second),
			Deadline:  timestamppb.New(time.Now().Add(time.Hour)),
			ProcessIn: durationpb.New(5 * time.Second),
			ProcessAt: timestamppb.New(time.Now().Add(time.Minute)),
			UniqueTtl: durationpb.New(10 * time.Minute),
			Retention: durationpb.New(2 * time.Hour),
			Group:     trans.Ptr("grp"),
			TaskId:    trans.Ptr("tid-157"),
		},
	}
	opts, payload = ts.convertTaskOption(fullTask)
	require.GreaterOrEqual(t, len(opts), 9)
	require.NotNil(t, payload)

	noRet := &taskV1.Task{TaskOptions: &taskV1.TaskOption{MaxRetry: trans.Ptr(uint32(1))}}
	opts, _ = ts.convertTaskOption(noRet)
	require.Len(t, opts, 2)

	// startTask / stopTask / stopAllTask guards (nil task, nil scheduler)
	require.Error(t, ts.startTask(nil))
	require.Error(t, ts.startTask(&taskV1.Task{}))
	require.Error(t, ts.stopTask(nil))
	require.Error(t, ts.stopTask(&taskV1.Task{}))
	ts.stopAllTask(ctx)

	// AsyncBackup guards (nil taskData, unconfigured deps)
	require.Error(t, ts.AsyncBackup("backup", nil))
	require.Error(t, ts.AsyncBackup("backup", &task.BackupTaskData{Name: "manual-157"}))

	// ResumeAgentGraphFrom: non-approval, no outgoing edge, vanished target, happy path
	_, _, _, err := ResumeAgentGraphFrom(ctx, &agentGraph{
		Nodes: []agentGraphNode{{ID: "s", Type: "start"}},
	}, nil, "s", nil, &agentEngineDeps{})
	require.Error(t, err)

	_, _, _, err = ResumeAgentGraphFrom(ctx, &agentGraph{
		Nodes: []agentGraphNode{{ID: "a", Type: "approval"}},
	}, nil, "a", nil, &agentEngineDeps{})
	require.Error(t, err)

	_, _, _, err = ResumeAgentGraphFrom(ctx, &agentGraph{
		Nodes: []agentGraphNode{{ID: "a", Type: "approval"}},
		Edges: []agentGraphEdge{{Source: "a", Target: "missing"}},
	}, nil, "a", nil, &agentEngineDeps{})
	require.Error(t, err)

	out, trace, _, err := ResumeAgentGraphFrom(ctx, &agentGraph{
		Nodes: []agentGraphNode{
			{ID: "a", Type: "approval"},
			{ID: "e", Type: "end", Data: map[string]any{"output": "approved: {{a.decision}}"}},
		},
		Edges: []agentGraphEdge{{Source: "a", Target: "e"}},
	}, map[string]map[string]string{"a": {"decision": "yes"}}, "a", nil, &agentEngineDeps{})
	require.NoError(t, err)
	require.Equal(t, "approved: yes", out)
	require.NotEmpty(t, trace)
}
