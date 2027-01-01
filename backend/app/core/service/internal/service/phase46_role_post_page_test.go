package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
	"go-wind-cms/pkg/task"
)

func TestPostAndRoleServices_Phase46Deep(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	// === PostService ===
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	pvRepo := data.NewPostVersionRepo(bctx, entClient)
	rlRepo := data.NewReviewLogRepo(bctx, entClient)
	postSvc := NewPostService(bctx, postRepo, nil, nil, nil, pvRepo, nil, nil, nil, nil, nil, rlRepo, nil)

	// PublishScheduledPostWorker guards
	require.NoError(t, postSvc.PublishScheduledPostWorker("t", nil))
	require.NoError(t, postSvc.PublishScheduledPostWorker("t", &task.PostPublishPayload{PostID: 0}))
	require.NoError(t, postSvc.PublishScheduledPostWorker("t", &task.PostPublishPayload{PostID: 999999}))

	// Draft post skipped
	draft, err := postSvc.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Code:       trans.Ptr("p46-draft"),
			Status:     contentV1.Post_POST_STATUS_DRAFT.Enum(),
			EditorType: contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Draft 46"), Content: trans.Ptr("Body 46")},
			},
		},
	})
	require.NoError(t, err)
	require.NoError(t, postSvc.PublishScheduledPostWorker("t", &task.PostPublishPayload{PostID: draft.GetId()}))

	// Scheduled future post skipped
	futurePost, err := postSvc.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Code:        trans.Ptr("p46-future"),
			Status:      contentV1.Post_POST_STATUS_SCHEDULED.Enum(),
			PublishTime: timestamppb.New(time.Now().Add(2 * time.Hour)),
			EditorType:  contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Future 46"), Content: trans.Ptr("Body")},
			},
		},
	})
	require.NoError(t, err)
	require.NoError(t, postSvc.PublishScheduledPostWorker("t", &task.PostPublishPayload{PostID: futurePost.GetId()}))

	// Scheduled due post -> PUBLISHED
	duePost, err := postSvc.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Code:        trans.Ptr("p46-due"),
			Status:      contentV1.Post_POST_STATUS_SCHEDULED.Enum(),
			PublishTime: timestamppb.New(time.Now().Add(-time.Minute)),
			EditorType:  contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Due 46"), Content: trans.Ptr("Body due")},
			},
		},
	})
	require.NoError(t, err)
	require.NoError(t, postSvc.PublishScheduledPostWorker("t", &task.PostPublishPayload{PostID: duePost.GetId()}))
	afterPub, err := postRepo.Get(ctx, &contentV1.GetPostRequest{QueryBy: &contentV1.GetPostRequest_Id{Id: duePost.GetId()}})
	require.NoError(t, err)
	require.Equal(t, contentV1.Post_POST_STATUS_PUBLISHED, afterPub.GetStatus())

	// RestoreVersion guards & happy path
	_, err = postSvc.RestoreVersion(ctx, nil)
	require.Error(t, err)
	_, err = postSvc.RestoreVersion(ctx, &contentV1.RestorePostVersionRequest{PostId: 999999, VersionId: 1})
	require.Error(t, err)

	postSvc.snapshotPostVersion(ctx, draft.GetId())
	vers, err := postSvc.ListVersions(ctx, &contentV1.ListPostVersionsRequest{PostId: draft.GetId()})
	require.NoError(t, err)
	require.NotEmpty(t, vers.GetItems())
	verID := vers.GetItems()[0].GetId()

	// Wrong postId rejected
	_, err = postSvc.RestoreVersion(ctx, &contentV1.RestorePostVersionRequest{PostId: duePost.GetId(), VersionId: verID})
	require.Error(t, err)

	// Happy path RestoreVersion
	restored, err := postSvc.RestoreVersion(ctx, &contentV1.RestorePostVersionRequest{PostId: draft.GetId(), VersionId: verID})
	require.NoError(t, err)
	require.Equal(t, draft.GetId(), restored.GetId())

	// === RoleService ===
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

	p1, err := entClient.Client().Permission.Create().SetName("R1").SetCode("r1:read").SetStatus("ON").Save(ctx)
	require.NoError(t, err)
	p2, err := entClient.Client().Permission.Create().SetName("R2").SetCode("r2:write").SetStatus("ON").Save(ctx)
	require.NoError(t, err)

	parentRole, err := roleRepo.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			TenantId:    trans.Ptr(int64(1)),
			Name:        trans.Ptr("Parent46"),
			Code:        trans.Ptr("parent46"),
			Status:      permissionV1.Role_ON.Enum(),
			Permissions: []int64{p1.ID},
		},
	})
	require.NoError(t, err)

	childRole, err := roleRepo.Create(ctx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{
			TenantId: trans.Ptr(int64(1)),
			ParentId: parentRole.Id,
			Name:     trans.Ptr("Child46"),
			Code:     trans.Ptr("child46"),
			Status:   permissionV1.Role_ON.Enum(),
		},
	})
	require.NoError(t, err)

	// validateParentBinding
	require.NoError(t, roleSvc.validateParentBinding(ctx, 0, 0, 1, nil))
	require.Error(t, roleSvc.validateParentBinding(ctx, 0, 999999, 1, nil))
	require.Error(t, roleSvc.validateParentBinding(ctx, 0, parentRole.GetId(), 2, nil))
	require.Error(t, roleSvc.validateParentBinding(ctx, 0, parentRole.GetId(), 1, []int64{p1.ID, p2.ID}))
	require.NoError(t, roleSvc.validateParentBinding(ctx, 0, parentRole.GetId(), 1, []int64{p1.ID}))

	// ensureNoRoleCycle
	require.Error(t, roleSvc.ensureNoRoleCycle(ctx, parentRole.GetId(), parentRole.GetId()))
	require.Error(t, roleSvc.ensureNoRoleCycle(ctx, parentRole.GetId(), childRole.GetId()))
	require.NoError(t, roleSvc.ensureNoRoleCycle(ctx, childRole.GetId(), parentRole.GetId()))
	require.NoError(t, roleSvc.ensureNoRoleCycle(ctx, childRole.GetId(), 999999))

	// AssignRolesToUser guards & happy path
	_, err = roleSvc.AssignRolesToUser(ctx, nil)
	require.Error(t, err)
	_, err = roleSvc.AssignRolesToUser(ctx, &permissionV1.AssignRolesToUserRequest{UserId: 1, RoleIds: []int64{parentRole.GetId()}})
	require.Error(t, err)

	u1, err := userRepo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("u46_1"), TenantId: trans.Ptr(int64(1)), Status: identityV1.User_NORMAL.Enum()},
	})
	require.NoError(t, err)
	u2, err := userRepo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("u46_2"), TenantId: trans.Ptr(int64(2)), Status: identityV1.User_NORMAL.Enum()},
	})
	require.NoError(t, err)

	t1Ctx := viewer.WithContext(ctx, appViewer.NewUserViewer(u1.GetId(), 1, 0, "", 0))
	_, err = roleSvc.AssignRolesToUser(t1Ctx, &permissionV1.AssignRolesToUserRequest{
		UserId:  u2.GetId(),
		RoleIds: []int64{parentRole.GetId()},
	})
	require.Error(t, err)

	_, err = roleSvc.AssignRolesToUser(t1Ctx, &permissionV1.AssignRolesToUserRequest{
		UserId:  u1.GetId(),
		RoleIds: []int64{parentRole.GetId()},
	})
	require.NoError(t, err)
	_, err = roleSvc.GetUserRoles(ctx, &permissionV1.GetUserRolesRequest{UserId: u1.GetId()})
	require.NoError(t, err)
}
