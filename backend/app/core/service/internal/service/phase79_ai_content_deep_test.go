package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/aiprovider"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
	"go-wind-cms/pkg/task"
)

func TestAiContentAndKnowledgeDeep_Phase79(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/chat/completions":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":      "chat-79",
				"object":  "chat.completion",
				"choices": []map[string]any{{"index": 0, "message": map[string]string{"role": "assistant", "content": "Generated 79"}, "finish_reason": "stop"}},
				"usage":   map[string]int{"prompt_tokens": 5, "completion_tokens": 3, "total_tokens": 8},
			})
		case "/v1/embeddings":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"object": "list",
				"data":   []map[string]any{{"object": "embedding", "index": 0, "embedding": []float32{0.1, 0.2, 0.3}}},
				"usage":  map[string]int{"prompt_tokens": 4, "total_tokens": 4},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	// Seed enabled default AI provider pointing to mock server
	_, err := entClient.Client().AiProvider.Create().
		SetName("mock-79").
		SetBaseURL(srv.URL + "/v1").
		SetAPIKey("sk-mock-79").
		SetModelName("gpt-4o-mini").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetIsDefault(true).
		SetIsEnabled(true).
		Save(ctx)
	require.NoError(t, err)

	provRepo := data.NewAiProviderRepo(bctx, entClient)
	usageRepo := data.NewAiUsageLogRepo(bctx, entClient)
	kbRepo := data.NewAiKnowledgeRepo(bctx, entClient)
	menuRepo := data.NewMenuRepo(bctx, entClient)
	roleRepo := data.NewRoleRepo(bctx, entClient, nil, nil, nil, nil)
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, data.NewUserOrgUnitRepo(bctx, entClient), data.NewUserPositionRepo(bctx, entClient), nil)

	acSvc := NewAiContentService(bctx, provRepo, usageRepo, kbRepo, entClient, menuRepo, roleRepo, userRepo)

	// GenerateContent guards & happy path
	_, err = acSvc.GenerateContent(uCtx, &aiV1.GenerateContentRequest{})
	require.Error(t, err)
	genResp, err := acSvc.GenerateContent(uCtx, &aiV1.GenerateContentRequest{
		Topic:     "Go testing",
		Lang:      trans.Ptr("en-US"),
		Scene:     aiV1.ContentScene_GENERAL,
		Context:   trans.Ptr("concise"),
		MaxLength: trans.Ptr(uint32(100)),
	})
	require.NoError(t, err)
	require.Equal(t, "Generated 79", genResp.GetContent())

	// SemanticSearch empty query guard
	ssEmpty, err := acSvc.SemanticSearch(uCtx, &aiV1.SemanticSearchRequest{})
	require.NoError(t, err)
	require.Empty(t, ssEmpty.GetItems())

	// SemanticSearch & RebuildSearchIndex (SQLite lacks pgvector, so graceful error/empty ok)
	_, _ = acSvc.SemanticSearch(uCtx, &aiV1.SemanticSearchRequest{Query: "posts", Limit: trans.Ptr(uint32(5))})
	_, _ = acSvc.RebuildSearchIndex(uCtx, nil)
	_, _ = acSvc.BuildMenuSearchIndex(ctx)
	_, _ = acSvc.BuildPostSearchIndex(ctx)

	// AiKnowledgeService workers & helpers
	kbSvc := NewAiKnowledgeService(bctx, kbRepo, provRepo, usageRepo, nil)
	_ = kbSvc.ReindexDocsWorker("ai.doc.reindex", nil)
	_ = kbSvc.ReindexDocsWorker("ai.doc.reindex", &task.AiDocReindexPayload{BaseID: 999999})
}
