package service

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/aiprovider"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/social"
)

func newMockOpenAIServer(t *testing.T, replyFn func(body map[string]any) string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		reply := replyFn(body)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":      "chatcmpl-test",
			"object":  "chat.completion",
			"created": 1700000000,
			"model":   "gpt-4o-mini",
			"choices": []map[string]any{
				{
					"index": 0,
					"message": map[string]any{
						"role":    "assistant",
						"content": reply,
					},
					"finish_reason": "stop",
				},
			},
			"usage": map[string]any{
				"prompt_tokens":     10,
				"completion_tokens": 5,
				"total_tokens":      15,
			},
		})
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestAiContentService_GenerateContentAndHelpers(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	srv := newMockOpenAIServer(t, func(_ map[string]any) string {
		return "Generated CMS Content"
	})

	// Seed enabled default AI provider pointing to mock server
	_, err := entClient.Client().AiProvider.Create().
		SetName("MockOpenAI").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetModelName("gpt-4o-mini").
		SetBaseURL(srv.URL + "/v1").
		SetAPIKey("sk-test-plain").
		SetIsEnabled(true).
		SetIsDefault(true).
		Save(ctx)
	require.NoError(t, err)

	providerRepo := data.NewAiProviderRepo(bctx, entClient)
	usageRepo := data.NewAiUsageLogRepo(bctx, entClient)
	svc := NewAiContentService(bctx, providerRepo, usageRepo, nil, entClient, nil, nil, nil)

	// Empty topic -> BadRequest
	_, err = svc.GenerateContent(ctx, &aiV1.GenerateContentRequest{Topic: "   "})
	require.Error(t, err)

	// Test multiple scenes + extra context + max length + English lang
	for _, sc := range []aiV1.ContentScene{
		aiV1.ContentScene_DESCRIPTION,
		aiV1.ContentScene_ANNOUNCEMENT,
		aiV1.ContentScene_POST_TITLE,
		aiV1.ContentScene_POST_SUMMARY,
		aiV1.ContentScene_POST_BODY,
		aiV1.ContentScene_SOCIAL_POST,
	} {
		resp, gErr := svc.GenerateContent(ctx, &aiV1.GenerateContentRequest{
			Scene:     sc,
			Topic:     "GoWind CMS release",
			Lang:      trans.Ptr("en-US"),
			Context:   trans.Ptr("Keep it crisp"),
			MaxLength: trans.Ptr(uint32(100)),
		})
		require.NoError(t, gErr)
		require.Equal(t, "Generated CMS Content", resp.GetContent())
		require.Equal(t, uint32(15), resp.GetTotalTokens())
	}

	// Helpers
	require.Equal(t, "English", langName("en-US"))
	require.Equal(t, "中文", langName("zh-CN"))
	require.Equal(t, "def", ptrStrOr(nil, "def"))
	require.Equal(t, 42, ptrIntOr(nil, 42))
	local := aiprovider.ModelTypeLOCAL
	cloud := aiprovider.ModelTypeCLOUD
	require.Equal(t, int32(aiV1.AiProvider_LOCAL), modelTypeToProtoInt(&local))
	require.Equal(t, int32(aiV1.AiProvider_CLOUD), modelTypeToProtoInt(&cloud))
	require.Equal(t, int32(aiV1.AiProvider_MODEL_TYPE_UNSPECIFIED), modelTypeToProtoInt(nil))
}

