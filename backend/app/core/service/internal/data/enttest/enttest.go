// Package enttest 提供 repo / service 层 SQLite 内存库集成测试的辅助设施。
package enttest

import (
	"context"
	"database/sql"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/require"
	entCrud "github.com/tx7do/go-crud/entgo"
	_ "modernc.org/sqlite"

	"go-wind-cms/app/core/service/internal/data/client"
	"go-wind-cms/app/core/service/internal/data/ent"
	_ "go-wind-cms/app/core/service/internal/data/ent/runtime"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

var enttestSeq atomic.Uint64

// NewEntClientForTest 构造一个基于 SQLite 内存库的 entCrud.EntClient，
// 供 repo / service 层集成测试使用。每个调用独占一个内存库，通过 t.Cleanup 自动关闭。
func NewEntClientForTest(t testing.TB) *entCrud.EntClient[*ent.Client] {
	t.Helper()

	dsn := fmt.Sprintf(
		"file:enttest_%d_%d?mode=memory&cache=shared&_pragma=foreign_keys(1)",
		time.Now().UnixNano(),
		enttestSeq.Add(1),
	)
	db, err := sql.Open("sqlite", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	drv := entsql.OpenDB(dialect.SQLite, db)
	t.Cleanup(func() { _ = drv.Close() })

	c := ent.NewClient(ent.Driver(drv))
	t.Cleanup(func() { _ = c.Close() })

	client.ApplyTimeDefaultHooks(c)
	require.NoError(t, c.Schema.Create(context.Background()), "SQLite schema 迁移失败")

	return entCrud.NewEntClient[*ent.Client](c, drv)
}

// NewSystemContext 返回注入了平台级 SystemContext 的 context，
// 满足 ent mixin 多租户隐私规则对 ViewerContext 的强制要求。
func NewSystemContext(ctx context.Context) context.Context {
	return appViewer.NewSystemViewerContext(ctx)
}
