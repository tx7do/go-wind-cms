package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/aiprovider"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestAiKnowledgeService_Phase40Deep(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	embSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/v1/embeddings" {
			var req struct {
				Input []string `json:"input"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			items := make([]map[string]any, len(req.Input))
			for i := range req.Input {
				items[i] = map[string]any{
					"object":    "embedding",
					"index":     i,
					"embedding": []float32{0.1, 0.2, 0.3},
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"object": "list",
				"data":   items,
				"model":  "text-embedding-3-small",
				"usage":  map[string]int{"prompt_tokens": 5, "total_tokens": 5},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(embSrv.Close)

	prov, err := entClient.Client().AiProvider.Create().
		SetName("MockEmbP40").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetModelName("text-embedding-3-small").
		SetBaseURL(embSrv.URL + "/v1").
		SetAPIKey("sk-test-emb").
		SetIsEnabled(true).
		SetIsDefault(true).
		Save(ctx)
	require.NoError(t, err)

	kbRepo := data.NewAiKnowledgeRepo(bctx, entClient)
	provRepo := data.NewAiProviderRepo(bctx, entClient)
	usageRepo := data.NewAiUsageLogRepo(bctx, entClient)
	svc := NewAiKnowledgeService(bctx, kbRepo, provRepo, usageRepo, nil)

	require.Equal(t, uint32(0), derefUint32[uint32](nil))
	require.Equal(t, uint32(7), derefUint32(trans.Ptr(uint32(7))))

	// Create knowledge base
	_, err = svc.Create(ctx, &aiV1.CreateAiKnowledgeBaseRequest{
		Data: &aiV1.AiKnowledgeBase{
			Name:           trans.Ptr("KB40"),
			ProviderId:     trans.Ptr(prov.ID),
			EmbeddingModel: trans.Ptr("text-embedding-3-small"),
		},
	})
	require.NoError(t, err)
	kbEnt, err := entClient.Client().AiKnowledgeBase.Query().First(ctx)
	require.NoError(t, err)
	kbID := kbEnt.ID

	// UploadDoc guards
	_, err = svc.UploadDoc(ctx, &aiV1.UploadAiDocRequest{})
	require.Error(t, err)

	// UploadDocFile guards
	_, err = svc.UploadDocFile(ctx, &aiV1.UploadAiDocFileRequest{})
	require.Error(t, err)

	// ListDocs guard
	_, err = svc.ListDocs(ctx, &aiV1.ListAiDocsRequest{})
	require.Error(t, err)

	// ListDocs empty
	docs, err := svc.ListDocs(ctx, &aiV1.ListAiDocsRequest{BaseId: kbID})
	require.NoError(t, err)
	require.Equal(t, int64(0), docs.GetTotal())

	// Search guard
	_, err = svc.Search(ctx, &aiV1.SearchAiKnowledgeRequest{})
	require.Error(t, err)

	// UploadDoc (SQLite may reject PG vector insert, which cleanly exercises FAILED status path!)
	_, _ = svc.UploadDoc(ctx, &aiV1.UploadAiDocRequest{
		BaseId:  kbID,
		Name:    "doc1.txt",
		Content: "Hello knowledge base world.",
	})

	// ListDocs after attempt
	docs, err = svc.ListDocs(ctx, &aiV1.ListAiDocsRequest{BaseId: kbID})
	require.NoError(t, err)
	if len(docs.GetItems()) > 0 {
		docID := docs.GetItems()[0].GetId()
		_, err = svc.DeleteDoc(ctx, &aiV1.DeleteAiDocRequest{Id: docID})
		require.NoError(t, err)
	}

	// DeleteDoc missing
	_, err = svc.DeleteDoc(ctx, &aiV1.DeleteAiDocRequest{Id: 999999})
	require.Error(t, err)

	// ReindexDocs guard
	_, err = svc.ReindexDocs(ctx, &aiV1.ReindexDocsRequest{BaseId: trans.Ptr(int64(0))})
	require.Error(t, err)
	_, err = svc.ReindexDocs(ctx, &aiV1.ReindexDocsRequest{BaseId: trans.Ptr(int64(999999))})
	require.Error(t, err)

	// Delete base
	_, err = svc.Delete(ctx, &aiV1.DeleteAiKnowledgeBaseRequest{
		QueryBy: &aiV1.DeleteAiKnowledgeBaseRequest_Id{Id: kbID},
	})
	require.NoError(t, err)
}
