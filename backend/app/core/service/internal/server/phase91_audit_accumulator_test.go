package server

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/audit"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestAuditAccumulator_Phase91(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)
	repo := data.NewDataAccessAuditLogRepo(bctx, entClient)
	mw := NewAuditAccumulatorMiddleware(repo)
	require.Equal(t, "AuditAccumulatorMiddleware", mw.Name())

	// accessTypeFromSQL all branches
	require.Equal(t, auditV1.DataAccessAuditLog_ACCESS_TYPE_UNSPECIFIED, accessTypeFromSQL(""))
	require.Equal(t, auditV1.DataAccessAuditLog_SELECT, accessTypeFromSQL("SELECT * FROM posts"))
	require.Equal(t, auditV1.DataAccessAuditLog_INSERT, accessTypeFromSQL("INSERT INTO posts VALUES (1)"))
	require.Equal(t, auditV1.DataAccessAuditLog_UPDATE, accessTypeFromSQL("UPDATE posts SET a=1"))
	require.Equal(t, auditV1.DataAccessAuditLog_DELETE, accessTypeFromSQL("DELETE FROM posts"))
	require.Equal(t, auditV1.DataAccessAuditLog_ACCESS_TYPE_UNSPECIFIED, accessTypeFromSQL("EXPLAIN SELECT 1"))

	// Middleware with no events
	h := mw.Middleware()(func(ctx context.Context, req any) (any, error) {
		return "ok", nil
	})
	res, err := h(context.Background(), "req")
	require.NoError(t, err)
	require.Equal(t, "ok", res)

	// Middleware with accumulated SQL events persisted to repo
	uCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(1, 0, 0, "", 0))
	h2 := mw.Middleware()(func(ctx context.Context, req any) (any, error) {
		if acc, ok := ctx.Value(audit.AccumulatorKey()).(*[]audit.AuditEvent); ok {
			*acc = append(*acc,
				audit.AuditEvent{SqlText: "SELECT * FROM posts WHERE id = 1", Latency: 5},
				audit.AuditEvent{SqlText: "UPDATE posts SET title = 'hi' WHERE id = 1", Latency: 12, IsWrite: true, AffectedRows: 1},
			)
		}
		return "ok2", nil
	})
	res2, err := h2(uCtx, "req2")
	require.NoError(t, err)
	require.Equal(t, "ok2", res2)
}
