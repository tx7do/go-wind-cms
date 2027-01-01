package service

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

type fakeTaskCli156 struct {
	taskV1.TaskServiceClient
	err error
}

func (f fakeTaskCli156) InspectSystemTasks(context.Context, *taskV1.InspectSystemTasksRequest, ...grpc.CallOption) (*taskV1.InspectSystemTasksResponse, error) {
	return &taskV1.InspectSystemTasksResponse{}, f.err
}
func (f fakeTaskCli156) Delete(context.Context, *taskV1.DeleteTaskRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, f.err
}
func (f fakeTaskCli156) ControlTask(context.Context, *taskV1.ControlTaskRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, f.err
}
func (f fakeTaskCli156) StopAllTask(context.Context, *emptypb.Empty, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, f.err
}
func (f fakeTaskCli156) StartAllTask(context.Context, *emptypb.Empty, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, f.err
}
func (f fakeTaskCli156) RestartAllTask(context.Context, *emptypb.Empty, ...grpc.CallOption) (*taskV1.RestartAllTaskResponse, error) {
	return &taskV1.RestartAllTaskResponse{}, f.err
}

func TestAdminTaskServiceErrors_Phase156(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, IsPlatformAdmin: trans.Ptr(true)})
	svc := NewTaskService(bctx, fakeTaskCli156{err: errors.New("core down")})

	_, err := svc.InspectSystemTasks(ctx, &taskV1.InspectSystemTasksRequest{})
	require.Error(t, err)
	_, err = svc.Delete(ctx, &taskV1.DeleteTaskRequest{})
	require.Error(t, err)
	_, err = svc.ControlTask(ctx, &taskV1.ControlTaskRequest{})
	require.Error(t, err)
	_, err = svc.StopAllTask(ctx, &emptypb.Empty{})
	require.Error(t, err)
	_, err = svc.StartAllTask(ctx, &emptypb.Empty{})
	require.Error(t, err)
	_, err = svc.RestartAllTask(ctx, &emptypb.Empty{})
	require.Error(t, err)

	// Happy paths
	svcOK := NewTaskService(bctx, fakeTaskCli156{})
	_, err = svcOK.InspectSystemTasks(ctx, &taskV1.InspectSystemTasksRequest{})
	require.NoError(t, err)
	_, err = svcOK.Delete(ctx, &taskV1.DeleteTaskRequest{})
	require.NoError(t, err)
	_, err = svcOK.ControlTask(ctx, &taskV1.ControlTaskRequest{})
	require.NoError(t, err)
	_, err = svcOK.StopAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = svcOK.StartAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = svcOK.RestartAllTask(ctx, &emptypb.Empty{})
	require.NoError(t, err)
}
