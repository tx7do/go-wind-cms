package data

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestRoleFieldPermissionListHiddenFieldsByUser_Phase165(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ctx := enttest.NewSystemContext(context.Background())

	rfpRepo := NewRoleFieldPermissionRepo(bctx, entClient)
	urRepo := NewUserRoleRepo(bctx, entClient)
	uoRepo := NewUserOrgUnitRepo(bctx, entClient)
	upRepo := NewUserPositionRepo(bctx, entClient)
	memRepo := NewMembershipRepo(bctx, entClient, nil, nil, nil)
	userRepo := NewUserRepo(bctx, entClient, urRepo, uoRepo, upRepo, memRepo)

	// Missing user -> empty slice, nil err
	got, err := rfpRepo.ListHiddenFieldsByUser(ctx, userRepo, urRepo, 999999)
	require.NoError(t, err)
	require.Empty(t, got)

	// Platform user (tenant_id=0) -> empty slice
	platformUser, err := entClient.Client().User.Create().SetUsername("plat165").SetTenantID(0).Save(ctx)
	require.NoError(t, err)
	got, err = rfpRepo.ListHiddenFieldsByUser(ctx, userRepo, urRepo, platformUser.ID)
	require.NoError(t, err)
	require.Empty(t, got)

	// Tenant user with two roles & overlapping hidden fields
	tenantUser, err := entClient.Client().User.Create().SetUsername("tuser165").SetTenantID(7).Save(ctx)
	require.NoError(t, err)
	roleA, err := entClient.Client().Role.Create().SetName("rA165").SetCode("rA165").SetTenantID(7).Save(ctx)
	require.NoError(t, err)
	roleB, err := entClient.Client().Role.Create().SetName("rB165").SetCode("rB165").SetTenantID(7).Save(ctx)
	require.NoError(t, err)

	_, err = entClient.Client().UserRole.Create().
		SetUserID(tenantUser.ID).SetRoleID(roleA.ID).SetTenantID(7).Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().UserRole.Create().
		SetUserID(tenantUser.ID).SetRoleID(roleB.ID).SetTenantID(7).Save(ctx)
	require.NoError(t, err)

	require.NoError(t, rfpRepo.ReplaceForRole(ctx, roleA.ID, []*permissionV1.RoleFieldPermission{
		{Resource: "post", HiddenFields: []string{"cost", "author_email"}},
	}))
	require.NoError(t, rfpRepo.ReplaceForRole(ctx, roleB.ID, []*permissionV1.RoleFieldPermission{
		{Resource: "post", HiddenFields: []string{"cost", "secret"}},
	}))

	got, err = rfpRepo.ListHiddenFieldsByUser(ctx, userRepo, urRepo, tenantUser.ID)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"post.cost", "post.author_email", "post.secret"}, got)
}

func TestUserRoleAndRolePermissionErrPaths_Phase165(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	errClient := newErrEntClient152(t, "phase165")
	ctx := enttest.NewSystemContext(context.Background())

	urRepo := NewUserRoleRepo(bctx, errClient)
	rpRepo := NewRolePermissionRepo(bctx, errClient)

	tx, err := errClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()

	// UserRoleRepo error paths
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	require.Error(t, urRepo.AssignRolesToUser(canceledCtx, 1, nil))
	require.Error(t, urRepo.AssignRolesToUser(ctx, 1, []*permissionV1.UserRole{{UserId: trans.Ptr(int64(1)), RoleId: trans.Ptr(int64(2))}}))
	require.Error(t, urRepo.CleanRelationsByUserID(ctx, tx, 1))
	require.NoError(t, urRepo.CleanRelationsByUserID(ctx, tx, 0))
	require.Error(t, urRepo.CleanRelationsByUserIDs(ctx, tx, []int64{1, 2}))
	require.NoError(t, urRepo.CleanRelationsByUserIDs(ctx, tx, nil))
	require.Error(t, urRepo.CleanRelationsByRoleID(ctx, tx, 1))
	require.NoError(t, urRepo.CleanRelationsByRoleID(ctx, tx, 0))
	require.Error(t, urRepo.CleanRelationsByRoleIDs(ctx, tx, []int64{1, 2}))
	require.NoError(t, urRepo.CleanRelationsByRoleIDs(ctx, tx, nil))
	require.Error(t, urRepo.RemoveRolesFromUser(ctx, 1, []int64{2}))
	require.NoError(t, urRepo.RemoveRolesFromUser(ctx, 0, nil))
	_, err = urRepo.ListByUserID(ctx, 1, false)
	require.Error(t, err)

	// RolePermissionRepo error paths
	require.Error(t, rpRepo.CleanPermissions(ctx, tx, 1))
	require.Error(t, rpRepo.CleanByPermissionIDs(ctx, tx, []int64{1, 2}))
	require.NoError(t, rpRepo.CleanByPermissionIDs(ctx, tx, nil))
	require.Error(t, rpRepo.RemovePermissions(ctx, 1, 1, []int64{2}))
	require.Error(t, rpRepo.RemovePermissions(ctx, 1, 1, nil))
}

func TestMembershipPermRoleErrPaths_Phase165(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	errClient := newErrEntClient152(t, "phase165b")
	ctx := enttest.NewSystemContext(context.Background())

	mrRepo := NewMembershipRoleRepo(bctx, errClient)
	mpRepo := NewMembershipPositionRepo(bctx, errClient)
	moRepo := NewMembershipOrgUnitRepo(bctx, errClient)
	memRepo := NewMembershipRepo(bctx, errClient, mrRepo, mpRepo, moRepo)

	tx, err := errClient.Client().Tx(ctx)
	require.NoError(t, err)
	defer func() { _ = tx.Rollback() }()

	// MembershipRepo error paths
	require.Error(t, memRepo.AssignMembershipRoles(ctx, 1, []*permissionV1.MembershipRole{{RoleId: trans.Ptr(int64(1))}}))
	require.Error(t, memRepo.AssignMembershipPositions(ctx, 1, []*identityV1.MembershipPosition{{PositionId: trans.Ptr(int64(1))}}))
	require.Error(t, memRepo.AssignMembershipOrgUnits(ctx, 1, []*identityV1.MembershipOrgUnit{{OrgUnitId: trans.Ptr(int64(1))}}))
	require.Error(t, memRepo.SetUserRoleID(ctx, 1, 2))
	require.Error(t, memRepo.SetUserRoleID(ctx, 1, 0))
	require.Error(t, memRepo.CleanRelationsByUserID(ctx, tx, 1))

	// PermissionRepo error paths
	permRepo := NewPermissionRepo(bctx, errClient, NewPermissionApiRepo(bctx, errClient), NewPermissionMenuRepo(bctx, errClient), NewRolePermissionRepo(bctx, errClient))
	require.Error(t, permRepo.Delete(ctx, &permissionV1.DeletePermissionRequest{QueryBy: &permissionV1.DeletePermissionRequest_Id{Id: 1}}))
	require.Error(t, permRepo.Truncate(ctx))
}
