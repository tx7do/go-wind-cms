package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

type stubMenuClient187 struct {
	permissionV1.MenuServiceClient
}

func (stubMenuClient187) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListMenuResponse, error) {
	return &permissionV1.ListMenuResponse{
		Items: []*permissionV1.Menu{
			{Id: trans.Ptr(int64(1)), Name: trans.Ptr("Dashboard"), Path: trans.Ptr("/dashboard")},
		},
	}, nil
}

type stubPermClient187 struct {
	permissionV1.PermissionServiceClient
}

func (stubPermClient187) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountPermissionResponse, error) {
	return &permissionV1.CountPermissionResponse{Count: 1}, nil
}
func (stubPermClient187) SyncPermissions(context.Context, *permissionV1.SyncPermissionsRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestPermissionSyncGuards_Phase187(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	svc := NewPermissionService(bctx, stubPermClient187{}, nil, nil, nil, stubMenuClient187{})

	// Non-platform-admin rejected
	_, err := svc.SyncPermissions(context.Background(), &emptypb.Empty{})
	require.Error(t, err)

	// Platform admin succeeds
	adminCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          1,
		TenantId:        trans.Ptr(int64(0)),
		DataScope:       identityV1.DataScope_ALL.Enum(),
		IsPlatformAdmin: trans.Ptr(true),
	})
	_, err = svc.SyncPermissions(adminCtx, &emptypb.Empty{})
	require.NoError(t, err)
}
