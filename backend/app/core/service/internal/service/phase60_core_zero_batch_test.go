package service

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestCoreZeroBatch_Phase60(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. ai_tools_cms.go
	defs := cmsToolDefs()
	require.Len(t, defs, 5)
	chatSvc := &AiChatService{entClient: entClient}
	_, ok, err := chatSvc.execCMSTool(ctx, 0, "unknown_tool", "{}")
	require.Error(t, err)
	require.False(t, ok)
	for _, tc := range []struct {
		name string
		args string
	}{
		{"count_posts_by_status", `{}`},
		{"get_content_overview", `{}`},
		{"query_comments", `{}`},
		{"query_recent_posts", `{"limit":"5","status":"POST_STATUS_PUBLISHED"}`},
		{"query_top_posts", `{"limit":"3"}`},
	} {
		_, _, _ = chatSvc.execCMSTool(ctx, 1, tc.name, tc.args)
	}

	// 2. backup_archive_service.go
	require.NoError(t, guardBackupKey(backupObjectPrefix+"2026-10-01/backup.json.gz"))
	require.Error(t, guardBackupKey("other-project/backup.json.gz"))
	require.Error(t, guardBackupKey(backupObjectPrefix+"../secret"))
	require.Equal(t, "backup.json.gz", backupDisplayName(backupObjectPrefix+"2026-10-01/backup.json.gz"))
	bSvc := NewBackupArchiveService(bctx, nil)
	_, err = bSvc.ListBackups(ctx, &taskV1.ListBackupsRequest{})
	require.Error(t, err)
	_, err = bSvc.DownloadBackup(ctx, &taskV1.DownloadBackupRequest{ObjectKey: backupObjectPrefix + "a.gz"})
	require.Error(t, err)

	// 3. collab_doc_state_service.go
	cdsRepo := data.NewCollabDocStateRepo(bctx, entClient)
	cdsSvc := NewCollabDocStateService(bctx, cdsRepo)
	_, err = cdsSvc.StoreDocState(ctx, &contentV1.StoreCollabDocStateRequest{
		Room:      "post:1:en",
		DocUpdate: []byte{1, 2, 3},
	})
	require.NoError(t, err)
	st, err := cdsSvc.GetDocState(ctx, &contentV1.GetCollabDocStateRequest{Room: "post:1:en"})
	require.NoError(t, err)
	require.Equal(t, []byte{1, 2, 3}, st.GetDocUpdate())
	_, err = cdsSvc.DeleteDocStatesByPrefix(ctx, &contentV1.DeleteCollabDocStatesByPrefixRequest{RoomPrefix: "post:1:"})
	require.NoError(t, err)

	// 4. authentication_mfa.go (miniredis)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	require.NotEmpty(t, mfaChallengeKey("tok"))
	require.NotEmpty(t, mfaEnrollOpKey("op"))
	tok := mfaRandomToken()
	require.NotEmpty(t, tok)
	authSvc := NewAuthenticationService(bctx, nil, nil, nil, nil, nil, nil, rdb, nil, nil, nil)
	chal, err := authSvc.issueMFAChallenge(ctx, &mfaChallengePayload{UserID: 1, Username: "admin"})
	require.NoError(t, err)
	require.NotEmpty(t, chal)
	gotChal, err := authSvc.consumeMFAChallenge(ctx, chal)
	require.NoError(t, err)
	require.Equal(t, int64(1), gotChal.UserID)

	// 5. authentication_branding.go
	tRepo := data.NewTenantRepo(bctx, entClient)
	_, err = tRepo.Create(ctx, &identityV1.Tenant{
		Name:   trans.Ptr("Brand60"),
		Code:   trans.Ptr("brand60"),
		Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)
	authBrandSvc := NewAuthenticationService(bctx, nil, nil, nil, nil, tRepo, nil, rdb, nil, nil, nil)
	brand, err := authBrandSvc.GetTenantBranding(ctx, &authenticationV1.GetTenantBrandingRequest{Code: "brand60"})
	require.NoError(t, err)
	require.Equal(t, "Brand60", brand.GetName())

	// 6. AI Counts & Deletes
	convSvc := NewAiConversationService(bctx, data.NewAiConversationRepo(bctx, entClient))
	_, err = convSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	msgSvc := NewAiMessageService(bctx, data.NewAiMessageRepo(bctx, entClient))
	_, err = msgSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	provSvc := NewAiProviderService(bctx, data.NewAiProviderRepo(bctx, entClient))
	_, err = provSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	usageSvc := NewAiUsageLogService(bctx, data.NewAiUsageLogRepo(bctx, entClient), data.NewAiProviderRepo(bctx, entClient))
	_, err = usageSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = usageSvc.GetUsageSummary(ctx, &emptypb.Empty{})
	require.NoError(t, err)

	// 7. CommentService Count
	cSvc := NewCommentService(bctx, data.NewCommentRepo(bctx, entClient), nil, nil, nil)
	_, err = cSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
}
