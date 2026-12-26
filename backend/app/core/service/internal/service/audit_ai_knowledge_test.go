package service

import (
	"context"
	"testing"

	kerrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/tx7do/go-crud/viewer"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestAiKnowledgeReindexDocsGlobalRequiresPlatformContext(t *testing.T) {
	svc := &AiKnowledgeService{}
	tenantCtx := viewer.WithContext(
		context.Background(),
		appViewer.NewUserViewer(10, 7, 0, "", identityV1.DataScope_ALL),
	)

	_, err := svc.ReindexDocs(tenantCtx, &aiV1.ReindexDocsRequest{})
	if !kerrors.IsForbidden(err) {
		t.Fatalf("expected 403 Forbidden for tenant global reindex, got %v", err)
	}
}
