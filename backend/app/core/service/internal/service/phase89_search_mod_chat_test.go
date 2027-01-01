package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	opensearchCrud "github.com/tx7do/go-crud/opensearch"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/aiprovider"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
	"go-wind-cms/pkg/task"
)

type fakeChatStream89 struct {
	grpc.ServerStream
	ctx    context.Context
	frames []*aiV1.ChatStreamFrame
}

func (f *fakeChatStream89) Context() context.Context { return f.ctx }
func (f *fakeChatStream89) Send(frame *aiV1.ChatStreamFrame) error {
	f.frames = append(f.frames, frame)
	return nil
}

func TestSearchModChat_Phase89(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())
	tCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 5, 0, "", 0))

	// 1. SearchService against mock OpenSearch
	osSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.Contains(r.URL.Path, "_delete_by_query"):
			_ = json.NewEncoder(w).Encode(map[string]any{"deleted": 1})
		case strings.Contains(r.URL.Path, "_doc"):
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"_index": "posts", "_id": "1-en", "result": "created"})
		case strings.Contains(r.URL.Path, "_search"):
			_ = json.NewEncoder(w).Encode(map[string]any{
				"hits": map[string]any{
					"total": map[string]any{"value": 1, "relation": "eq"},
					"hits": []map[string]any{
						{"_id": "1-en", "_score": 1.0, "_source": map[string]any{"post_id": "1", "language": "en", "title": "Go 89"}},
					},
				},
			})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"acknowledged": true})
		}
	}))
	defer osSrv.Close()
	esClient, err := opensearchCrud.NewOpenSearchClient(opensearchCrud.WithAddresses(osSrv.URL))
	require.NoError(t, err)
	searchRepo := data.NewSearchRepo(bctx, esClient)
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	synRepo := data.NewSearchSynonymRepo(bctx, entClient)
	searchSvc := NewSearchService(bctx, searchRepo, postRepo, synRepo)

	res, err := searchSvc.Search(tCtx, "Go", "en", "POST_STATUS_PUBLISHED", 1, 10)
	require.NoError(t, err)
	require.Equal(t, 1, res.Total)
	require.NoError(t, searchSvc.ReindexPost("search.reindex", &task.SearchReindexPayload{Entity: "post", ID: 1, Op: "delete"}))
	require.Error(t, searchSvc.ReindexPost("search.reindex", &task.SearchReindexPayload{Entity: "post", ID: 999999, Op: "index"}))
	require.NoError(t, searchSvc.ReindexAll())

	// 2. comment_moderation.go with mock OpenAI
	spamReply := `{"spam":true,"reason":"ads"}`
	aiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "chat/completions") {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":      "mod-89",
				"object":  "chat.completion",
				"choices": []map[string]any{{"index": 0, "message": map[string]string{"role": "assistant", "content": spamReply}, "finish_reason": "stop"}},
				"usage":   map[string]int{"prompt_tokens": 5, "completion_tokens": 3, "total_tokens": 8},
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer aiSrv.Close()

	prov, err := entClient.Client().AiProvider.Create().
		SetName("mod-prov-89").
		SetBaseURL(aiSrv.URL + "/v1").
		SetAPIKey("sk-mod-89").
		SetModelName("gpt-4o-mini").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetIsDefault(true).
		SetIsEnabled(true).
		Save(ctx)
	require.NoError(t, err)

	provRepo := data.NewAiProviderRepo(bctx, entClient)
	usageRepo := data.NewAiUsageLogRepo(bctx, entClient)
	cmtSvc := &CommentService{
		log: bctx.NewLoggerHelper("cmt-mod-test"),
		aiDeps: &CommentAIModerationDeps{
			ProviderRepo: provRepo,
			UsageLogRepo: usageRepo,
		},
	}
	v, err := cmtSvc.runCommentModeration(ctx, "buy cheap watches now!")
	require.NoError(t, err)
	require.True(t, v.Spam)
	spamReply = `{"spam":false,"reason":"ok"}`
	v2, err := cmtSvc.runCommentModeration(ctx, "great post!")
	require.NoError(t, err)
	require.False(t, v2.Spam)

	// 3. AiChatService empty message guard & resolveProvider
	chatSvc := NewAiChatService(bctx, data.NewAiConversationRepo(bctx, entClient), data.NewAiMessageRepo(bctx, entClient), provRepo, usageRepo, data.NewAiKnowledgeRepo(bctx, entClient), entClient)
	st := &fakeChatStream89{ctx: tCtx}
	require.Error(t, chatSvc.Chat(&aiV1.ChatRequest{Content: trans.Ptr("   ")}, st))
	gotP, err := chatSvc.resolveProvider(ctx, prov.ID)
	require.NoError(t, err)
	require.Equal(t, prov.ID, gotP.ID)
	gotDef, err := chatSvc.resolveProvider(ctx, 0)
	require.NoError(t, err)
	require.Equal(t, prov.ID, gotDef.ID)
}
