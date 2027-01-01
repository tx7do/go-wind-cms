package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"

	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
)

type stubRoleClient186 struct {
	permissionV1.RoleServiceClient
}

func (stubRoleClient186) Get(context.Context, *permissionV1.GetRoleRequest, ...grpc.CallOption) (*permissionV1.Role, error) {
	return &permissionV1.Role{Id: trans.Ptr(int64(1))}, nil
}

func TestAdminFileDownloadAndRoleGuards_Phase186(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ftSvc := &FileTransferService{log: bctx.NewLoggerHelper("ft/test")}

	// downloadFileFromURL rejects empty/private/invalid URLs safely
	_, err := ftSvc.downloadFileFromURL(context.Background(), "")
	require.Error(t, err)
	_, err = ftSvc.downloadFileFromURL(context.Background(), "http://127.0.0.1/secret")
	require.Error(t, err)
	_, err = ftSvc.downloadFileFromURL(context.Background(), "ftp://example.com/a.txt")
	require.Error(t, err)

	// RoleService.Update nil data guard
	rSvc := &RoleService{
		log:               bctx.NewLoggerHelper("role/test"),
		roleServiceClient: stubRoleClient186{},
	}
	_, err = rSvc.Update(context.Background(), &permissionV1.UpdateRoleRequest{})
	require.Error(t, err)
}
