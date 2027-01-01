package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
)

type fakeAiUsageCli92 struct{ aiV1.AiUsageLogServiceClient }

func (f *fakeAiUsageCli92) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*aiV1.ListAiUsageLogResponse, error) {
	return &aiV1.ListAiUsageLogResponse{}, nil
}

func TestAuditExportAiUsage_Phase92(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)
	svc := NewAuditExportService(bctx, nil, nil, nil, nil, nil, nil, &fakeAiUsageCli92{}, nil)
	require.NotNil(t, svc)

	// Unauthenticated ServeAiUsageExport -> 401
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/v1/audit/ai-usage/export", nil)
	require.NoError(t, svc.ServeAiUsageExport(rec, req))
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}
