package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestPagePostNotifyAndRolePerms_Phase150(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	u, err := entClient.Client().User.Create().SetUsername("author150").Save(sysCtx)
	require.NoError(t, err)

	imrRepo := data.NewInternalMessageRecipientRepo(bctx, entClient)
	imRepo := data.NewInternalMessageRepo(bctx, entClient, imrRepo)
	imcRepo := data.NewInternalMessageCategoryRepo(bctx, entClient)
	uRepo := data.NewUserRepo(
		bctx, entClient,
		data.NewUserRoleRepo(bctx, entClient),
		data.NewUserOrgUnitRepo(bctx, entClient),
		data.NewUserPositionRepo(bctx, entClient),
		data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient)),
	)
	imSvc := NewInternalMessageService(bctx, imRepo, imcRepo, imrRepo, uRepo, nil, nil)
	nSvc := &NotificationService{log: bctx.NewLoggerHelper("notify/test")}

	// PageService.notifyPageReviewResult & dispatchNotificationFanout & pageFanoutCopy
	pageRepo := data.NewPageRepo(bctx, entClient, data.NewPageTranslationRepo(bctx, entClient), nil)
	pageSvc := &PageService{
		log:             bctx.NewLoggerHelper("page/test"),
		pageRepo:        pageRepo,
		notifySvc:       imSvc,
		notificationSvc: nSvc,
	}
	pg := &contentV1.Page{
		Id:           trans.Ptr(int64(1)),
		AuthorId:     trans.Ptr(u.ID),
		Translations: []*contentV1.PageTranslation{{Title: trans.Ptr("About Us")}},
	}
	pageSvc.notifyPageReviewResult(sysCtx, pg, true, "")
	pageSvc.notifyPageReviewResult(sysCtx, pg, false, "needs edits")
	pageSvc.notifyPageReviewResult(sysCtx, &contentV1.Page{}, true, "")
	pageSvc.dispatchNotificationFanout(sysCtx, notifyV1.EventType_PAGE_PUBLISHED, 99999, "t", "c")
	pgTitle, pgContent := pageFanoutCopy(pg, "published")
	require.NotEmpty(t, pgTitle)
	require.NotEmpty(t, pgContent)

	// PostService.notifyReviewResult & dispatchNotificationFanout & postFanoutCopy
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), nil, nil)
	postSvc := &PostService{
		log:                bctx.NewLoggerHelper("post/test"),
		postRepo:           postRepo,
		internalMessageSvc: imSvc,
		notificationSvc:    nSvc,
	}
	pst := &contentV1.Post{
		Id:           trans.Ptr(int64(1)),
		AuthorId:     trans.Ptr(u.ID),
		Translations: []*contentV1.PostTranslation{{Title: trans.Ptr("Hello Post")}},
	}
	postSvc.notifyReviewResult(sysCtx, pst, true, "")
	postSvc.notifyReviewResult(sysCtx, pst, false, "policy")
	postSvc.notifyReviewResult(sysCtx, &contentV1.Post{}, true, "")
	postSvc.dispatchNotificationFanout(sysCtx, notifyV1.EventType_POST_PUBLISHED, 99999, "t", "c")
	ptTitle, ptContent := postFanoutCopy(&contentV1.Post{}, "published")
	require.NotEmpty(t, ptTitle)
	require.NotEmpty(t, ptContent)

	// RoleService.ListPermissionIds (all 6 branches)
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), rpRepo)
	roleRepo := data.NewRoleRepo(bctx, entClient, rpRepo, permRepo, data.NewRoleMetadataRepo(bctx, entClient), data.NewUserRoleRepo(bctx, entClient))
	rSvc := &RoleService{
		log:      bctx.NewLoggerHelper("role/test"),
		roleRepo: roleRepo,
		userRepo: uRepo,
	}
	require.NoError(t, permRepo.Create(sysCtx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{Name: trans.Ptr("P150"), Code: trans.Ptr("p:150"), Status: permissionV1.Permission_ON.Enum()},
	}))
	pList, err := permRepo.List(sysCtx, nil, nil)
	if err != nil {
		pList = nil
	}
	_ = pList
	role, err := roleRepo.Create(sysCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{Name: trans.Ptr("R150"), Code: trans.Ptr("r:150"), Status: permissionV1.Role_ON.Enum()},
	})
	require.NoError(t, err)

	_, err = rSvc.ListPermissionIds(sysCtx, nil)
	require.Error(t, err)
	_, err = rSvc.ListPermissionIds(sysCtx, &permissionV1.ListPermissionIdsRequest{QueryBy: &permissionV1.ListPermissionIdsRequest_RoleId{RoleId: role.GetId()}})
	require.NoError(t, err)
	tCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(1, 5, 0, "", identityV1.DataScope_ALL))
	_, err = rSvc.ListPermissionIds(tCtx, &permissionV1.ListPermissionIdsRequest{QueryBy: &permissionV1.ListPermissionIdsRequest_RoleCode{RoleCode: "r:150"}})
	require.NoError(t, err)
	_, err = rSvc.ListPermissionIds(sysCtx, &permissionV1.ListPermissionIdsRequest{QueryBy: &permissionV1.ListPermissionIdsRequest_UserId{UserId: u.ID}})
	require.NoError(t, err)
	_, err = rSvc.ListPermissionIds(sysCtx, &permissionV1.ListPermissionIdsRequest{RoleIds: []int64{role.GetId()}})
	require.NoError(t, err)
	_, err = rSvc.ListPermissionIds(tCtx, &permissionV1.ListPermissionIdsRequest{RoleCodes: []string{"r:150"}})
	require.NoError(t, err)
}
