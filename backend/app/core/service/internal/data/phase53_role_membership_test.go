package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/constants"
)

func TestRoleAndMembershipRepos_Phase53Deep(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// RoleRepo
	rpRepo := NewRolePermissionRepo(bctx, entClient)
	permRepo := NewPermissionRepo(bctx, entClient, NewPermissionApiRepo(bctx, entClient), NewPermissionMenuRepo(bctx, entClient), rpRepo)
	urRepo := NewUserRoleRepo(bctx, entClient)
	roleRepo := NewRoleRepo(bctx, entClient, rpRepo, permRepo, NewRoleMetadataRepo(bctx, entClient), urRepo)

	// Seed template role + permission
	p, err := entClient.Client().Permission.Create().SetName("P53").SetCode("p53:read").SetStatus("ON").Save(ctx)
	require.NoError(t, err)
	tmpl, err := roleRepo.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			TenantId:    trans.Ptr(int64(0)),
			Name:        trans.Ptr("Template Admin"),
			Code:        trans.Ptr(constants.TemplateRoleCodePrefix + constants.TenantAdminRoleCode),
			Type:        permissionV1.Role_TEMPLATE.Enum(),
			IsProtected: trans.Ptr(true),
			Status:      permissionV1.Role_ON.Enum(),
			Permissions: []int64{p.ID},
		},
	})
	require.NoError(t, err)

	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	copied, err := roleRepo.CreateTenantRoleFromTemplate(ctx, tx, 53, 1)
	require.NoError(t, err)
	require.Equal(t, int64(53), copied.GetTenantId())
	require.NoError(t, roleRepo.assignPermissionCodesToRole(ctx, tx, 53, 1, copied.GetId(), []string{"p53:read"}))
	require.NoError(t, tx.Commit())

	tvCtx := newTenantViewerContext(1, 53)
	byCodes, err := roleRepo.ListRolesByRoleCodes(tvCtx, []string{copied.GetCode()})
	require.NoError(t, err)
	require.NotEmpty(t, byCodes)
	codeList, err := roleRepo.ListRoleCodesByRoleIds(ctx, []int64{tmpl.GetId()})
	require.NoError(t, err)
	require.Contains(t, codeList, tmpl.GetCode())
	idList, err := roleRepo.ListRoleIDsByRoleCodes(tvCtx, []string{copied.GetCode()})
	require.NoError(t, err)
	require.Contains(t, idList, copied.GetId())

	// MembershipRepo
	mRepo := NewMembershipRepo(bctx, entClient, NewMembershipRoleRepo(bctx, entClient), NewMembershipPositionRepo(bctx, entClient), NewMembershipOrgUnitRepo(bctx, entClient))
	ur2 := NewUserRoleRepo(bctx, entClient)
	userRepo := NewUserRepo(bctx, entClient, ur2, NewUserOrgUnitRepo(bctx, entClient), NewUserPositionRepo(bctx, entClient), mRepo)
	u, err := userRepo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("m53_user"), TenantId: trans.Ptr(int64(53)), Status: identityV1.User_NORMAL.Enum()},
	})
	require.NoError(t, err)

	require.NoError(t, mRepo.AssignTenantMembershipWith(ctx, &identityV1.Membership{
		UserId:   u.Id,
		TenantId: trans.Ptr(int64(53)),
		RoleId:   copied.Id,
		Status:   identityV1.Membership_ACTIVE.Enum(),
	}))

	require.NoError(t, mRepo.SetUserRoleID(ctx, u.GetId(), copied.GetId()))
	require.NoError(t, mRepo.SetUserOrgUnitID(ctx, u.GetId(), 1))
	require.NoError(t, mRepo.SetUserPositionID(ctx, u.GetId(), 1))
	require.NoError(t, mRepo.SetUserStatus(ctx, u.GetId(), identityV1.Membership_ACTIVE.Enum()))
	endAt := time.Now().Add(24 * time.Hour)
	require.NoError(t, mRepo.SetUserEndAt(ctx, u.GetId(), &endAt))
	_, err = mRepo.ListUserIDsByOrgUnitIDs(ctx, []int64{1}, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByPositionIDs(ctx, []int64{1}, true)
	require.NoError(t, err)
	_, err = mRepo.ListUserIDsByRoleIDs(ctx, []int64{copied.GetId()}, true)
	require.NoError(t, err)
	mt, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, mRepo.CleanRelationsByUserID(tvCtx, mt, u.GetId()))
	require.NoError(t, mt.Commit())
}
