package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestUserRolePermissionAndMessageServicesNativeSqlite(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uouRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	mRepo := data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)

	paRepo := data.NewPermissionApiRepo(bctx, entClient)
	pmRepo := data.NewPermissionMenuRepo(bctx, entClient)
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, paRepo, pmRepo, rpRepo)
	pgRepo := data.NewPermissionGroupRepo(bctx, entClient)
	rmRepo := data.NewRoleMetadataRepo(bctx, entClient)
	roleRepo := data.NewRoleRepo(bctx, entClient, rpRepo, permRepo, rmRepo, urRepo)
	tenantRepo := data.NewTenantRepo(bctx, entClient)
	posRepo := data.NewPositionRepo(bctx, entClient)
	ouRepo := data.NewOrgUnitRepo(bctx, entClient)
	cfgRepo := data.NewConfigRepoForTest(entClient)
	credRepo := data.NewUserCredentialRepo(bctx, entClient, password.NewBCryptCrypto(), cfgRepo)
	rfpRepo := data.NewRoleFieldPermissionRepo(bctx, entClient)
	menuRepo := data.NewMenuRepo(bctx, entClient)
	apiRepo := data.NewApiRepo(bctx, entClient)

	// 1. PermissionService
	permSvc := NewPermissionService(bctx, permRepo, pgRepo, menuRepo, apiRepo, roleRepo)
	_, err := permSvc.Create(ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Name:   trans.Ptr("Read Posts"),
			Code:   trans.Ptr("post:read"),
			Status: permissionV1.Permission_ON.Enum(),
		},
	})
	require.NoError(t, err)

	pCnt, err := permSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, pCnt.GetCount(), int64(1))

	pList, err := permSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(20))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, pList.GetTotal(), int64(1))
	var permID int64
	for _, item := range pList.GetItems() {
		if item.GetCode() == "post:read" {
			permID = item.GetId()
			break
		}
	}
	require.NotZero(t, permID)

	_, err = permSvc.Get(ctx, &permissionV1.GetPermissionRequest{QueryBy: &permissionV1.GetPermissionRequest_Id{Id: permID}})
	require.NoError(t, err)

	_, err = permSvc.Update(ctx, &permissionV1.UpdatePermissionRequest{
		Id:         permID,
		Data:       &permissionV1.Permission{Name: trans.Ptr("Read Posts v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	// 2. RoleService
	roleSvc := NewRoleService(bctx, roleRepo, tenantRepo, urRepo, userRepo, rfpRepo)
	_, err = roleSvc.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			Name:        trans.Ptr("Author"),
			Code:        trans.Ptr("author"),
			Status:      permissionV1.Role_ON.Enum(),
			Permissions: []int64{permID},
		},
	})
	require.NoError(t, err)

	rList, err := roleSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(20))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, rList.GetTotal(), int64(1))
	var roleID int64
	for _, item := range rList.GetItems() {
		if item.GetCode() == "author" {
			roleID = item.GetId()
			break
		}
	}
	require.NotZero(t, roleID)

	_, err = roleSvc.Get(ctx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Id{Id: roleID}})
	require.NoError(t, err)

	_, err = roleSvc.Update(ctx, &permissionV1.UpdateRoleRequest{
		Id:         roleID,
		Data:       &permissionV1.Role{Name: trans.Ptr("Lead Author")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	// 3. UserService
	userSvc := NewUserService(bctx, userRepo, roleRepo, credRepo, posRepo, ouRepo, tenantRepo, mRepo, nil, nil)
	_, err = userSvc.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("bob_svc"),
			Nickname: trans.Ptr("Bob"),
			Status:   identityV1.User_NORMAL.Enum(),
			RoleIds:  []int64{roleID},
		},
	})
	require.NoError(t, err)

	uList, err := userSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(20))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, uList.GetTotal(), int64(1))
	var uid int64
	for _, item := range uList.GetItems() {
		if item.GetUsername() == "bob_svc" {
			uid = item.GetId()
			break
		}
	}
	require.NotZero(t, uid)

	uGot, err := userSvc.Get(ctx, &identityV1.GetUserRequest{QueryBy: &identityV1.GetUserRequest_Id{Id: uid}})
	require.NoError(t, err)
	require.Equal(t, "bob_svc", uGot.GetUsername())

	uEx, err := userSvc.UserExists(ctx, &identityV1.UserExistsRequest{QueryBy: &identityV1.UserExistsRequest_Username{Username: "bob_svc"}})
	require.NoError(t, err)
	require.True(t, uEx.GetExist())

	_, err = userSvc.Update(ctx, &identityV1.UpdateUserRequest{
		Id:         uid,
		Data:       &identityV1.User{Nickname: trans.Ptr("Bob v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname"}},
	})
	require.NoError(t, err)

	// 4. InternalMessageService
	imrRepo := data.NewInternalMessageRecipientRepo(bctx, entClient)
	imRepo := data.NewInternalMessageRepo(bctx, entClient, imrRepo)
	imcRepo := data.NewInternalMessageCategoryRepo(bctx, entClient)
	imSvc := NewInternalMessageService(bctx, imRepo, imcRepo, imrRepo, userRepo, nil, nil)

	msgID, err := imSvc.SendSystemNotification(ctx, "Welcome", "Hello Bob", []int64{uid})
	require.NoError(t, err)
	require.NotZero(t, msgID)

	mList, err := imSvc.ListMessage(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), mList.GetTotal())

	_, err = imSvc.GetMessage(ctx, &internalMessageV1.GetInternalMessageRequest{QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: msgID}})
	require.NoError(t, err)

	// Note: RevokeMessage / DeleteMessage / userSvc.Delete require operator viewer context.
	_, err = roleSvc.Delete(ctx, &permissionV1.DeleteRoleRequest{QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: roleID}})
	require.NoError(t, err)
	_, err = permSvc.Delete(ctx, &permissionV1.DeletePermissionRequest{QueryBy: &permissionV1.DeletePermissionRequest_Id{Id: permID}})
	require.NoError(t, err)
}
