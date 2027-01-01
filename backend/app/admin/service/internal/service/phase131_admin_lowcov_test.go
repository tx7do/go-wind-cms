package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

type fakePostDelCli131 struct {
	contentV1.PostServiceClient
}

func (fakePostDelCli131) Delete(context.Context, *contentV1.DeletePostRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakePageDelCli131 struct {
	contentV1.PageServiceClient
}

func (fakePageDelCli131) Delete(context.Context, *contentV1.DeletePageRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakePermCli131 struct {
	permissionV1.PermissionServiceClient
}

func (fakePermCli131) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountPermissionResponse, error) {
	return &permissionV1.CountPermissionResponse{Count: 1}, nil
}
func (fakePermCli131) Get(context.Context, *permissionV1.GetPermissionRequest, ...grpc.CallOption) (*permissionV1.Permission, error) {
	return &permissionV1.Permission{}, nil
}

type fakeIMRCli131 struct {
	internalMessageV1.InternalMessageRecipientServiceClient
}

func (fakeIMRCli131) ListUserInbox(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*internalMessageV1.ListUserInboxResponse, error) {
	return &internalMessageV1.ListUserInboxResponse{}, nil
}

type fakeApiAuditCli131 struct {
	auditV1.ApiAuditLogServiceClient
}

func (fakeApiAuditCli131) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*auditV1.ListApiAuditLogResponse, error) {
	return &auditV1.ListApiAuditLogResponse{}, nil
}

type fakeTenantAdminCli131 struct {
	identityV1.TenantServiceClient
}

func (fakeTenantAdminCli131) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.CountTenantResponse, error) {
	return &identityV1.CountTenantResponse{Count: 1}, nil
}
func (fakeTenantAdminCli131) CreateTenantWithAdminUser(context.Context, *identityV1.CreateTenantWithAdminUserRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestAdminLowCov_Phase131(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	platCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1, IsPlatformAdmin: trans.Ptr(true)})

	postSvc := NewPostService(bctx, fakePostDelCli131{}, nil, nil)
	_, err := postSvc.Delete(platCtx, &contentV1.DeletePostRequest{QueryBy: &contentV1.DeletePostRequest_Id{Id: 1}})
	require.NoError(t, err)

	pageSvc := NewPageService(bctx, fakePageDelCli131{}, nil, nil)
	_, err = pageSvc.Delete(platCtx, &contentV1.DeletePageRequest{QueryBy: &contentV1.DeletePageRequest_Id{Id: 1}})
	require.NoError(t, err)

	permSvc := NewPermissionService(bctx, fakePermCli131{}, nil, nil, nil, nil)
	_, err = permSvc.Get(platCtx, &permissionV1.GetPermissionRequest{QueryBy: &permissionV1.GetPermissionRequest_Id{Id: 1}})
	require.NoError(t, err)

	imrSvc := NewInternalMessageRecipientService(bctx, nil, fakeIMRCli131{})
	_, err = imrSvc.ListUserInbox(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)

	auditSvc := NewApiAuditLogService(bctx, fakeApiAuditCli131{}, nil)
	_, err = auditSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)

	tenSvc := NewTenantService(bctx, nil, nil, fakeTenantAdminCli131{}, nil)
	_, err = tenSvc.CreateTenantWithAdminUser(platCtx, &identityV1.CreateTenantWithAdminUserRequest{
		Tenant:   &identityV1.Tenant{},
		User:     &identityV1.User{},
		Password: "secret",
	})
	require.NoError(t, err)
}
