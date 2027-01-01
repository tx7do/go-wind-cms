package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

type fPortalMenuCli struct{ permissionV1.MenuServiceClient }

func (f *fPortalMenuCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListMenuResponse, error) {
	return &permissionV1.ListMenuResponse{
		Items: []*permissionV1.Menu{
			{Id: trans.Ptr(int64(1)), Name: trans.Ptr("Home"), Meta: &permissionV1.MenuMeta{Authority: []string{"admin"}}},
		},
		Total: 1,
	}, nil
}

type fPortalPermCli struct{ permissionV1.PermissionServiceClient }

func (f *fPortalPermCli) ListPermissionResources(_ context.Context, _ *permissionV1.ListPermissionResourcesRequest, _ ...grpc.CallOption) (*permissionV1.ListPermissionResourcesResponse, error) {
	return &permissionV1.ListPermissionResourcesResponse{
		Resources: map[int32]*permissionV1.PermissionResourceIds{
			int32(permissionV1.ListPermissionResourcesRequest_MENU.Number()): {Ids: []int64{1, 1, 2}},
		},
	}, nil
}
func (f *fPortalPermCli) ListPermissionCodesByIds(_ context.Context, _ *permissionV1.ListPermissionCodesByIdsRequest, _ ...grpc.CallOption) (*permissionV1.ListPermissionCodesByIdsResponse, error) {
	return &permissionV1.ListPermissionCodesByIdsResponse{PermissionCodes: []string{"sys:access_backend"}}, nil
}

type fPortalRoleCli struct{ permissionV1.RoleServiceClient }

func (f *fPortalRoleCli) ListPermissionIds(_ context.Context, _ *permissionV1.ListPermissionIdsRequest, _ ...grpc.CallOption) (*permissionV1.ListPermissionIdsResponse, error) {
	return &permissionV1.ListPermissionIdsResponse{PermissionIds: []int64{10}}, nil
}
func (f *fPortalRoleCli) ListRoleIdsByCodes(_ context.Context, _ *permissionV1.ListRoleIdsByCodesRequest, _ ...grpc.CallOption) (*permissionV1.ListRoleIdsByCodesResponse, error) {
	return &permissionV1.ListRoleIdsByCodesResponse{RoleIds: []int64{100}}, nil
}
func (f *fPortalRoleCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListRoleResponse, error) {
	return &permissionV1.ListRoleResponse{Items: []*permissionV1.Role{{Id: trans.Ptr(int64(100)), Code: trans.Ptr("admin")}}, Total: 1}, nil
}
func (f *fPortalRoleCli) UnassignRolesFromUser(_ context.Context, _ *permissionV1.UnassignRolesFromUserRequest, _ ...grpc.CallOption) (*permissionV1.UnassignRolesFromUserResponse, error) {
	return &permissionV1.UnassignRolesFromUserResponse{}, nil
}
func (f *fPortalRoleCli) GetUserRoles(_ context.Context, _ *permissionV1.GetUserRolesRequest, _ ...grpc.CallOption) (*permissionV1.GetUserRolesResponse, error) {
	return &permissionV1.GetUserRolesResponse{}, nil
}
func (f *fPortalRoleCli) ListHiddenFieldsByUser(_ context.Context, _ *permissionV1.ListHiddenFieldsByUserRequest, _ ...grpc.CallOption) (*permissionV1.ListHiddenFieldsByUserResponse, error) {
	return &permissionV1.ListHiddenFieldsByUserResponse{}, nil
}

type fPortalUserCli struct{ identityV1.UserServiceClient }