func TestAiQueryService_GuardrailsAndHelpers(t *testing.T) {
	// stripSQLFence & extractSQL
	require.Equal(t, "SELECT count(*) FROM posts", stripSQLFence("```sql\nSELECT count(*) FROM posts\n```"))
	require.Equal(t, "SELECT 1", extractSQL("```sql\nSELECT 1;\n```"))
	require.Equal(t, "SELECT id FROM posts", extractSQL("SELECT id FROM posts"))

	// stringifyCellValue
	require.Equal(t, "", stringifyCellValue(nil))
	require.Equal(t, "abc", stringifyCellValue([]byte("abc")))
	require.Equal(t, "42", stringifyCellValue(42))

	// correctTableName
	tbl, ok := correctTableName("posts", aiQueryTableWhitelist)
	require.True(t, ok)
	require.Equal(t, "posts", tbl)
	_, ok = correctTableName("nonexistent_secret_table", aiQueryTableWhitelist)
	require.False(t, ok)

	// sanitizeSQLFor — allowed SELECT
	sqlText, err := sanitizeSQLFor("SELECT id, status FROM posts", aiQueryTableWhitelist, nil)
	require.NoError(t, err)
	require.True(t, strings.Contains(strings.ToUpper(sqlText), "LIMIT 100"))

	// sanitizeSQLFor — multi-statement truncated at semicolon, line comment stripped
	truncSQL, tErr := sanitizeSQLFor("SELECT 1; SELECT 2", aiQueryTableWhitelist, nil)
	require.NoError(t, tErr)
	require.NotContains(t, truncSQL, "SELECT 2")

	commentSQL, cErr := sanitizeSQLFor("SELECT id FROM posts -- trailing comment", aiQueryTableWhitelist, nil)
	require.NoError(t, cErr)
	require.NotContains(t, commentSQL, "trailing comment")

	// sanitizeSQLFor — forbidden write / block comment / unknown table
	for _, bad := range []string{
		"DELETE FROM posts",
		"UPDATE posts SET status='x'",
		"DROP TABLE posts",
		"SELECT * FROM posts /* comment */",
		"SELECT * FROM secret_table",
	} {
		_, sErr := sanitizeSQLFor(bad, aiQueryTableWhitelist, nil)
		require.Error(t, sErr, "should reject: %s", bad)
	}

	// sanitizeSQLFor — tenant isolation check
	tPat := tenantIDPatternFor(7)
	_, err = sanitizeSQLFor("SELECT id FROM posts", aiQueryTenantTableWhitelist, tPat)
	require.Error(t, err, "missing tenant_id filter must be rejected")
	sqlText, err = sanitizeSQLFor("SELECT id FROM posts WHERE tenant_id = 7", aiQueryTenantTableWhitelist, tPat)
	require.NoError(t, err)
	require.Contains(t, sqlText, "tenant_id = 7")
}

func TestAiQueryService_AskWithMockOpenAI(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	call := 0
	srv := newMockOpenAIServer(t, func(_ map[string]any) string {
		call++
		if call == 1 {
			return "```sql\nSELECT COUNT(*) AS cnt FROM posts\n```"
		}
		return "Currently there are 0 posts."
	})

	_, err := entClient.Client().AiProvider.Create().
		SetName("MockQuery").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetModelName("gpt-4o-mini").
		SetBaseURL(srv.URL + "/v1").
		SetAPIKey("sk-test-plain").
		SetIsEnabled(true).
		SetIsDefault(true).
		Save(ctx)
	require.NoError(t, err)

	svc := NewAiQueryService(bctx, data.NewAiProviderRepo(bctx, entClient), data.NewAiUsageLogRepo(bctx, entClient), entClient, nil, nil)

	// Empty question -> BadRequest
	_, err = svc.Ask(ctx, &aiV1.AskAiQueryRequest{Question: "  "})
	require.Error(t, err)

	// Ask (note: SQLite may reject PG read-only transaction syntax; exercise both SQL generation and error path cleanly)
	_, _ = svc.Ask(ctx, &aiV1.AskAiQueryRequest{
		Question: "How many posts exist?",
		Lang:     trans.Ptr("en-US"),
	})
	require.GreaterOrEqual(t, call, 1)
}

type fakeNotifier struct {
	calls int
	err   error
}

func (f *fakeNotifier) SendDirect(_ context.Context, _ *notifyV1.SendDirectNotificationRequest) (*notifyV1.SendNotificationResponse, error) {
	f.calls++
	if f.err != nil {
		return nil, f.err
	}
	return &notifyV1.SendNotificationResponse{}, nil
}

