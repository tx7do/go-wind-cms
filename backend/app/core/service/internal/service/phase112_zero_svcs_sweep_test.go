package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	onlineSessionV1 "go-wind-cms/api/gen/go/online_session/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestZeroServicesSweep_Phase112(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())
	uCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(77, 0, 0, "", identityV1.DataScope_ALL))

	// 1. OnlineSessionService
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	auth := data.NewAuthenticator(bctx, &authenticationV1.AuthenticatorOption{
		Admin: &authenticationV1.AuthenticatorOption_Auth{
			Key:    "test-secret-key-112",
			Method: "HS256",
		},
		App: &authenticationV1.AuthenticatorOption_Auth{
			Key:    "test-secret-key-112-app",
			Method: "HS256",
		},
	}, data.NewUserTokenCache(bctx, rdb))
	require.NotNil(t, auth)
	osSvc := NewOnlineSessionService(bctx, auth)

	// entriesToProto pure helper
	entries := []data.SessionEntry{
		{Jti: "j1", UserId: 1, ClientType: authenticationV1.ClientType_admin, Meta: &data.SessionMeta{Username: "alice", Ip: "1.2.3.4", LoginAt: time.Now().Unix()}},
		{Jti: "j2", UserId: 2, ClientType: authenticationV1.ClientType_admin, Meta: &data.SessionMeta{Username: "bob", Ip: "5.6.7.8", LoginAt: 0}},
		{Jti: "j3", UserId: 3, Meta: nil},
	}
	res := entriesToProto(entries, "", "j1")
	require.Len(t, res, 2)
	require.Len(t, entriesToProto(entries, "alice", ""), 1)

	_, err := osSvc.ForceLogout(sysCtx, &onlineSessionV1.ForceLogoutSessionRequest{})
	require.Error(t, err)
	_, err = osSvc.ListMy(uCtx, &onlineSessionV1.ListMyOnlineSessionRequest{})
	require.Error(t, err)
	_, err = osSvc.RevokeMy(uCtx, &onlineSessionV1.RevokeMyOnlineSessionRequest{})
	require.Error(t, err)

	_, err = osSvc.List(sysCtx, &onlineSessionV1.ListOnlineSessionRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = osSvc.ListMy(uCtx, &onlineSessionV1.ListMyOnlineSessionRequest{UserId: trans.Ptr(int64(77))})
	require.NoError(t, err)
	_, err = osSvc.ForceLogout(sysCtx, &onlineSessionV1.ForceLogoutSessionRequest{UserId: trans.Ptr(int64(77)), Jti: trans.Ptr("j1"), ClientType: authenticationV1.ClientType_admin.Enum()})
	require.NoError(t, err)
	_, err = osSvc.RevokeMy(uCtx, &onlineSessionV1.RevokeMyOnlineSessionRequest{UserId: trans.Ptr(int64(77)), Jti: trans.Ptr("j1"), ClientType: authenticationV1.ClientType_admin.Enum()})
	require.NoError(t, err)

	// 2. PolicyEvaluationLogService
	pelRepo := data.NewPolicyEvaluationLogRepo(bctx, entClient)
	pelSvc := NewPolicyEvaluationLogService(bctx, pelRepo)
	_, err = pelSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = pelSvc.ResolvePermissionPolicyByRoute(sysCtx, nil)
	require.Error(t, err)
	_, err = pelSvc.Create(sysCtx, &permissionV1.CreatePolicyEvaluationLogRequest{
		Data: &permissionV1.PolicyEvaluationLog{
			UserId:   trans.Ptr(int64(1)),
			Result:   trans.Ptr(true),
			PolicyId: trans.Ptr(int64(1)),
		},
	})
	require.NoError(t, err)
	pelList, err := pelSvc.List(sysCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.NotEmpty(t, pelList.GetItems())
	_, err = pelSvc.Get(sysCtx, &permissionV1.GetPolicyEvaluationLogRequest{QueryBy: &permissionV1.GetPolicyEvaluationLogRequest_Id{Id: pelList.GetItems()[0].GetId()}})
	require.NoError(t, err)
	_, err = pelSvc.ResolvePermissionPolicyByRoute(sysCtx, &permissionV1.ResolvePermissionPolicyByRouteRequest{
		RoleCode: "admin",
		Path:     "/admin/v1/users",
		Method:   "GET",
	})
	require.NoError(t, err)

	// 3. NotificationPreferenceService
	prefRepo := data.NewNotificationPreferenceRepo(bctx, entClient)
	catRepo := data.NewInternalMessageCategoryRepo(bctx, entClient)
	prefSvc := NewNotificationPreferenceService(bctx, prefRepo, catRepo)

	_, err = prefSvc.GetMyNotificationPreference(context.Background(), nil)
	require.Error(t, err)
	_, err = prefSvc.UpdateMyNotificationPreference(context.Background(), nil)
	require.Error(t, err)
	_, err = prefSvc.UpdateMyNotificationPreference(uCtx, nil)
	require.Error(t, err)
	require.Error(t, validateQuietWindow(true, 100, 100))
	require.Error(t, validateQuietWindow(false, -1, 10))
	require.Error(t, validateQuietWindow(false, 0, 2000))
	require.NoError(t, validateQuietWindow(true, 1320, 480))

	defPref, err := prefSvc.GetMyNotificationPreference(uCtx, nil)
	require.NoError(t, err)
	require.Equal(t, int32(defaultQuietStartMinute), defPref.GetQuietStartMinute())

	updPref, err := prefSvc.UpdateMyNotificationPreference(uCtx, &notifyV1.UpdateNotificationPreferenceRequest{
		QuietEnabled:     trans.Ptr(true),
		QuietStartMinute: trans.Ptr(int32(1320)),
		QuietEndMinute:   trans.Ptr(int32(480)),
	})
	require.NoError(t, err)
	require.True(t, updPref.GetQuietEnabled())

	_, err = prefSvc.ListMyNotificationCategories(uCtx, nil)
	require.NoError(t, err)

	// 4. MediaAssetService
	variantRepo := data.NewMediaVariantRepo(bctx, entClient)
	maRepo := data.NewMediaAssetRepo(bctx, entClient, variantRepo)
	refRepo := data.NewContentReferenceRepo(bctx, entClient)
	ptRepo := data.NewPostTranslationRepo(bctx, entClient)
	pcRepo := data.NewPostCategoryRepo(bctx, entClient)
	ptgRepo := data.NewPostTagRepo(bctx, entClient)
	postRepo := data.NewPostRepo(bctx, entClient, ptRepo, pcRepo, ptgRepo)
	pgTrRepo := data.NewPageTranslationRepo(bctx, entClient)
	secTrRepo := data.NewSectionTranslationRepo(bctx, entClient)
	secRepo := data.NewSectionRepo(bctx, entClient, secTrRepo)
	pageRepo := data.NewPageRepo(bctx, entClient, pgTrRepo, secRepo)
	maSvc := NewMediaAssetService(bctx, maRepo, refRepo, postRepo, pageRepo, nil)

	_, err = maSvc.ListMediaAssetReferences(sysCtx, nil)
	require.Error(t, err)
	_, err = maSvc.FindByHash(sysCtx, nil)
	require.Error(t, err)
	_, err = maSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = maSvc.Update(sysCtx, nil)
	require.Error(t, err)
	_, err = maSvc.Create(sysCtx, &mediaV1.CreateMediaAssetRequest{
		Data: &mediaV1.MediaAsset{StoragePath: trans.Ptr("backups/secret.tar.gz")},
	})
	require.Error(t, err)

	ma, err := maSvc.Create(sysCtx, &mediaV1.CreateMediaAssetRequest{
		Data: &mediaV1.MediaAsset{
			Filename:    trans.Ptr("pic.png"),
			FileHash:    trans.Ptr("h-112"),
			StoragePath: trans.Ptr("images/pic.png"),
			Type:        mediaV1.MediaAsset_ASSET_TYPE_IMAGE.Enum(),
		},
	})
	require.NoError(t, err)
	_, err = maSvc.FindByHash(sysCtx, &mediaV1.FindMediaAssetByHashRequest{FileHash: trans.Ptr("h-112")})
	require.NoError(t, err)
	_, err = maSvc.ListDuplicatedMediaAssets(sysCtx, &mediaV1.ListDuplicatedMediaAssetsRequest{Limit: trans.Ptr(uint32(10))})
	require.NoError(t, err)

	post, err := postRepo.Create(sysCtx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Status: contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Post Ref")},
			},
		},
	})
	require.NoError(t, err)
	page, err := pageRepo.Create(sysCtx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Status: contentV1.Page_PAGE_STATUS_PUBLISHED.Enum(),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Page Ref")},
			},
		},
	})
	require.NoError(t, err)
	_, err = refRepo.ReplaceSourceReferences(sysCtx, "post", post.GetId(), []data.RefTarget{
		{TargetType: "media_asset", TargetID: ma.GetId(), Field: "cover"},
	})
	require.NoError(t, err)
	_, err = refRepo.ReplaceSourceReferences(sysCtx, "page", page.GetId(), []data.RefTarget{
		{TargetType: "media_asset", TargetID: ma.GetId(), Field: "cover"},
	})
	require.NoError(t, err)

	refs, err := maSvc.ListMediaAssetReferences(sysCtx, &mediaV1.ListMediaAssetReferencesRequest{MediaAssetId: ma.GetId()})
	require.NoError(t, err)
	require.Len(t, refs.GetItems(), 2)
	require.Equal(t, "", firstNonEmptyContentTitle("other"))

	_, err = maSvc.Update(sysCtx, &mediaV1.UpdateMediaAssetRequest{Id: ma.GetId(), Data: &mediaV1.MediaAsset{Title: trans.Ptr("Pic")}})
	require.NoError(t, err)
	_, err = maSvc.Delete(sysCtx, &mediaV1.DeleteMediaAssetRequest{QueryBy: &mediaV1.DeleteMediaAssetRequest_Id{Id: ma.GetId()}})
	require.NoError(t, err)
}