func (f *fPortalUserCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.ListUserResponse, error) {
	return &identityV1.ListUserResponse{Total: 1}, nil
}
func (f *fPortalUserCli) Count(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.CountUserResponse, error) {
	return &identityV1.CountUserResponse{Count: 1}, nil
}
func (f *fPortalUserCli) Get(_ context.Context, _ *identityV1.GetUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	return &identityV1.User{Id: trans.Ptr(int64(2)), Username: trans.Ptr("u2"), TenantId: trans.Ptr(int64(1)), RoleIds: []int64{100}}, nil
}
func (f *fPortalUserCli) Create(_ context.Context, _ *identityV1.CreateUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	return &identityV1.User{Id: trans.Ptr(int64(3))}, nil
}
func (f *fPortalUserCli) Delete(_ context.Context, _ *identityV1.DeleteUserRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fPortalUserCli) UserExists(_ context.Context, _ *identityV1.UserExistsRequest, _ ...grpc.CallOption) (*identityV1.UserExistsResponse, error) {
	return &identityV1.UserExistsResponse{Exist: true}, nil
}

type fAuthCli struct{ authenticationV1.AuthenticationServiceClient }

func (f *fAuthCli) WhoAmI(_ context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*authenticationV1.WhoAmIResponse, error) {
	return &authenticationV1.WhoAmIResponse{UserId: 1, Username: "admin"}, nil
}

func TestPortalUserAndAuthHelpers_Phase49(t *testing.T) {
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   1,
		Username: trans.Ptr("admin"),
		TenantId: trans.Ptr(int64(1)),
		Roles:    []string{"admin"},
	})

	// AdminPortalService
	portal := &AdminPortalService{
		log:                     log.NewHelper(log.DefaultLogger),
		menuServiceClient:       &fPortalMenuCli{},
		permissionServiceClient: &fPortalPermCli{},
		roleServiceClient:       &fPortalRoleCli{},
		userServiceClient:       &fPortalUserCli{},
	}
	require.NotEmpty(t, portal.menuListToQueryString([]int64{1, 2}, true))
	require.NotEmpty(t, portal.menuListToQueryString([]int64{1, 2}, false))

	menuIDs, err := portal.queryMultipleRolesMenusByRoleIds(ctx, nil)
	require.NoError(t, err)
	require.Nil(t, menuIDs)

	menuIDs, err = portal.queryMultipleRolesMenusByRoleIds(ctx, []int64{100})
	require.NoError(t, err)
	require.Len(t, menuIDs, 2)

	_, err = portal.GetMyPermissionCode(context.Background(), &emptypb.Empty{})
	require.Error(t, err)
	_, err = portal.GetMyPermissionCode(ctx, &emptypb.Empty{})
	require.NoError(t, err)

	_, err = portal.GetNavigation(context.Background(), &emptypb.Empty{})
	require.Error(t, err)
	_, err = portal.GetNavigation(ctx, &emptypb.Empty{})
	require.NoError(t, err)

	// admin UserService
	uSvc := &UserService{
		log:               log.NewHelper(log.DefaultLogger),
		userServiceClient: &fPortalUserCli{},
		roleServiceClient: &fPortalRoleCli{},
	}
	uSvc.init()
	_, err = uSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = uSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = uSvc.Get(ctx, &identityV1.GetUserRequest{})
	require.NoError(t, err)
	_, err = uSvc.UserExists(ctx, &identityV1.UserExistsRequest{})
	require.NoError(t, err)
	_, err = uSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = uSvc.Create(context.Background(), &identityV1.CreateUserRequest{Data: &identityV1.User{}})
	require.Error(t, err)
	_, err = uSvc.Create(ctx, &identityV1.CreateUserRequest{Data: &identityV1.User{Username: trans.Ptr("u3"), RoleIds: []int64{100}}})
	require.NoError(t, err)
	_, err = uSvc.Delete(ctx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: 2}})
	require.NoError(t, err)

	// admin AuthenticationService helpers
	aSvc := &AuthenticationService{
		log:                         log.NewHelper(log.DefaultLogger),
		authenticationServiceClient: &fAuthCli{},
	}
	require.True(t, resolveCookieSecure(nil))
	_ = refreshCookieFromRequest(context.Background())
	_ = isCredentialFailure(nil)

	who, err := aSvc.WhoAmI(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	require.Equal(t, "admin", who.GetUsername())
}