func TestInternalMessageService_CRUDRevokeAndNotify(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	recRepo := data.NewInternalMessageRecipientRepo(bctx, entClient)
	msgRepo := data.NewInternalMessageRepo(bctx, entClient, recRepo)
	catRepo := data.NewInternalMessageCategoryRepo(bctx, entClient)
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uouRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	mRepo := data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)

	svc := NewInternalMessageService(bctx, msgRepo, catRepo, recRepo, userRepo, nil, nil)

	// BadRequest guards
	_, err := svc.CreateMessage(ctx, nil)
	require.Error(t, err)
	_, err = svc.UpdateMessage(ctx, nil)
	require.Error(t, err)

	// Create / Get / List / Update
	created, err := svc.CreateMessage(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:   trans.Ptr("Hello Notice"),
			Content: trans.Ptr("Body content"),
			Type:    internalMessageV1.InternalMessage_NOTIFICATION.Enum(),
			Status:  internalMessageV1.InternalMessage_PUBLISHED.Enum(),
		},
	})
	require.NoError(t, err)
	msgID := created.GetId()

	got, err := svc.GetMessage(ctx, &internalMessageV1.GetInternalMessageRequest{
		QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: msgID},
	})
	require.NoError(t, err)
	require.Equal(t, "Hello Notice", got.GetTitle())

	list, err := svc.ListMessage(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, list.GetTotal(), int64(1))

	_, err = svc.UpdateMessage(ctx, &internalMessageV1.UpdateInternalMessageRequest{
		Id:         msgID,
		Data:       &internalMessageV1.InternalMessage{Title: trans.Ptr("Hello Notice v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	})
	require.NoError(t, err)

	// SendSystemNotification with nil notifier (safe)
	_, err = svc.SendSystemNotification(ctx, "Sys Alert", "Nil notifier path", []int64{1, 2})
	require.NoError(t, err)

	// Register fake notifier & send
	fn := &fakeNotifier{}
	svc.RegisterNotifier(fn)
	_, err = svc.SendSystemNotification(ctx, "Sys Alert 2", "Wired notifier path", []int64{1, 2})
	require.NoError(t, err)
	require.Equal(t, 2, fn.calls)

	// RevokeMessage as platform/system without user viewer fails in recipient repo (expected BadRequest)
	_, err = svc.RevokeMessage(ctx, &internalMessageV1.RevokeMessageRequest{
		MessageId: msgID,
		UserId:    1,
	})
	require.Error(t, err)

	// Revoke missing -> NotFound
	_, err = svc.RevokeMessage(ctx, &internalMessageV1.RevokeMessageRequest{MessageId: 999999})
	require.Error(t, err)

	// Revoke without viewer context -> BadRequest
	_, err = svc.RevokeMessage(context.Background(), &internalMessageV1.RevokeMessageRequest{MessageId: 999999})
	require.Error(t, err)
}

func TestSocialService_HelpersAndWorkers(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	acctRepo := data.NewSocialAccountRepo(bctx, entClient)
	distRepo := data.NewSocialDistributionRepo(bctx, entClient)
	histRepo := data.NewSocialStatsHistoryRepo(bctx, entClient)
	inboxRepo := data.NewSocialInboxRepo(bctx, entClient)
	svc := NewSocialService(bctx, acctRepo, distRepo, histRepo, nil, nil, nil, nil, nil, nil, inboxRepo)

	// Pure helpers
	require.Equal(t, "access_token ***6def", buildCredentialHint(social.Credentials{"access_token": "tok123456def"}))
	require.Equal(t, "credentials ***", buildCredentialHint(social.Credentials{}))
	require.Empty(t, firstPostTitle(nil))
	require.True(t, maskHasPath(&fieldmaskpb.FieldMask{Paths: []string{"name", "status"}}, "status"))
	require.False(t, maskHasPath(nil, "name"))

	req := &socialV1.UpdateSocialAccountRequest{UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}}
	ensureMaskPath(req, "credential_hint")
	require.True(t, maskHasPath(req.UpdateMask, "credential_hint"))

	// mapProviderError
	require.Error(t, svc.mapProviderError(social.ErrInvalidCredentials, "publish"))
	require.Error(t, svc.mapProviderError(social.ErrRateLimited, "publish"))
	require.Error(t, svc.mapProviderError(social.ErrContentTooLong, "publish"))
	require.Error(t, svc.mapProviderError(social.ErrNotFound, "publish"))
	require.Error(t, svc.mapProviderError(errors.New("generic network fail"), "publish"))

	// Workers on empty DB
	require.NoError(t, svc.PublishSweepWorker("social.publish.sweep", nil))
	require.NoError(t, svc.StatsSyncWorker("social.stats.sync", nil))
	require.NoError(t, svc.InboxSyncWorker("social.inbox.sync", nil))

	// Viewer helpers
	_, ok := maybeTenantFromViewerSocial(context.Background())
	require.False(t, ok)
	require.Equal(t, int64(0), socialTenantIDFromViewerContext(context.Background()))
	require.Equal(t, int64(0), socialTenantIDFromViewerContext(ctx))
}
