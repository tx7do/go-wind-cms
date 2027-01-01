package service

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/aiprovider"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestAiQueryRefFile_Phase99(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. AiQueryService: RunScheduledQuery + AsyncAiQueryRun + pushInternalMessage
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":      "aq-99",
			"object":  "chat.completion",
			"choices": []map[string]any{{"index": 0, "message": map[string]string{"role": "assistant", "content": "SELECT id FROM posts LIMIT 5"}, "finish_reason": "stop"}},
			"usage":   map[string]int{"prompt_tokens": 5, "completion_tokens": 3, "total_tokens": 8},
		})
	}))
	defer srv.Close()

	_, err := entClient.Client().AiProvider.Create().
		SetName("aq-prov-99").
		SetBaseURL(srv.URL + "/v1").
		SetAPIKey("sk-aq-99").
		SetModelName("gpt-4o-mini").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetIsDefault(true).
		SetIsEnabled(true).
		Save(ctx)
	require.NoError(t, err)

	imrRepo := data.NewInternalMessageRecipientRepo(bctx, entClient)
	imRepo := data.NewInternalMessageRepo(bctx, entClient, imrRepo)
	provRepo := data.NewAiProviderRepo(bctx, entClient)
	usageRepo := data.NewAiUsageLogRepo(bctx, entClient)
	aqSvc := NewAiQueryService(bctx, provRepo, usageRepo, entClient, imRepo, nil)
	res, err := aqSvc.RunScheduledQuery(ctx, "list 5 posts", "zh-CN")
	_ = res
	_ = err
	_ = aqSvc.AsyncAiQueryRun("ai.query.run", &task.AiQueryRunPayload{Question: "list 5 posts"})
	_ = aqSvc.pushInternalMessage(ctx, "T99", "C99")

	// 2. ReferenceTrackingService: SyncPostReferences, SyncPageReferences, RemoveSource
	mediaRepo := data.NewMediaAssetRepo(bctx, entClient, data.NewMediaVariantRepo(bctx, entClient))
	refRepo := data.NewContentReferenceRepo(bctx, entClient)
	rtSvc := NewReferenceTrackingService(bctx, mediaRepo, refRepo)

	// Seed a media asset
	mEnt, err := entClient.Client().MediaAsset.Create().
		SetTenantID(0).
		SetFilename("img99.png").
		SetMimeType("image/png").
		Save(ctx)
	require.NoError(t, err)

	rtSvc.SyncPostReferences(ctx, 1, []*contentV1.PostTranslation{
		{Content: trans.Ptr(`<p><img src="/uploads/img99.png" /> ![alt](/uploads/other.png)</p>`)},
	}, "/uploads/img99.png")

	rtSvc.SyncPageReferences(ctx, 2, []*contentV1.PageTranslation{
		{CoverImage: trans.Ptr("/uploads/img99.png")},
	}, []*contentV1.Section{
		{Translations: []*contentV1.SectionTranslation{
			{Content: map[string]string{"url": "/uploads/img99.png", "html": `<img src="/uploads/img99.png">`}},
		}},
	})
	rtSvc.SyncPageReferences(ctx, 3, nil, nil)
	rtSvc.RemoveSource(ctx, "post", 1)
	rtSvc.RemoveSource(ctx, "page", 2)
	_ = mEnt
}
