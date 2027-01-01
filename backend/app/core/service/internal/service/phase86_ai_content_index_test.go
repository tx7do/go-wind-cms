package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/aiprovider"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestAiContentIndex_Phase86(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"object": "list",
			"data":   []map[string]any{{"object": "embedding", "index": 0, "embedding": []float32{0.1, 0.2, 0.3}}},
			"usage":  map[string]int{"prompt_tokens": 2, "total_tokens": 2},
		})
	}))
	defer srv.Close()

	_, err := entClient.Client().AiProvider.Create().
		SetName("mock-idx-86").
		SetBaseURL(srv.URL + "/v1").
		SetAPIKey("sk-idx-86").
		SetModelName("text-embedding-3-small").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetIsDefault(true).
		SetIsEnabled(true).
		Save(ctx)
	require.NoError(t, err)

	acSvc := NewAiContentService(
		bctx,
		data.NewAiProviderRepo(bctx, entClient),
		data.NewAiUsageLogRepo(bctx, entClient),
		data.NewAiKnowledgeRepo(bctx, entClient),
		entClient,
		data.NewMenuRepo(bctx, entClient),
		nil,
		nil,
	)

	// nil & zero-ID guards
	require.NoError(t, acSvc.IndexPostWorker("ai.post.index", nil))
	require.NoError(t, acSvc.IndexPostWorker("ai.post.index", &task.AiPostIndexPayload{PostID: 0}))

	// delete & index (SQLite lacks PG `IF NOT EXISTS` on ALTER TABLE — exercises ensureSearchIndexColumns)
	_ = acSvc.IndexPostWorker("ai.post.index", &task.AiPostIndexPayload{PostID: 1, Op: "delete"})
	_ = acSvc.IndexPostWorker("ai.post.index", &task.AiPostIndexPayload{PostID: 1, Op: "index"})
	_, _ = acSvc.BuildPostSearchIndex(ctx)
}
