package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestPermissionSync_Phase73(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	apiRepo := data.NewApiRepo(bctx, entClient)
	paRepo := data.NewPermissionApiRepo(bctx, entClient)
	pmRepo := data.NewPermissionMenuRepo(bctx, entClient)
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, paRepo, pmRepo, rpRepo)
	pgRepo := data.NewPermissionGroupRepo(bctx, entClient)
	permSvc := NewPermissionService(bctx, permRepo, pgRepo, nil, apiRepo, nil)

	// Seed an enabled API so appendAPis exercises sorting + permission derivation
	err := apiRepo.Create(ctx, &permissionV1.CreateApiRequest{
		Data: &permissionV1.Api{
			Module:      trans.Ptr("content"),
			Operation:   trans.Ptr("ListPosts"),
			Path:        trans.Ptr("/admin/v1/posts"),
			Method:      trans.Ptr("GET"),
			Description: trans.Ptr("list posts"),
			Status:      permissionV1.Api_ON.Enum(),
		},
	})
	require.NoError(t, err)

	// nil guard
	_, err = permSvc.SyncPermissions(ctx, nil)
	require.Error(t, err)

	// First sync: insert group + derived permissions (tests Bug #16 fix: Sorting instead of bare OrderBy)
	_, err = permSvc.SyncPermissions(ctx, &permissionV1.SyncPermissionsRequest{
		PermissionGroups: []*permissionV1.PermissionGroup{
			{Name: trans.Ptr("Content"), Module: trans.Ptr("content")},
		},
		Permissions: []*permissionV1.Permission{
			{Name: trans.Ptr("Stale Perm"), Code: trans.Ptr("biz:stale:read"), Status: permissionV1.Permission_ON.Enum()},
		},
	})
	require.NoError(t, err)

	// Second sync: update existing + remove stale perm
	_, err = permSvc.SyncPermissions(ctx, &permissionV1.SyncPermissionsRequest{
		PermissionGroups: []*permissionV1.PermissionGroup{
			{Name: trans.Ptr("Content"), Module: trans.Ptr("content")},
		},
	})
	require.NoError(t, err)
}
