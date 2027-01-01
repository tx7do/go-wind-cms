package service

import (
	"context"
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"

	commentV1 "go-wind-cms/api/gen/go/comment/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func newErrEntClient160(t *testing.T) *entCrud.EntClient[*ent.Client] {
	t.Helper()
	dbErr := errors.New("simulated core svc db error 160")
	return newStubEntClient147(
		t,
		func(string, []driver.NamedValue) (driver.Rows, error) { return nil, dbErr },
		func(string, []driver.NamedValue) (driver.Result, error) { return nil, dbErr },
	)
}

func TestCoreServiceErrorPaths_Phase160(t *testing.T) {
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())
	ec := newErrEntClient160(t)
	pg := &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))}

	// RoleService
	rpRepo := data.NewRolePermissionRepo(bctx, ec)
	permRepo := data.NewPermissionRepo(bctx, ec, data.NewPermissionApiRepo(bctx, ec), data.NewPermissionMenuRepo(bctx, ec), rpRepo)
	roleRepo := data.NewRoleRepo(bctx, ec, rpRepo, permRepo, data.NewRoleMetadataRepo(bctx, ec), data.NewUserRoleRepo(bctx, ec))
	uRepo := data.NewUserRepo(
		bctx, ec,
		data.NewUserRoleRepo(bctx, ec),
		data.NewUserOrgUnitRepo(bctx, ec),
		data.NewUserPositionRepo(bctx, ec),
		data.NewMembershipRepo(bctx, ec, data.NewMembershipRoleRepo(bctx, ec), data.NewMembershipPositionRepo(bctx, ec), data.NewMembershipOrgUnitRepo(bctx, ec)),
	)
	rSvc := &RoleService{log: bctx.NewLoggerHelper("role/test"), roleRepo: roleRepo, userRepo: uRepo}
	_, err := rSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = rSvc.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = rSvc.Get(sysCtx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = rSvc.Create(sysCtx, &permissionV1.CreateRoleRequest{Data: &permissionV1.Role{Name: trans.Ptr("r"), Code: trans.Ptr("r")}})
	require.Error(t, err)
	_, err = rSvc.Update(sysCtx, &permissionV1.UpdateRoleRequest{Id: 1, Data: &permissionV1.Role{Name: trans.Ptr("r")}})
	require.Error(t, err)
	_, err = rSvc.Delete(sysCtx, &permissionV1.DeleteRoleRequest{QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = rSvc.ListPermissionIds(sysCtx, &permissionV1.ListPermissionIdsRequest{QueryBy: &permissionV1.ListPermissionIdsRequest_RoleId{RoleId: 1}})
	require.Error(t, err)
	_, err = rSvc.ListPermissionIds(sysCtx, &permissionV1.ListPermissionIdsRequest{QueryBy: &permissionV1.ListPermissionIdsRequest_UserId{UserId: 1}})
	require.Error(t, err)

	// UserService
	uSvc := &UserService{
		log:                bctx.NewLoggerHelper("user/test"),
		userRepo:           uRepo,
		roleRepo:           roleRepo,
		userCredentialRepo: data.NewUserCredentialRepo(bctx, ec, password.NewBCryptCrypto(), data.NewConfigRepo(bctx, ec, nil)),
		positionRepo:       data.NewPositionRepo(bctx, ec),
		orgUnitRepo:        data.NewOrgUnitRepo(bctx, ec),
		tenantRepo:         data.NewTenantRepo(bctx, ec),
	}
	_, err = uSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = uSvc.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = uSvc.Get(sysCtx, &identityV1.GetUserRequest{QueryBy: &identityV1.GetUserRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = uSvc.Create(sysCtx, &identityV1.CreateUserRequest{Data: &identityV1.User{Username: trans.Ptr("u")}})
	require.Error(t, err)
	_, err = uSvc.Update(sysCtx, &identityV1.UpdateUserRequest{Id: 1, Data: &identityV1.User{Username: trans.Ptr("u")}})
	require.Error(t, err)
	_, err = uSvc.Delete(sysCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = uSvc.EditUserPassword(sysCtx, &identityV1.EditUserPasswordRequest{UserId: 1, NewPassword: "pw"})
	require.Error(t, err)

	// PostService & PageService
	postRepo := data.NewPostRepo(bctx, ec, data.NewPostTranslationRepo(bctx, ec), data.NewPostCategoryRepo(bctx, ec), data.NewPostTagRepo(bctx, ec))
	postSvc := &PostService{log: bctx.NewLoggerHelper("post/test"), postRepo: postRepo}
	_, err = postSvc.Create(sysCtx, &contentV1.CreatePostRequest{Data: &contentV1.Post{}})
	require.Error(t, err)
	_, err = postSvc.Update(sysCtx, &contentV1.UpdatePostRequest{Id: 1, Data: &contentV1.Post{}})
	require.Error(t, err)
	_, err = postSvc.Delete(sysCtx, &contentV1.DeletePostRequest{QueryBy: &contentV1.DeletePostRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = postSvc.List(sysCtx, pg)
	require.Error(t, err)

	pageRepo := data.NewPageRepo(bctx, ec, data.NewPageTranslationRepo(bctx, ec), data.NewSectionRepo(bctx, ec, data.NewSectionTranslationRepo(bctx, ec)))
	pageSvc := &PageService{log: bctx.NewLoggerHelper("page/test"), pageRepo: pageRepo}
	_, err = pageSvc.Create(sysCtx, &contentV1.CreatePageRequest{Data: &contentV1.Page{}})
	require.Error(t, err)
	_, err = pageSvc.Update(sysCtx, &contentV1.UpdatePageRequest{Id: 1, Data: &contentV1.Page{}})
	require.Error(t, err)
	_, err = pageSvc.Delete(sysCtx, &contentV1.DeletePageRequest{QueryBy: &contentV1.DeletePageRequest_Id{Id: 1}})
	require.Error(t, err)

	// SocialService
	sSvc := NewSocialService(bctx, data.NewSocialAccountRepo(bctx, ec), data.NewSocialDistributionRepo(bctx, ec), data.NewSocialStatsHistoryRepo(bctx, ec), data.NewMediaAssetRepo(bctx, ec, data.NewMediaVariantRepo(bctx, ec)), data.NewFileRepo(bctx, ec), nil, postRepo, nil, nil, data.NewSocialInboxRepo(bctx, ec))
	_, err = sSvc.ListSocialAccounts(sysCtx, pg)
	require.Error(t, err)
	_, err = sSvc.GetSocialAccount(sysCtx, &socialV1.GetSocialAccountRequest{Id: 1})
	require.Error(t, err)
	_, err = sSvc.DeleteSocialAccount(sysCtx, &socialV1.DeleteSocialAccountRequest{QueryBy: &socialV1.DeleteSocialAccountRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = sSvc.ListSocialDistributions(sysCtx, pg)
	require.Error(t, err)
	_, err = sSvc.GetSocialDistribution(sysCtx, &socialV1.GetSocialDistributionRequest{Id: 1})
	require.Error(t, err)
	_, err = sSvc.DeleteSocialDistribution(sysCtx, &socialV1.DeleteSocialDistributionRequest{QueryBy: &socialV1.DeleteSocialDistributionRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = sSvc.PublishSocialDistribution(sysCtx, &socialV1.PublishSocialDistributionRequest{Id: 1})
	require.Error(t, err)

	// CommentService & MediaAssetService & PermissionService
	cmtSvc := NewCommentService(bctx, data.NewCommentRepo(bctx, ec), nil, nil, nil)
	_, err = cmtSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = cmtSvc.Get(sysCtx, &commentV1.GetCommentRequest{Id: 1})
	require.Error(t, err)
	_, err = cmtSvc.Delete(sysCtx, &commentV1.DeleteCommentRequest{QueryBy: &commentV1.DeleteCommentRequest_Id{Id: 1}})
	require.Error(t, err)

	mSvc := NewMediaAssetService(bctx, data.NewMediaAssetRepo(bctx, ec, data.NewMediaVariantRepo(bctx, ec)), nil, postRepo, pageRepo, nil)
	_, err = mSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = mSvc.Get(sysCtx, &mediaV1.GetMediaAssetRequest{Id: 1})
	require.Error(t, err)
	_, err = mSvc.Delete(sysCtx, &mediaV1.DeleteMediaAssetRequest{QueryBy: &mediaV1.DeleteMediaAssetRequest_Id{Id: 1}})
	require.Error(t, err)

	pmSvc := NewPermissionService(bctx, permRepo, nil, nil, nil, roleRepo)
	_, err = pmSvc.List(sysCtx, pg)
	require.Error(t, err)
	_, err = pmSvc.Get(sysCtx, &permissionV1.GetPermissionRequest{QueryBy: &permissionV1.GetPermissionRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = pmSvc.Delete(sysCtx, &permissionV1.DeletePermissionRequest{QueryBy: &permissionV1.DeletePermissionRequest_Id{Id: 1}})
	require.Error(t, err)
}
