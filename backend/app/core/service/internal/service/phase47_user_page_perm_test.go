package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestUserPagePermissionServices_Phase47Deep(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	// === UserService ===
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uouRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	mRepo := data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), rpRepo)
	roleRepo := data.NewRoleRepo(bctx, entClient, rpRepo, permRepo, data.NewRoleMetadataRepo(bctx, entClient), urRepo)
	tenantRepo := data.NewTenantRepo(bctx, entClient)
	cfgRepo := data.NewConfigRepoForTest(entClient)
	credRepo := data.NewUserCredentialRepo(bctx, entClient, password.NewBCryptCrypto(), cfgRepo)

	userSvc := NewUserService(bctx, userRepo, roleRepo, credRepo, nil, nil, tenantRepo, mRepo, nil, nil)

	// queryUserIDsByRelationIDs empty & both modes
	ids, err := userSvc.queryUserIDsByRelationIDs(ctx, nil, nil, nil)
	require.NoError(t, err)
	require.Nil(t, ids)

	ids, err = userSvc.queryUserIDsByRelationIDsUserTenantRelationOneToOne(ctx, nil, nil, nil)
	require.NoError(t, err)
	require.Nil(t, ids)

	ids, err = userSvc.queryUserIDsByRelationIDsUserTenantRelationOneToMany(ctx, nil, nil, nil)
	require.NoError(t, err)
	require.Nil(t, ids)

	// Seed admin47 and normal user47
	u1, err := userSvc.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("admin47"),
			TenantId: trans.Ptr(int64(0)),
			Status:   identityV1.User_NORMAL.Enum(),
		},
		Password: trans.Ptr("InitAdmin123!"),
	})
	require.NoError(t, err)
	u2, err := userSvc.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("user47"),
			TenantId: trans.Ptr(int64(1)),
			Status:   identityV1.User_NORMAL.Enum(),
		},
		Password: trans.Ptr("InitUser123!"),
	})
	require.NoError(t, err)

	// Update guards & password reset
	_, err = userSvc.Update(ctx, nil)
	require.Error(t, err)
	_, err = userSvc.Update(ctx, &identityV1.UpdateUserRequest{
		Id:         u2.GetId(),
		Data:       &identityV1.User{Nickname: trans.Ptr("Updated47")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname"}},
		Password:   trans.Ptr("NewStr0ng!47"),
	})
	require.NoError(t, err)

	// queryUserIDsByRelationIDs with non-existent role id -> empty intersection
	ids, err = userSvc.queryUserIDsByRelationIDs(ctx, []int64{999999}, nil, nil)
	require.NoError(t, err)
	require.Empty(t, ids)
	ids, err = userSvc.queryUserIDsByRelationIDsUserTenantRelationOneToMany(ctx, []int64{999999}, nil, nil)
	require.NoError(t, err)
	require.Empty(t, ids)

	// Delete guards: no operator, default admin (id=1), self delete, happy path
	_, err = userSvc.Delete(ctx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: u2.GetId()}})
	require.Error(t, err)

	opCtx1 := viewer.WithContext(ctx, appViewer.NewUserViewer(u1.GetId(), 0, 0, "", 0))
	_, err = userSvc.Delete(opCtx1, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: u1.GetId()}})
	require.Error(t, err)

	opCtx2 := viewer.WithContext(ctx, appViewer.NewUserViewer(u2.GetId(), 1, 0, "", 0))
	_, err = userSvc.Delete(opCtx2, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: u2.GetId()}})
	require.Error(t, err)

	_, err = userSvc.Delete(opCtx1, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: u2.GetId()}})
	require.NoError(t, err)

	// === PageService ===
	pageRepo := data.NewPageRepo(bctx, entClient, data.NewPageTranslationRepo(bctx, entClient), data.NewSectionRepo(bctx, entClient, data.NewSectionTranslationRepo(bctx, entClient)))
	pageVerRepo := data.NewPageVersionRepo(bctx, entClient)
	rlRepo := data.NewReviewLogRepo(bctx, entClient)
	pageSvc := NewPageService(bctx, pageRepo, nil, pageVerRepo, nil, nil, nil, nil, nil, rlRepo, nil)

	pg, err := pageSvc.Create(ctx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Slug:   trans.Ptr("page-47"),
			Status: contentV1.Page_PAGE_STATUS_DRAFT.Enum(),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Page 47")},
			},
		},
	})
	require.NoError(t, err)

	// RestoreVersion guards & happy path
	_, err = pageSvc.RestoreVersion(ctx, nil)
	require.Error(t, err)
	_, err = pageSvc.RestoreVersion(ctx, &contentV1.RestorePageVersionRequest{PageId: 999999, VersionId: 1})
	require.Error(t, err)

	pageSvc.snapshotPageVersion(ctx, pg.GetId())
	pvers, err := pageSvc.ListVersions(ctx, &contentV1.ListPageVersionsRequest{PageId: pg.GetId()})
	require.NoError(t, err)
	require.NotEmpty(t, pvers.GetItems())

	restoredPg, err := pageSvc.RestoreVersion(ctx, &contentV1.RestorePageVersionRequest{
		PageId:    pg.GetId(),
		VersionId: pvers.GetItems()[0].GetId(),
	})
	require.NoError(t, err)
	require.Equal(t, pg.GetId(), restoredPg.GetId())

	// === PermissionService ===
	permSvc := NewPermissionService(bctx, permRepo, nil, nil, nil, nil)
	_, err = permSvc.ListPermissionResources(ctx, &permissionV1.ListPermissionResourcesRequest{})
	require.Error(t, err)

	_, err = permSvc.Create(ctx, nil)
	require.Error(t, err)
	_, err = permSvc.Update(ctx, nil)
	require.Error(t, err)
	_, err = permSvc.Delete(ctx, nil)
	require.Error(t, err)

	_, err = permSvc.Create(ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Name:   trans.Ptr("Perm 47"),
			Code:   trans.Ptr("biz:p47:read"),
			Status: permissionV1.Permission_ON.Enum(),
		},
	})
	require.NoError(t, err)
	pEnt, err := entClient.Client().Permission.Query().First(ctx)
	require.NoError(t, err)

	_, err = permSvc.Update(ctx, &permissionV1.UpdatePermissionRequest{
		Id:         pEnt.ID,
		Data:       &permissionV1.Permission{Name: trans.Ptr("Perm 47 v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = permSvc.ListPermissionResources(ctx, &permissionV1.ListPermissionResourcesRequest{
		PermissionIds: []int64{pEnt.ID},
		ResourceTypes: []permissionV1.ListPermissionResourcesRequest_ResourceType{
			permissionV1.ListPermissionResourcesRequest_API,
		},
	})
	require.NoError(t, err)

	_, err = permSvc.Delete(ctx, &permissionV1.DeletePermissionRequest{
		QueryBy: &permissionV1.DeletePermissionRequest_Id{Id: pEnt.ID},
	})
	require.NoError(t, err)
}
