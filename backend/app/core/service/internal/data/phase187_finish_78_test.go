package data

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	accesskeyV1 "go-wind-cms/api/gen/go/access_key/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestFinalDataErrPaths_Phase187(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	errClient := newErrEntClient152(t, "phase187")
	ctx := enttest.NewSystemContext(context.Background())

	// RoleRepo Create/Update/List
	rpRepo := NewRolePermissionRepo(bctx, errClient)
	urRepo := NewUserRoleRepo(bctx, errClient)
	roleRepo := NewRoleRepo(bctx, errClient, rpRepo, nil, nil, urRepo)
	_, err := roleRepo.List(ctx, &paginationV1.PagingRequest{})
	require.Error(t, err)
	_, err = roleRepo.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{Name: trans.Ptr("r"), Code: trans.Ptr("r")},
	})
	require.Error(t, err)
	require.Error(t, roleRepo.Update(ctx, &permissionV1.UpdateRoleRequest{
		Id: 1, Data: &permissionV1.Role{Name: trans.Ptr("r")},
	}))

	// PermissionRepo Create/Update/List
	permRepo := NewPermissionRepo(bctx, errClient, NewPermissionApiRepo(bctx, errClient), NewPermissionMenuRepo(bctx, errClient), rpRepo)
	_, err = permRepo.List(ctx, &paginationV1.PagingRequest{}, nil)
	require.Error(t, err)
	require.Error(t, permRepo.Create(ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{Name: trans.Ptr("p"), Code: trans.Ptr("p")},
	}))
	require.Error(t, permRepo.Update(ctx, &permissionV1.UpdatePermissionRequest{
		Id: 1, Data: &permissionV1.Permission{Name: trans.Ptr("p")},
	}))

	// ExperimentRepo
	expRepo := NewExperimentRepo(bctx, errClient)
	_, _, err = expRepo.List(ctx, &paginationV1.PagingRequest{})
	require.Error(t, err)
	_, err = expRepo.Get(ctx, 1)
	require.Error(t, err)
	_, err = expRepo.Create(ctx, &contentV1.Experiment{Name: trans.Ptr("e")})
	require.Error(t, err)
	_, err = expRepo.Update(ctx, 1, &contentV1.Experiment{Name: trans.Ptr("e")}, true)
	require.Error(t, err)
	require.Error(t, expRepo.Delete(ctx, 1))

	// AccessKeyRepo
	akRepo := NewAccessKeyRepo(bctx, errClient)
	_, err = akRepo.List(ctx, &paginationV1.PagingRequest{})
	require.Error(t, err)
	_, err = akRepo.Create(ctx, &accesskeyV1.AccessKey{Name: trans.Ptr("ak")}, "ak1", "hash1", 1)
	require.Error(t, err)

	// TenantQuotaRepo
	tqRepo := NewTenantQuotaRepo(bctx, errClient)
	_, err = tqRepo.List(ctx, &paginationV1.PagingRequest{})
	require.Error(t, err)
}
