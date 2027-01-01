package service

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"

	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	onlineSessionV1 "go-wind-cms/api/gen/go/online_session/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

type fakeApiAuditCli159 struct {
	auditV1.ApiAuditLogServiceClient
	items []*auditV1.ApiAuditLog
	err   error
}

func (f fakeApiAuditCli159) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListApiAuditLogResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &auditV1.ListApiAuditLogResponse{Items: f.items}, nil
}

type fakeApiListCli159 struct {
	permissionV1.ApiServiceClient
}

func (fakeApiListCli159) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListApiResponse, error) {
	return &permissionV1.ListApiResponse{
		Items: []*permissionV1.Api{{
			Path:              trans.Ptr("/admin/v1/posts"),
			Method:            trans.Ptr("GET"),
			Description:       trans.Ptr("List posts"),
			ModuleDescription: trans.Ptr("Content"),
		}},
	}, nil
}

type fakeInboxRecCli159 struct {
	internalMessageV1.InternalMessageRecipientServiceClient
	items []*internalMessageV1.InternalMessageRecipient
}

func (f fakeInboxRecCli159) ListUserInbox(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*internalMessageV1.ListUserInboxResponse, error) {
	return &internalMessageV1.ListUserInboxResponse{Items: f.items}, nil
}

type fakeMsgGetCli159 struct {
	internalMessageV1.InternalMessageServiceClient
	err error
}

func (f fakeMsgGetCli159) GetMessage(context.Context, *internalMessageV1.GetInternalMessageRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessage, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &internalMessageV1.InternalMessage{Title: trans.Ptr("Hello"), Content: trans.Ptr("World")}, nil
}

type fakeOnlineCli159 struct {
	onlineSessionV1.OnlineSessionServiceClient
}

func (fakeOnlineCli159) RevokeMy(context.Context, *onlineSessionV1.RevokeMyOnlineSessionRequest, ...grpc.CallOption) (*onlineSessionV1.RevokeMyOnlineSessionResponse, error) {
	return &onlineSessionV1.RevokeMyOnlineSessionResponse{}, nil
}

func TestAdminOver80_Phase159(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ctx := context.Background()

	// ApiAuditLogService.List (enriches api description/module + skips nil + error path)
	alSvc := &ApiAuditLogService{
		log:                      bctx.NewLoggerHelper("audit/test"),
		apiAuditLogServiceClient: fakeApiAuditCli159{items: []*auditV1.ApiAuditLog{nil, {Path: trans.Ptr("/admin/v1/posts"), HttpMethod: trans.Ptr("GET")}}},
		apiServiceClient:         fakeApiListCli159{},
	}
	alResp, err := alSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Len(t, alResp.GetItems(), 2)
	require.Equal(t, "List posts", alResp.GetItems()[1].GetApiDescription())

	alSvc.apiAuditLogServiceClient = fakeApiAuditCli159{err: errors.New("rpc down")}
	_, err = alSvc.List(ctx, &paginationV1.PagingRequest{})
	require.Error(t, err)

	// InternalMessageRecipientService.ListUserInbox (nil MessageId skip, happy path, get err skip)
	imrSvc := &InternalMessageRecipientService{
		log:                           bctx.NewLoggerHelper("imr/test"),
		messageRecipientServiceClient: fakeInboxRecCli159{items: []*internalMessageV1.InternalMessageRecipient{{}, {MessageId: trans.Ptr(int64(10))}}},
		messageServiceClient:          fakeMsgGetCli159{},
	}
	ibResp, err := imrSvc.ListUserInbox(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, "Hello", ibResp.GetItems()[1].GetTitle())

	imrSvc.messageServiceClient = fakeMsgGetCli159{err: errors.New("gone")}
	_, err = imrSvc.ListUserInbox(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)

	// OnlineSessionService.RevokeMyOnlineSession (no auth, nil req, happy path)
	osSvc := &OnlineSessionService{
		log:              bctx.NewLoggerHelper("online/test"),
		onlineSessionCli: fakeOnlineCli159{},
	}
	authCtx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{UserId: 7})
	_, err = osSvc.RevokeMyOnlineSession(ctx, &onlineSessionV1.RevokeMyOnlineSessionRequest{})
	require.Error(t, err)
	_, err = osSvc.RevokeMyOnlineSession(authCtx, nil)
	require.Error(t, err)
	_, err = osSvc.RevokeMyOnlineSession(authCtx, &onlineSessionV1.RevokeMyOnlineSessionRequest{})
	require.NoError(t, err)
}
