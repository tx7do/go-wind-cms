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
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestAiKnowledgeServiceDeep_Phase117(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"object": "list",
			"data": []map[string]any{
				{"object": "embedding", "index": 0, "embedding": []float64{0.1, 0.2, 0.3}},
			},
			"usage": map[string]any{"prompt_tokens": 5, "total_tokens": 5},
		})
	}))
	defer srv.Close()

	kbRepo := data.NewAiKnowledgeRepo(bctx, entClient)
	provRepo := data.NewAiProviderRepo(bctx, entClient)
	usageRepo := data.NewAiUsageLogRepo(bctx, entClient)
	svc := NewAiKnowledgeService(bctx, kbRepo, provRepo, usageRepo, nil)

	// Guards
	_, err := svc.UploadDocFile(sysCtx, &aiV1.UploadAiDocFileRequest{})
	require.Error(t, err)
	_, err = svc.UploadDocFile(sysCtx, &aiV1.UploadAiDocFileRequest{
		BaseId:        99999,
		FileName:      "a.txt",
		ContentBase64: []byte("hello"),
	})
	require.Error(t, err)
	_, err = svc.ListDocs(sysCtx, &aiV1.ListAiDocsRequest{})
	require.Error(t, err)
	_, err = svc.Search(sysCtx, &aiV1.SearchAiKnowledgeRequest{})
	require.Error(t, err)

	// Seed provider + KB
	prov, err := entClient.Client().AiProvider.Create().
		SetName("mock-117").
		SetBaseURL(srv.URL).
		SetAPIKey("sk-test").
		SetModelName("text-embedding-3-small").
		Save(sysCtx)
	require.NoError(t, err)

	kbNoCfg, err := kbRepo.Create(sysCtx, &aiV1.AiKnowledgeBase{
		Name: trans.Ptr("kb-nocfg"),
	})
	require.NoError(t, err)
	_, err = svc.ingestDoc(sysCtx, 1, 0, kbNoCfg, "doc", "hello world")
	require.Error(t, err)

	kb, err := kbRepo.Create(sysCtx, &aiV1.AiKnowledgeBase{
		Name:           trans.Ptr("kb-117"),
		ProviderId:     trans.Ptr(prov.ID),
		EmbeddingModel: trans.Ptr("text-embedding-3-small"),
	})
	require.NoError(t, err)

	// UploadDocFile hits doctext.Extract + ingestDoc + embedTextsForBase + InsertChunks (SQLite fails pgvector -> marks FAILED cleanly)
	_, _ = svc.UploadDocFile(sysCtx, &aiV1.UploadAiDocFileRequest{
		BaseId:        kb.ID,
		FileName:      "guide.txt",
		ContentBase64: []byte("hello knowledge base"),
	})

	// ListDocs returns the doc created above
	docs, err := svc.ListDocs(sysCtx, &aiV1.ListAiDocsRequest{BaseId: kb.ID})
	require.NoError(t, err)
	require.NotEmpty(t, docs.GetItems())

	// DeleteDoc
	_, err = svc.DeleteDoc(sysCtx, &aiV1.DeleteAiDocRequest{Id: docs.GetItems()[0].GetId()})
	require.NoError(t, err)

	// embedOneForBase + searchKnowledgeBase + Search (safe-client/pgvector may reject loopback/SQLite)
	_, _ = embedOneForBase(sysCtx, provRepo, usageRepo, bctx.NewLoggerHelper("test"), 1, 0, kb, "query")
	_, err = svc.Search(sysCtx, &aiV1.SearchAiKnowledgeRequest{BaseId: kb.ID, Query: "hello"})
	require.Error(t, err)
}

func TestAuditRetentionSweep_Phase117(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()

	t.Setenv(auditLogRetentionEnv, "0")
	retRepo := data.NewAuditLogRetentionRepo(bctx, entClient)
	svc := NewTaskService(bctx, nil, nil, nil, retRepo, nil)
	require.NoError(t, svc.AsyncAuditRetentionSweep("audit.retention.sweep", nil))

	unconf := NewTaskService(bctx, nil, nil, nil, nil, nil)
	require.Error(t, unconf.AsyncAuditRetentionSweep("audit.retention.sweep", nil))

	require.Equal(t, auditLogRetentionDefault, parseAuditLogRetentionDays(""))
	require.Equal(t, auditLogRetentionDefault, parseAuditLogRetentionDays("bad"))
	require.Equal(t, 180, parseAuditLogRetentionDays(" 180 "))
	require.Equal(t, 0, parseAuditLogRetentionDays("0"))
}
