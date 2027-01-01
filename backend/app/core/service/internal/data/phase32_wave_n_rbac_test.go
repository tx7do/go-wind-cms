package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestPermissionRepoDeep_WaveN(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	paRepo := NewPermissionApiRepo(bctx, entClient)
	pmRepo := NewPermissionMenuRepo(bctx, entClient)
	rpRepo := NewRolePermissionRepo(bctx, entClient)
	repo := NewPermissionRepo(bctx, entClient, paRepo, pmRepo, rpRepo)

	// BatchCreate
	err := repo.BatchCreate(ctx, []*permissionV1.Permission{
		{Name: trans.Ptr("N Read"), Code: trans.Ptr("n:read"), Status: permissionV1.Permission_ON.Enum(), ApiIds: []int64{1}},
		{Name: trans.Ptr("N Write"), Code: trans.Ptr("n:write"), Status: permissionV1.Permission_ON.Enum(), MenuIds: []int64{2}},
	})
	require.NoError(t, err)

	// ListPermissionIdsByCodes & ListPermissionCodesByIds
	ids, err := repo.ListPermissionIdsByCodes(ctx, []string{"n:read", "n:write"})
	require.NoError(t, err)
	require.Len(t, ids, 2)

	exists, err := repo.IsExist(ctx, ids[0])
	require.NoError(t, err)
	require.True(t, exists)

	codes, err := repo.ListPermissionCodesByIds(ctx, ids)
	require.NoError(t, err)
	require.ElementsMatch(t, []string{"n:read", "n:write"}, codes)

	// GetPermissionIDsByCodesWithTx
	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	txIDs, err := repo.GetPermissionIDsByCodesWithTx(ctx, tx, []string{"n:read"})
	require.NoError(t, err)
	require.Len(t, txIDs, 1)
	require.NoError(t, tx.Commit())

	// Resource lookups
	apiIDs, err := repo.ListApiIDsByPermissionCodes(ctx, []string{"n:read"})
	require.NoError(t, err)
	_ = apiIDs

	menuIDs, err := repo.ListMenuIDsByPermissionCodes(ctx, []string{"n:write"})
	require.NoError(t, err)
	_ = menuIDs

	res, err := repo.ListPermissionResources(ctx, &permissionV1.ListPermissionResourcesRequest{PermissionIds: ids})
	require.NoError(t, err)
	_ = res

	// Clean helpers
	require.NoError(t, repo.CleanPermissionsByCodes(ctx, []string{"n:read"}))
	require.NoError(t, repo.CleanApiPermissions(ctx))
	require.NoError(t, repo.CleanDataPermissions(ctx))
	require.NoError(t, repo.CleanMenuPermissions(ctx))
	require.NoError(t, repo.TruncateBizPermissions(ctx))
}

func TestRoleAndFieldPermReposDeep_WaveN(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	urRepo := NewUserRoleRepo(bctx, entClient)
	rpRepo := NewRolePermissionRepo(bctx, entClient)
	permRepo := NewPermissionRepo(bctx, entClient, NewPermissionApiRepo(bctx, entClient), NewPermissionMenuRepo(bctx, entClient), rpRepo)
	rmRepo := NewRoleMetadataRepo(bctx, entClient)
	roleRepo := NewRoleRepo(bctx, entClient, rpRepo, permRepo, rmRepo, urRepo)

	// Seed a platform role
	_, err := roleRepo.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:   trans.Ptr("WaveN Admin"),
			Code:   trans.Ptr("waven:admin"),
			Type:   permissionV1.Role_SYSTEM.Enum(),
			Status: permissionV1.Role_ON.Enum(),
		},
	})
	require.NoError(t, err)

	cnt, err := roleRepo.count(ctx, nil)
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt, 1)

	platRole, err := roleRepo.GetPlatformRoleByCode(ctx, "waven:admin")
	require.NoError(t, err)
	rID := platRole.GetId()
	require.NotZero(t, rID)

	codes, err := roleRepo.ListRoleCodesByRoleIds(ctx, []int64{rID})
	require.NoError(t, err)
	require.Equal(t, []string{"waven:admin"}, codes)

	_, _ = roleRepo.ListRoleIDsByRoleCodes(newTenantViewerContext(1, 0), []string{"waven:admin"})

	_, _ = roleRepo.GetTenantRoleByCode(ctx, 99, "nonexistent")
	_, _ = roleRepo.GetTemplateRole(ctx, "tenant:admin")

	// AssignRolesToUser + ListPermissionIDsByUserID + CleanRelationsByRoleID
	require.NoError(t, urRepo.AssignRolesToUser(ctx, 501, []*permissionV1.UserRole{
		{UserId: trans.Ptr(int64(501)), RoleId: trans.Ptr(rID)},
	}))
	pIDs, err := roleRepo.ListPermissionIDsByUserID(ctx, 501)
	require.NoError(t, err)
	_ = pIDs

	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, urRepo.CleanRelationsByRoleID(ctx, tx, rID))
	require.NoError(t, tx.Commit())

	// RoleFieldPermissionRepo full cycle
	rfpRepo := NewRoleFieldPermissionRepo(bctx, entClient)
	require.NoError(t, rfpRepo.ReplaceForRole(ctx, rID, []*permissionV1.RoleFieldPermission{
		{Resource: "users", HiddenFields: []string{"mobile", "email"}},
	}))

	byRole, err := rfpRepo.ListByRoleID(ctx, rID)
	require.NoError(t, err)
	require.Len(t, byRole, 1)

	groups, err := rfpRepo.ListHiddenFieldGroupsByRoleIDs(ctx, []int64{rID})
	require.NoError(t, err)
	require.NotEmpty(t, groups)

	// ListHiddenFieldsByUser
	require.NoError(t, urRepo.AssignRolesToUser(ctx, 502, []*permissionV1.UserRole{
		{UserId: trans.Ptr(int64(502)), RoleId: trans.Ptr(rID)},
	}))
	uouRepo := NewUserOrgUnitRepo(bctx, entClient)
	upRepo := NewUserPositionRepo(bctx, entClient)
	mRepo := NewMembershipRepo(bctx, entClient, NewMembershipRoleRepo(bctx, entClient), NewMembershipPositionRepo(bctx, entClient), NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)
	hidden, err := rfpRepo.ListHiddenFieldsByUser(ctx, userRepo, urRepo, 502)
	require.NoError(t, err)
	_ = hidden
}
