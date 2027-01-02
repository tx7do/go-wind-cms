package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/constants"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestRoleService_TenantCannotGrantUnheldPermissions(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uouRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	mRepo := data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), rpRepo)
	roleRepo := data.NewRoleRepo(bctx, entClient, rpRepo, permRepo, data.NewRoleMetadataRepo(bctx, entClient), urRepo)
	tenantRepo := data.NewTenantRepo(bctx, entClient)
	rfpRepo := data.NewRoleFieldPermissionRepo(bctx, entClient)
	roleSvc := NewRoleService(bctx, roleRepo, tenantRepo, urRepo, userRepo, rfpRepo)

	tenant, err := tenantRepo.Create(sysCtx, &identityV1.Tenant{
		Name:   trans.Ptr("Acme"),
		Code:   trans.Ptr("acme-sec"),
		Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)
	tid := tenant.GetId()

	permBackend, err := entClient.Client().Permission.Create().
		SetName("Access Backend").
		SetCode(constants.SystemAccessBackendPermissionCode).
		SetStatus("ON").
		Save(sysCtx)
	require.NoError(t, err)
	permPlatform, err := entClient.Client().Permission.Create().
		SetName("Platform Admin").
		SetCode(constants.SystemPlatformAdminPermissionCode).
		SetStatus("ON").
		Save(sysCtx)
	require.NoError(t, err)

	// Tenant manager role only holds sys:access_backend
	mgrRole, err := roleRepo.Create(sysCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			TenantId:    trans.Ptr(tid),
			Name:        trans.Ptr("Acme Manager"),
			Code:        trans.Ptr("acme:mgr"),
			Status:      permissionV1.Role_ON.Enum(),
			Type:        permissionV1.Role_TENANT.Enum(),
			Permissions: []int64{permBackend.ID},
		},
	})
	require.NoError(t, err)

	mgrUser, err := userRepo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			TenantId: trans.Ptr(tid),
			Username: trans.Ptr("acmeboss"),
			Status:   identityV1.User_NORMAL.Enum(),
			RoleIds:  []int64{mgrRole.GetId()},
		},
	})
	require.NoError(t, err)

	tenantCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(mgrUser.GetId(), tid, 0, "", 0))

	// Create with sys:platform_admin must be denied
	_, err = roleSvc.Create(tenantCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			TenantId:    trans.Ptr(tid),
			Name:        trans.Ptr("Evil Role"),
			Code:        trans.Ptr("evil"),
			Status:      permissionV1.Role_ON.Enum(),
			Type:        permissionV1.Role_TENANT.Enum(),
			Permissions: []int64{permBackend.ID, permPlatform.ID},
		},
	})
	require.Error(t, err)

	// Create with only held permission must succeed
	_, err = roleSvc.Create(tenantCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			TenantId:    trans.Ptr(tid),
			Name:        trans.Ptr("Helper Role"),
			Code:        trans.Ptr("helper"),
			Status:      permissionV1.Role_ON.Enum(),
			Type:        permissionV1.Role_TENANT.Enum(),
			Permissions: []int64{permBackend.ID},
		},
	})
	require.NoError(t, err)

	helperIDs, err := roleRepo.ListRoleIDsByRoleCodes(tenantCtx, []string{"helper"})
	require.NoError(t, err)
	require.Len(t, helperIDs, 1)

	// Update adding sys:platform_admin must be denied
	_, err = roleSvc.Update(tenantCtx, &permissionV1.UpdateRoleRequest{
		Id: helperIDs[0],
		Data: &permissionV1.Role{
			Id:          trans.Ptr(helperIDs[0]),
			Permissions: []int64{permBackend.ID, permPlatform.ID},
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"permissions"}},
	})
	require.Error(t, err)

	// Platform/system context may still create role with sys:platform_admin
	_, err = roleSvc.Create(sysCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			TenantId:    trans.Ptr(int64(0)),
			Name:        trans.Ptr("Platform Helper"),
			Code:        trans.Ptr("platform_helper"),
			Status:      permissionV1.Role_ON.Enum(),
			Type:        permissionV1.Role_SYSTEM.Enum(),
			Permissions: []int64{permBackend.ID, permPlatform.ID},
		},
	})
	require.NoError(t, err)
}

