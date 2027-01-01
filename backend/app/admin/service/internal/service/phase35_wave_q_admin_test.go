package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
)

type fAdminTaskCli struct{ taskV1.TaskServiceClient }

func (f *fAdminTaskCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*taskV1.ListTaskResponse, error) {
	return &taskV1.ListTaskResponse{Total: 1}, nil
}
func (f *fAdminTaskCli) Get(_ context.Context, _ *taskV1.GetTaskRequest, _ ...grpc.CallOption) (*taskV1.Task, error) {
	return &taskV1.Task{Id: trans.Ptr(int64(1))}, nil
}
func (f *fAdminTaskCli) ListTaskExecutions(_ context.Context, _ *taskV1.ListTaskExecutionsRequest, _ ...grpc.CallOption) (*taskV1.ListTaskExecutionsResponse, error) {
	return &taskV1.ListTaskExecutionsResponse{}, nil
}
func (f *fAdminTaskCli) ListTaskTypeName(_ context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*taskV1.ListTaskTypeNameResponse, error) {
	return &taskV1.ListTaskTypeNameResponse{}, nil
}
func (f *fAdminTaskCli) Create(_ context.Context, _ *taskV1.CreateTaskRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fAdminTaskCli) Update(_ context.Context, _ *taskV1.UpdateTaskRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fAdminMsgCli struct{ internalMessageV1.InternalMessageServiceClient }

func (f *fAdminMsgCli) ListMessage(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*internalMessageV1.ListInternalMessageResponse, error) {
	return &internalMessageV1.ListInternalMessageResponse{Total: 1}, nil
}
func (f *fAdminMsgCli) GetMessage(_ context.Context, _ *internalMessageV1.GetInternalMessageRequest, _ ...grpc.CallOption) (*internalMessageV1.InternalMessage, error) {
	return &internalMessageV1.InternalMessage{Id: trans.Ptr(int64(1))}, nil
}
func (f *fAdminMsgCli) CreateMessage(_ context.Context, _ *internalMessageV1.CreateInternalMessageRequest, _ ...grpc.CallOption) (*internalMessageV1.InternalMessage, error) {
	return &internalMessageV1.InternalMessage{Id: trans.Ptr(int64(1))}, nil
}
func (f *fAdminMsgCli) UpdateMessage(_ context.Context, _ *internalMessageV1.UpdateInternalMessageRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fAdminMsgCli) DeleteMessage(_ context.Context, _ *internalMessageV1.DeleteInternalMessageRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fAdminMsgCli) RevokeMessage(_ context.Context, _ *internalMessageV1.RevokeMessageRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fAdminAuthValidateCli struct{ authenticationV1.AuthenticationServiceClient }

func (f *fAdminAuthValidateCli) ValidateToken(_ context.Context, req *authenticationV1.ValidateTokenRequest, _ ...grpc.CallOption) (*authenticationV1.ValidateTokenResponse, error) {
	if req.GetToken() == "blocked" {
		return &authenticationV1.ValidateTokenResponse{IsBlocked: true}, nil
	}
	if req.GetToken() == "invalid" {
		return &authenticationV1.ValidateTokenResponse{IsValid: false}, nil
	}
	return &authenticationV1.ValidateTokenResponse{
		IsValid: true,
		Payload: &authenticationV1.UserTokenPayload{UserId: 1},
	}, nil
}

func TestAdminWaveQ_KnowledgeTaskAndInternalMessage(t *testing.T) {
	pCtx := platformAdminCtx(1)
	l := adminTestLogger()
	mask := &fieldmaskpb.FieldMask{Paths: []string{"name"}}

	// TaskService
	tSvc := &TaskService{log: l, taskServiceClient: &fAdminTaskCli{}}
	_, err := tSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = tSvc.Get(pCtx, &taskV1.GetTaskRequest{})
	require.NoError(t, err)
	_, err = tSvc.ListTaskExecutions(pCtx, &taskV1.ListTaskExecutionsRequest{})
	require.NoError(t, err)
	_, err = tSvc.ListTaskTypeName(pCtx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = tSvc.Create(pCtx, &taskV1.CreateTaskRequest{Data: &taskV1.Task{}})
	require.NoError(t, err)
	_, err = tSvc.Update(pCtx, &taskV1.UpdateTaskRequest{Id: 1, Data: &taskV1.Task{}, UpdateMask: mask})
	require.NoError(t, err)

	// InternalMessageService
	imSvc := &InternalMessageService{
		log:                          l,
		internalMessageServiceClient: &fAdminMsgCli{},
		authenticationServiceClient:  &fAdminAuthValidateCli{},
		userServiceClient:            &fUserCli{},
		clientType:                   authenticationV1.ClientType_admin,
	}
	imSvc.RegisterInternalMessagePublisher(nil)
	imSvc.HandleSubscribe("tok-abc", nil)
	require.NotEmpty(t, hashToken("tok-abc"))

	// HandleAuthorize: valid, blocked, invalid, stream mismatch
	okReq := httptest.NewRequest(http.MethodGet, "/events?stream=good-tok", nil)
	require.NoError(t, imSvc.HandleAuthorize(okReq, "good-tok"))
	require.Error(t, imSvc.HandleAuthorize(okReq, "blocked"))
	require.Error(t, imSvc.HandleAuthorize(okReq, "invalid"))
	badStream := httptest.NewRequest(http.MethodGet, "/events?stream=other-tok", nil)
	require.Error(t, imSvc.HandleAuthorize(badStream, "good-tok"))

	// CRUD
	_, err = imSvc.ListMessage(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = imSvc.GetMessage(pCtx, &internalMessageV1.GetInternalMessageRequest{})
	require.NoError(t, err)
	_, err = imSvc.CreateMessage(pCtx, &internalMessageV1.CreateInternalMessageRequest{Data: &internalMessageV1.InternalMessage{}})
	require.NoError(t, err)
	_, err = imSvc.UpdateMessage(pCtx, &internalMessageV1.UpdateInternalMessageRequest{Id: 1, Data: &internalMessageV1.InternalMessage{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = imSvc.DeleteMessage(pCtx, &internalMessageV1.DeleteInternalMessageRequest{})
	require.NoError(t, err)
	_, err = imSvc.RevokeMessage(pCtx, &internalMessageV1.RevokeMessageRequest{})
	require.NoError(t, err)
}
