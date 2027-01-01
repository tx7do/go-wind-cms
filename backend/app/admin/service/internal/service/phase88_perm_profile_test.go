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
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

type fakePermCli88 struct{ permissionV1.PermissionServiceClient }

func (f *fakePermCli88) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountPermissionResponse, error) {
	return &permissionV1.CountPermissionResponse{Count: 1}, nil
}
func (f *fakePermCli88) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListPermissionResponse, error) {
	return &permissionV1.ListPermissionResponse{
		Items: []*permissionV1.Permission{{Id: trans.Ptr(int64(1)), Code: trans.Ptr("post:view"), GroupId: trans.Ptr(int64(10))}},
	}, nil
}
func (f *fakePermCli88) Get(context.Context, *permissionV1.GetPermissionRequest, ...grpc.CallOption) (*permissionV1.Permission, error) {
	return &permissionV1.Permission{Id: trans.Ptr(int64(1)), Code: trans.Ptr("post:view"), GroupId: trans.Ptr(int64(10))}, nil
}
func (f *fakePermCli88) Create(context.Context, *permissionV1.CreatePermissionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakePermCli88) Update(context.Context, *permissionV1.UpdatePermissionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakePermCli88) Delete(context.Context, *permissionV1.DeletePermissionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakePermCli88) SyncPermissions(context.Context, *permissionV1.SyncPermissionsRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakePermCli88) ListPermissionResources(context.Context, *permissionV1.ListPermissionResourcesRequest, ...grpc.CallOption) (*permissionV1.ListPermissionResourcesResponse, error) {
	return &permissionV1.ListPermissionResourcesResponse{}, nil
}

type fakePermGroupCli88 struct{ permissionV1.PermissionGroupServiceClient }

func (f *fakePermGroupCli88) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListPermissionGroupResponse, error) {
	return &permissionV1.ListPermissionGroupResponse{Items: []*permissionV1.PermissionGroup{{Id: trans.Ptr(int64(10)), Name: trans.Ptr("Content")}}}, nil
}
func (f *fakePermGroupCli88) Get(context.Context, *permissionV1.GetPermissionGroupRequest, ...grpc.CallOption) (*permissionV1.PermissionGroup, error) {
	return &permissionV1.PermissionGroup{Id: trans.Ptr(int64(10)), Name: trans.Ptr("Content")}, nil
}

type fakeMenuCli88 struct{ permissionV1.MenuServiceClient }

func (f *fakeMenuCli88) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListMenuResponse, error) {
	return &permissionV1.ListMenuResponse{}, nil
}

type fakeRoleCli88 struct{ permissionV1.RoleServiceClient }

func (f *fakeRoleCli88) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListRoleResponse, error) {
	return &permissionV1.ListRoleResponse{}, nil
}

type fakeUserCli88 struct{ identityV1.UserServiceClient }

func (f *fakeUserCli88) Get(context.Context, *identityV1.GetUserRequest, ...grpc.CallOption) (*identityV1.User, error) {
	return &identityV1.User{Id: trans.Ptr(int64(1)), Username: trans.Ptr("u88")}, nil
}
func (f *fakeUserCli88) Update(context.Context, *identityV1.UpdateUserRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakeCredCli88 struct{ authenticationV1.UserCredentialServiceClient }

func (f *fakeCredCli88) ChangeCredential(context.Context, *authenticationV1.ChangeCredentialRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestAdminPermAndProfile_Phase88(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)
	platCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          1,
		TenantId:        trans.Ptr(int64(0)),
		IsPlatformAdmin: trans.Ptr(true),
		Roles:           []string{"super:admin"},
	})

	// 1. PermissionService
	permSvc := NewPermissionService(bctx, &fakePermCli88{}, &fakePermGroupCli88{}, &fakeRoleCli88{}, &fakeApiCli67{}, &fakeMenuCli88{})
	_, err := permSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = permSvc.Get(platCtx, &permissionV1.GetPermissionRequest{QueryBy: &permissionV1.GetPermissionRequest_Id{Id: 1}})
	require.NoError(t, err)
	_, err = permSvc.Create(platCtx, nil)
	require.Error(t, err)
	_, err = permSvc.Create(platCtx, &permissionV1.CreatePermissionRequest{Data: &permissionV1.Permission{Code: trans.Ptr("x")}})
	require.NoError(t, err)
	_, err = permSvc.Update(platCtx, nil)
	require.Error(t, err)
	_, err = permSvc.Update(platCtx, &permissionV1.UpdatePermissionRequest{Id: 1, Data: &permissionV1.Permission{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}})
	require.NoError(t, err)
	_, err = permSvc.Delete(platCtx, &permissionV1.DeletePermissionRequest{QueryBy: &permissionV1.DeletePermissionRequest_Id{Id: 1}})
	require.NoError(t, err)
	_, err = permSvc.SyncPermissions(platCtx, &emptypb.Empty{})
	require.NoError(t, err)

	// 2. UserProfileService
	upSvc := NewUserProfileService(bctx, &fakeUserCli88{}, nil, nil, nil, &fakeRoleCli88{}, &fakeCredCli88{})
	u, err := upSvc.GetUser(platCtx, &emptypb.Empty{})
	require.NoError(t, err)
	require.Equal(t, int64(1), u.GetId())
	_, err = upSvc.UpdateUser(platCtx, nil)
	require.Error(t, err)
	_, err = upSvc.UpdateUser(platCtx, &identityV1.UpdateUserRequest{
		Data:       &identityV1.User{Nickname: trans.Ptr("Nick88")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname"}},
	})
	require.NoError(t, err)
	_, err = upSvc.ChangePassword(platCtx, &identityV1.ChangePasswordRequest{OldPassword: "old", NewPassword: "new"})
	require.NoError(t, err)
	_, err = upSvc.BindContact(platCtx, &identityV1.BindContactRequest{})
	require.Error(t, err)
	_, err = upSvc.VerifyContact(platCtx, &identityV1.VerifyContactRequest{})
	require.Error(t, err)
}