func TestAuthenticationService_IsPlatformAdminRequiresTenantZero(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uouRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	mRepo := data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), rpRepo)
	roleRepo := data.NewRoleRepo(bctx, entClient, rpRepo, permRepo, data.NewRoleMetadataRepo(bctx, entClient), urRepo)
	tenantRepo := data.NewTenantRepo(bctx, entClient)

	svc := NewAuthenticationService(bctx, nil, nil, userRepo, roleRepo, tenantRepo, permRepo, nil, nil, nil, nil)

	tenant, err := tenantRepo.Create(sysCtx, &identityV1.Tenant{
		Name:   trans.Ptr("Acme"),
		Code:   trans.Ptr("acme-ipa"),
		Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)

	permBackend, err := entClient.Client().Permission.Create().
		SetName("Access Backend").
		SetCode(constants.SystemAccessBackendPermissionCode).
		SetStatus("ON").
		Save(sysCtx)
	require.NoError(t, err)
	permPlatform, err := entClient.Client().Permission.Create().
		SetName("Platform Admin").
		SetCode(constants.SystemPlatformAdminPermissionCode).
		SetStatus("ON").
		Save(sysCtx)
	require.NoError(t, err)

	// Tenant role poisoned with sys:platform_admin
	tenantRole, err := roleRepo.Create(sysCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			TenantId:    tenant.Id,
			Name:        trans.Ptr("Poisoned"),
			Code:        trans.Ptr("poisoned"),
			Status:      permissionV1.Role_ON.Enum(),
			Permissions: []int64{permBackend.ID, permPlatform.ID},
		},
	})
	require.NoError(t, err)
	tenantUser, err := userRepo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			TenantId: tenant.Id,
			Username: trans.Ptr("tuser"),
			Status:   identityV1.User_NORMAL.Enum(),
			RoleIds:  []int64{tenantRole.GetId()},
		},
	})
	require.NoError(t, err)

	tenantPayload := &authenticationV1.UserTokenPayload{}
	err = svc.authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne(
		sysCtx, tenantUser.GetId(), tenant.GetId(), authenticationV1.ClientType_admin, tenantPayload,
	)
	require.NoError(t, err)
	require.False(t, tenantPayload.GetIsPlatformAdmin(), "tenant user must never receive IsPlatformAdmin=true")

	// Platform user (tenant 0) holding sys:platform_admin still gets true
	platRole, err := roleRepo.Create(sysCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			TenantId:    trans.Ptr(int64(0)),
			Name:        trans.Ptr("Plat Admin"),
			Code:        trans.Ptr("plat_admin_test"),
			Status:      permissionV1.Role_ON.Enum(),
			Permissions: []int64{permBackend.ID, permPlatform.ID},
		},
	})
	require.NoError(t, err)
	platUser, err := userRepo.Create(sysCtx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			TenantId: trans.Ptr(int64(0)),
			Username: trans.Ptr("puser"),
			Status:   identityV1.User_NORMAL.Enum(),
			RoleIds:  []int64{platRole.GetId()},
		},
	})
	require.NoError(t, err)

	platPayload := &authenticationV1.UserTokenPayload{}
	err = svc.authorizeAndEnrichUserTokenPayloadUserTenantRelationOneToOne(
		sysCtx, platUser.GetId(), 0, authenticationV1.ClientType_admin, platPayload,
	)
	require.NoError(t, err)
	require.True(t, platPayload.GetIsPlatformAdmin(), "platform user holding sys:platform_admin should get IsPlatformAdmin=true")
}
