// Package enttest 提供 repo / service 层 SQLite 内存库集成测试的辅助设施。
package enttest

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"sync"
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

var (
	enttestSeq    atomic.Uint64
	schemaDDLOnce sync.Once
	schemaDDL     string
	schemaDDLErr  error
)

// getSchemaDDL 在进程生命周期内仅执行一次完整的 ent Schema.Create，
// 从 sqlite_master 导出建表/索引 DDL 并缓存，供后续测试库快速初始化。
// 每个测试依然拥有独立的内存库，保证完全隔离且并发安全。
func getSchemaDDL() (string, error) {
	schemaDDLOnce.Do(func() {
		dsn := fmt.Sprintf("file:enttest_template_%d?mode=memory&cache=shared&_pragma=foreign_keys(1)", time.Now().UnixNano())
		db, err := sql.Open("sqlite", dsn)
		if err != nil {
			schemaDDLErr = err
			return
		}
		defer func() { _ = db.Close() }()

		drv := entsql.OpenDB(dialect.SQLite, db)
		defer func() { _ = drv.Close() }()

		c := ent.NewClient(ent.Driver(drv))
		defer func() { _ = c.Close() }()

		if err := c.Schema.Create(context.Background()); err != nil {
			schemaDDLErr = err
			return
		}

		rows, err := db.Query(`
			SELECT sql FROM sqlite_master
			WHERE sql IS NOT NULL AND name NOT LIKE 'sqlite_%'
			ORDER BY CASE type WHEN 'table' THEN 0 WHEN 'index' THEN 1 ELSE 2 END, rowid
		`)
		if err != nil {
			schemaDDLErr = err
			return
		}
		defer func() { _ = rows.Close() }()

		var b strings.Builder
		b.WriteString("BEGIN;\n")
		for rows.Next() {
			var stmt string
			if err := rows.Scan(&stmt); err != nil {
				schemaDDLErr = err
				return
			}
			b.WriteString(stmt)
			b.WriteString(";\n")
		}
		if err := rows.Err(); err != nil {
			schemaDDLErr = err
			return
		}
		b.WriteString("COMMIT;\n")
		schemaDDL = b.String()
	})
	return schemaDDL, schemaDDLErr
}

// NewEntClientForTest 构造一个基于 SQLite 内存库的 entCrud.EntClient，
// 供 repo / service 层集成测试使用。每个调用独占一个内存库，通过 t.Cleanup 自动关闭。
func NewEntClientForTest(t testing.TB) *entCrud.EntClient[*ent.Client] {
	t.Helper()

	ddl, err := getSchemaDDL()
	require.NoError(t, err, "SQLite schema 模板初始化失败")

	dsn := fmt.Sprintf(
		"file:enttest_%d_%d?mode=memory&cache=shared&_pragma=foreign_keys(1)",
		time.Now().UnixNano(),
		enttestSeq.Add(1),
	)
	db, err := sql.Open("sqlite", dsn)
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	// DDL 建表期间临时关闭外键检查（必须在事务外、同一连接上执行），避免跨表引用顺序问题。
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	require.NoError(t, err, "获取 SQLite 连接失败")
	_, err = conn.ExecContext(ctx, "PRAGMA foreign_keys = OFF;")
	require.NoError(t, err, "关闭 SQLite foreign_keys 失败")
	_, err = conn.ExecContext(ctx, ddl)
	require.NoError(t, err, "SQLite schema DDL 应用失败")
	_, err = conn.ExecContext(ctx, "PRAGMA foreign_keys = ON;")
	require.NoError(t, err, "开启 SQLite foreign_keys 失败")
	require.NoError(t, conn.Close(), "释放 SQLite 初始化连接失败")

	drv := entsql.OpenDB(dialect.SQLite, db)
	t.Cleanup(func() { _ = drv.Close() })

	c := ent.NewClient(ent.Driver(drv))
	t.Cleanup(func() { _ = c.Close() })

	client.ApplyTimeDefaultHooks(c)

	return entCrud.NewEntClient[*ent.Client](c, drv)
}

// NewSystemContext 返回注入了平台级 SystemContext 的 context，
// 满足 ent mixin 多租户隐私规则对 ViewerContext 的强制要求。
func NewSystemContext(ctx context.Context) context.Context {
	return appViewer.NewSystemViewerContext(ctx)
}
