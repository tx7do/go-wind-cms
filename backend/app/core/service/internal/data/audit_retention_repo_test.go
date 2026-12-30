package data

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/go-kratos/kratos/v2/log"
	entCrud "github.com/tx7do/go-crud/entgo"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-cms/app/core/service/internal/data/client"
	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/ent/enttest"

	_ "github.com/xiaoqidun/entps"
)

// newTestRetentionRepo 构造一套连内存 sqlite 的清扫仓库（与 backup_restore_test.go
// 同款姿势：enttest 建客户端触发 runtime init + schema migration）。
func newTestRetentionRepo(t *testing.T, batchSize int) (*ent.Client, *AuditLogRetentionRepo) {
	t.Helper()

	drv, err := entCrud.CreateDriver(
		"sqlite3",
		"file:ent_"+strings.ReplaceAll(t.Name(), "/", "_")+"?mode=memory&cache=shared&_fk=1&_time_format=sqlite",
		false, false,
	)
	require.NoError(t, err, "创建 sqlite driver 失败")

	db := enttest.NewClient(t, enttest.WithOptions(
		ent.Driver(drv),
		ent.Log(func(a ...any) { t.Log(a...) }),
	))

	client.ApplyTimeDefaultHooks(db)

	wrapped := entCrud.NewEntClient(db, drv)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)

	repo := NewAuditLogRetentionRepo(bctx, wrapped)
	repo.batchSize = batchSize
	return db, repo
}

// TestRetentionDeletePurgesOnlyExpired 清扫只删超期行：新行保留、旧行清除，
// 且只动审计六张白名单表。
func TestRetentionDeletePurgesOnlyExpired(t *testing.T) {
	db, repo := newTestRetentionRepo(t, 0)
	ctx := newBackupTestSystemContext()

	old := time.Now().AddDate(-2, 0, 0) // 两年前：必然超期

	// api_audit_logs：旧 3 行 + 新 2 行；login_audit_logs：旧 1 行 + 新 1 行
	for i := 0; i < 3; i++ {
		_, err := db.ApiAuditLog.Create().SetPath("/old").SetCreatedAt(old).Save(ctx)
		require.NoError(t, err)
	}
	for i := 0; i < 2; i++ {
		_, err := db.ApiAuditLog.Create().SetPath("/new").SetCreatedAt(time.Now()).Save(ctx)
		require.NoError(t, err)
	}
	_, err := db.LoginAuditLog.Create().SetCreatedAt(old).Save(ctx)
	require.NoError(t, err)
	_, err = db.LoginAuditLog.Create().SetCreatedAt(time.Now()).Save(ctx)
	require.NoError(t, err)

	cutoff := time.Now().AddDate(-1, 0, 0) // 一年前
	counts, err := repo.DeleteAuditLogsBefore(ctx, cutoff)
	require.NoError(t, err)
	require.EqualValues(t, 3, counts["api_audit_logs"], "api 表应清 3 条旧行")
	require.EqualValues(t, 1, counts["login_audit_logs"], "login 表应清 1 条旧行")

	apiCount, err := db.ApiAuditLog.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, apiCount, "api 表新行应保留")

	loginCount, err := db.LoginAuditLog.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, loginCount, "login 表新行应保留")

	remaining, err := db.ApiAuditLog.Query().All(ctx)
	require.NoError(t, err)
	for _, row := range remaining {
		require.Equal(t, "/new", *row.Path, "残留行应全部是新行")
	}
}

// TestRetentionBatching 分批删除语义：旧行数超过批次大小时循环清到不足一批，
// 结果与一次性删除等价（幂等重跑安全的前提）。
func TestRetentionBatching(t *testing.T) {
	db, repo := newTestRetentionRepo(t, 2) // 故意把批调小到 2，逼出多批循环
	ctx := newBackupTestSystemContext()

	old := time.Now().AddDate(-2, 0, 0)
	bulk := make([]*ent.ApiAuditLogCreate, 0, 5)
	for i := 0; i < 5; i++ {
		bulk = append(bulk, db.ApiAuditLog.Create().SetPath("/bulk").SetCreatedAt(old))
	}
	_, err := db.ApiAuditLog.CreateBulk(bulk...).Save(ctx)
	require.NoError(t, err)

	counts, err := repo.DeleteAuditLogsBefore(ctx, time.Now().AddDate(-1, 0, 0))
	require.NoError(t, err)
	require.EqualValues(t, 5, counts["api_audit_logs"], "5 条旧行应跨 3 批全部清完")

	count, err := db.ApiAuditLog.Query().Count(ctx)
	require.NoError(t, err)
	require.Zero(t, count)
}

// TestRetentionEmptyTablesNothingToDo 全空表清扫：零删除、无错误（首次运行的常态路径）。
func TestRetentionEmptyTablesNothingToDo(t *testing.T) {
	_, repo := newTestRetentionRepo(t, 0)
	ctx := newBackupTestSystemContext()

	counts, err := repo.DeleteAuditLogsBefore(ctx, time.Now())
	require.NoError(t, err)
	// 计数含全表白名单（值为 0 是常态），总量为零即"无事可做"
	var total int64
	for _, n := range counts {
		total += n
	}
	require.Zero(t, total, "全空表不应有任何删除")
}
