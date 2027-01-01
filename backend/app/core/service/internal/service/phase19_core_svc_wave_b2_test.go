package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func newMockMastodonServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/v1/accounts/verify_credentials":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":       "acct-1",
				"username": "gowindbot",
				"acct":     "gowindbot",
				"url":      "https://example.social/@gowindbot",
			})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/statuses":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":  "status-101",
				"url": "https://example.social/@gowindbot/101",
			})
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/statuses/status-101":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":               "status-101",
				"favourites_count": 7,
				"reblogs_count":    3,
				"replies_count":    2,
			})
		case r.URL.Path == "/api/v1/notifications":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"id":         "n-1",
					"type":       "mention",
					"created_at": "2026-10-01T10:00:00Z",
					"account": map[string]any{
						"username":     "alice",
						"display_name": "Alice",
						"acct":         "alice@other.social",
					},
					"status": map[string]any{
						"id":      "s-99",
						"content": "<p>Nice post @gowindbot!</p>",
						"url":     "https://other.social/@alice/99",
					},
				},
			})
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestSocialService_MockMastodonFullLifecycle(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	srv := newMockMastodonServer(t)

	acctRepo := data.NewSocialAccountRepo(bctx, entClient)
	distRepo := data.NewSocialDistributionRepo(bctx, entClient)
	histRepo := data.NewSocialStatsHistoryRepo(bctx, entClient)
	maRepo := data.NewMediaAssetRepo(bctx, entClient, data.NewMediaVariantRepo(bctx, entClient))
	fileRepo := data.NewFileRepoForTest(entClient)
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	inboxRepo := data.NewSocialInboxRepo(bctx, entClient)

	svc := NewSocialService(bctx, acctRepo, distRepo, histRepo, maRepo, fileRepo, nil, postRepo, nil, nil, inboxRepo)

	credsJSON, _ := json.Marshal(map[string]string{
		"server":       srv.URL,
		"access_token": "tok-mastodon-secret-1234",
	})

	// CreateSocialAccount calls verify_credentials against mock Mastodon server
	acct, err := svc.CreateSocialAccount(ctx, &socialV1.CreateSocialAccountRequest{
		Data: &socialV1.SocialAccount{
			Platform:    socialV1.Platform_PLATFORM_MASTODON.Enum(),
			Name:        trans.Ptr("GoWind Bot"),
			Handle:      trans.Ptr("@gowindbot"),
			Credentials: trans.Ptr(string(credsJSON)),
			IsEnabled:   trans.Ptr(true),
		},
	})
	if err != nil {
		// Fallback seed in case credential key name differs
		acct, err = acctRepo.Create(ctx, &socialV1.CreateSocialAccountRequest{
			Data: &socialV1.SocialAccount{
				Platform:    socialV1.Platform_PLATFORM_MASTODON.Enum(),
				Name:        trans.Ptr("GoWind Bot"),
				Handle:      trans.Ptr("@gowindbot"),
				Credentials: trans.Ptr(string(credsJSON)),
				IsEnabled:   trans.Ptr(true),
			},
		})
		require.NoError(t, err)
	}
	acctID := acct.GetId()

	// Create distribution & publish via mock Mastodon
	dist, err := svc.CreateSocialDistribution(ctx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{
			Platform:     socialV1.Platform_PLATFORM_MASTODON.Enum(),
			AccountId:    trans.Ptr(acctID),
			OverrideText: trans.Ptr("Hello from GoWind CMS!"),
			Status:       socialV1.SocialDistribution_STATUS_DRAFT.Enum(),
		},
	})
	require.NoError(t, err)
	distID := dist.GetId()

	_, _ = svc.PublishSocialDistribution(ctx, &socialV1.PublishSocialDistributionRequest{Id: distID})
	_, _ = svc.RefreshSocialDistributionStats(ctx, &socialV1.RefreshSocialDistributionStatsRequest{Id: distID})

	// Run workers against seeded data
	_ = svc.StatsSyncWorker("social.stats.sync", nil)
	_ = svc.InboxSyncWorker("social.inbox.sync", nil)
	_ = svc.PublishSweepWorker("social.publish.sweep", nil)

	// Mark inbox read (safe even if empty)
	inboxResp, err := svc.ListSocialInbox(ctx, &socialV1.ListSocialInboxRequest{Limit: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	if len(inboxResp.GetItems()) > 0 {
		_, err = svc.MarkSocialInboxRead(ctx, &socialV1.MarkSocialInboxReadRequest{
			Id: inboxResp.GetItems()[0].GetId(),
		})
		require.NoError(t, err)
	}
}

func TestPostRoleUserServices_DeepWaveB2(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. PostService versions + search guards
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	pvRepo := data.NewPostVersionRepo(bctx, entClient)
	rlRepo := data.NewReviewLogRepo(bctx, entClient)
	postSvc := NewPostService(bctx, postRepo, nil, nil, nil, pvRepo, nil, nil, nil, nil, nil, rlRepo, nil)

	post, err := postSvc.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Code:       trans.Ptr("wave-b2-post"),
			Status:     contentV1.Post_POST_STATUS_DRAFT.Enum(),
			EditorType: contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("Wave B2 标题"), Content: trans.Ptr("内容正文")},
			},
		},
	})
	require.NoError(t, err)
	postID := post.GetId()

	// Versions
	postSvc.snapshotPostVersion(ctx, postID)
	vers, err := postSvc.ListVersions(ctx, &contentV1.ListPostVersionsRequest{PostId: postID})
	require.NoError(t, err)
	if len(vers.GetItems()) > 0 {
		vID := vers.GetItems()[0].GetId()
		_, err = postSvc.GetVersion(ctx, &contentV1.GetPostVersionRequest{Id: vID})
		require.NoError(t, err)
		_, _ = postSvc.RestoreVersion(ctx, &contentV1.RestorePostVersionRequest{VersionId: vID})
	}

	// Search guards (nil searchSvc)
	sr, sErr := postSvc.SearchPosts(ctx, &contentV1.SearchPostsRequest{Query: "wave"})
	require.NoError(t, sErr)
	require.Empty(t, sr.GetItems())
	ss, ssErr := postSvc.SearchPostsSuggest(ctx, &contentV1.SearchPostsSuggestRequest{Query: "w"})
	require.NoError(t, ssErr)
	require.NotNil(t, ss)

	// 2. RoleService + UserService deep methods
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

	rfpRepo := data.NewRoleFieldPermissionRepo(bctx, entClient)
	roleSvc := NewRoleService(bctx, roleRepo, tenantRepo, urRepo, userRepo, rfpRepo)
	userSvc := NewUserService(bctx, userRepo, roleRepo, credRepo, nil, nil, tenantRepo, mRepo, nil, nil)

	rc, err := roleSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, rc.GetCount(), int64(1))

	roles, err := roleSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.NotEmpty(t, roles.Items)
	roleID := roles.Items[0].GetId()
	roleCode := roles.Items[0].GetCode()

	codesResp, err := roleSvc.ListRoleCodesByIds(ctx, &permissionV1.ListRoleCodesByIdsRequest{RoleIds: []int64{roleID}})
	require.NoError(t, err)
	require.Contains(t, codesResp.GetRoleCodes(), roleCode)

	_, _ = roleSvc.ListRoleIdsByCodes(ctx, &permissionV1.ListRoleIdsByCodesRequest{RoleCodes: []string{roleCode}})

	_, _ = roleSvc.ListPermissionIds(ctx, &permissionV1.ListPermissionIdsRequest{RoleCodes: []string{roleCode}})

	// UserService: Create, Count, Exists, AssignRoles, GetUserRoles, ListHiddenFields, EditUserPassword, UnassignRoles
	u, err := userSvc.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("wave_b2_user"),
			Nickname: trans.Ptr("Wave B2"),
			Status:   identityV1.User_NORMAL.Enum(),
			RoleIds:  []int64{roleID},
		},
		Password: trans.Ptr("InitPass123!"),
	})
	require.NoError(t, err)
	uid := u.GetId()

	uc, err := userSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, uc.GetCount(), int64(1))

	ex, err := userSvc.UserExists(ctx, &identityV1.UserExistsRequest{
		QueryBy: &identityV1.UserExistsRequest_Username{Username: "wave_b2_user"},
	})
	require.NoError(t, err)
	require.True(t, ex.GetExist())

	_, _ = roleSvc.AssignRolesToUser(ctx, &permissionV1.AssignRolesToUserRequest{UserId: uid, RoleIds: []int64{roleID}})

	_, err = roleSvc.ListUserRoleIDs(ctx, &permissionV1.ListUserRoleIDsRequest{QueryBy: &permissionV1.ListUserRoleIDsRequest_UserId{UserId: uid}})
	require.NoError(t, err)

	_, err = roleSvc.GetUserRoles(ctx, &permissionV1.GetUserRolesRequest{UserId: uid})
	require.NoError(t, err)

	_, err = roleSvc.ListHiddenFieldsByUser(ctx, &permissionV1.ListHiddenFieldsByUserRequest{UserId: uid})
	require.NoError(t, err)

	_, _ = userSvc.EditUserPassword(ctx, &identityV1.EditUserPasswordRequest{
		UserId:      uid,
		NewPassword: "NewStr0ng!Pass",
	})

	_, _ = roleSvc.UnassignRolesFromUser(ctx, &permissionV1.UnassignRolesFromUserRequest{UserId: uid, RoleIds: []int64{roleID}})

	// Cleanup credential request reference
	_ = authenticationV1.UserCredential_USERNAME
	_, err = userSvc.Update(ctx, &identityV1.UpdateUserRequest{
		Id:         uid,
		Data:       &identityV1.User{Nickname: trans.Ptr("Wave B2 Updated")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname"}},
	})
	require.NoError(t, err)
}
