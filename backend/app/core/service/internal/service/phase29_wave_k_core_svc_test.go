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

func TestAiContentSafetyInsightsAndHelpers_WaveK(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":      "chatcmpl-ins",
			"object":  "chat.completion",
			"created": 1700000000,
			"model":   "gpt-4o-mini",
			"choices": []map[string]any{
				{
					"index":         0,
					"message":       map[string]any{"role": "assistant", "content": `{"summary":"All clear","highlights":["No spikes"],"recommendations":["Keep monitoring"]}`},
					"finish_reason": "stop",
				},
			},
			"usage": map[string]any{"prompt_tokens": 12, "completion_tokens": 8, "total_tokens": 20},
		})
	}))
	t.Cleanup(srv.Close)

	_, err := entClient.Client().AiProvider.Create().
		SetName("MockIns").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetModelName("gpt-4o-mini").
		SetBaseURL(srv.URL + "/v1").
		SetAPIKey("sk-test-plain").
		SetIsEnabled(true).
		SetIsDefault(true).
		Save(ctx)
	require.NoError(t, err)

	provRepo := data.NewAiProviderRepo(bctx, entClient)
	usageRepo := data.NewAiUsageLogRepo(bctx, entClient)
	svc := NewAiContentService(bctx, provRepo, usageRepo, nil, entClient, nil, nil, nil)

	// GetSafetyInsights exercises prompt + provider + usage log + JSON parse
	_, _ = svc.GetSafetyInsights(ctx, &aiV1.SafetyInsightsRequest{
		Lang: trans.Ptr("en-US"),
	})

	// RebuildSearchIndex without Postgres/pgvector fails gracefully instead of panicking
	_, _ = svc.RebuildSearchIndex(ctx, nil)
	_, _ = svc.SemanticSearch(ctx, &aiV1.SemanticSearchRequest{Query: "dashboard"})
}
