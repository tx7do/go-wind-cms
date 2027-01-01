package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestUserServiceEnrich_Phase92(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uouRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	mRepo := data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), rpRepo)
	roleRepo := data.NewRoleRepo(bctx, entClient, rpRepo, permRepo, data.NewRoleMetadataRepo(bctx, entClient), urRepo)
	ouRepo := data.NewOrgUnitRepo(bctx, entClient)
	posRepo := data.NewPositionRepo(bctx, entClient)
	tRepo := data.NewTenantRepo(bctx, entClient)
	cfgRepo := data.NewConfigRepoForTest(entClient)
	credRepo := data.NewUserCredentialRepo(bctx, entClient, password.NewBCryptCrypto(), cfgRepo)

	userSvc := NewUserService(bctx, userRepo, roleRepo, credRepo, posRepo, ouRepo, tRepo, nil, nil, nil)

	tenEnt, err := entClient.Client().Tenant.Create().SetName("T92").SetCode("t92").Save(ctx)
	require.NoError(t, err)
	roleEnt, err := entClient.Client().Role.Create().SetName("R92").SetCode("r92").Save(ctx)
	require.NoError(t, err)
	ouEnt, err := entClient.Client().OrgUnit.Create().SetName("OU92").Save(ctx)
	require.NoError(t, err)
	posEnt, err := entClient.Client().Position.Create().SetName("P92").SetCode("p92").SetOrgUnitID(ouEnt.ID).Save(ctx)
	require.NoError(t, err)

	u, err := userSvc.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username:    trans.Ptr("u92"),
			Nickname:    trans.Ptr("User 92"),
			TenantId:    trans.Ptr(tenEnt.ID),
			RoleIds:     []int64{roleEnt.ID},
			OrgUnitIds:  []int64{ouEnt.ID},
			PositionIds: []int64{posEnt.ID},
			Status:      identityV1.User_NORMAL.Enum(),
		},
		Password: trans.Ptr("InitPass123!"),
	})
	require.NoError(t, err)
	require.NotNil(t, u)

	// List enriches tenant/role/org_unit/position names (hits extractRelationIDs + fetchRelationInfo + bindRelations!)
	lst, err := userSvc.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.NotEmpty(t, lst.GetItems())

	// List with relation filter
	_, err = userSvc.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
		FilteringType: &paginationV1.PagingRequest_Query{
			Query: `{"role_ids":[1]}`,
		},
	})
	require.NoError(t, err)

	// EditUserPassword guards & happy path
	_, err = userSvc.EditUserPassword(ctx, &identityV1.EditUserPasswordRequest{UserId: u.GetId(), NewPassword: "NewStr0ng!92"})
	require.NoError(t, err)
	_, err = userSvc.EditUserPassword(ctx, &identityV1.EditUserPasswordRequest{UserId: 0})
	require.Error(t, err)
}
