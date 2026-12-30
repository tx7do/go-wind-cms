package data

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-cms/app/core/service/internal/data/ent"
)

// auditRetentionTable 物理表白名单条目（逻辑名 + ent 迁移生成的物理表名）。
type auditRetentionTable struct {
	name     string
	physical string
}

// auditRetentionTables 纳入保留期清扫的审计日志表（物理表名走固定白名单，无注入面）。
// 与备份导出集的审计六张一一对应（backup_repo.go）——先备份后清扫：行被删除时
// 已被多轮备份覆盖，两边互补构成等保"审计记录保护"的闭环。
var auditRetentionTables = []auditRetentionTable{
	{"api_audit_logs", "sys_api_audit_logs"},
	{"login_audit_logs", "sys_login_audit_logs"},
	{"data_access_audit_logs", "sys_data_access_audit_logs"},
	{"permission_audit_logs", "sys_permission_audit_logs"},
	{"policy_evaluation_logs", "sys_policy_evaluation_logs"},
	{"operation_audit_logs", "sys_operation_audit_logs"},
}

// AuditLogRetentionRepo 审计日志保留期清扫仓库：分批删除超过保留期的审计行。
//
// 走原生 SQL 而非 ent builder：ent 不支持带 LIMIT 的批量 DELETE，而一次性删除
// 可能达百万行的日志表会把事务与锁拖长——按批删除保持每批事务短小、可中断
// （task 重试幂等：已删的行不会再来）。直接持有 entClient 的 db，与 BackupRepo 同款分层。
type AuditLogRetentionRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper
	// batchSize 每批删除行数；零值用默认。导出为字段仅为单测可把批调小验证分批语义。
	batchSize int
}

// auditLogDeleteBatchSize 默认每批删除行数。
const auditLogDeleteBatchSize = 5000

// NewAuditLogRetentionRepo 创建审计日志保留期清扫仓库。
func NewAuditLogRetentionRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *AuditLogRetentionRepo {
	return &AuditLogRetentionRepo{
		entClient: entClient,
		log:       ctx.NewLoggerHelper("audit-retention/repo/core-service"),
	}
}

// IsConfigured 返回清扫所需依赖（ent client）是否就绪。
func (r *AuditLogRetentionRepo) IsConfigured() bool {
	return r != nil && r.entClient != nil
}

// DeleteAuditLogsBefore 删除全部审计表中 created_at 早于 cutoff 的行，返回各表删除行数。
//
// 单表失败不阻断其余表（维护任务，能清多少清多少，失败随 error 上抛由 asynq
// 重试——重试幂等，已删行不会重复计）。created_at 走 CreatedAt mixin 的全局
// 索引（如 sys_api_audit_logs 的 idx_sys_api_audit_logs_created_at），范围扫描有索引可用。
func (r *AuditLogRetentionRepo) DeleteAuditLogsBefore(ctx context.Context, cutoff time.Time) (map[string]int64, error) {
	db := r.entClient.DB()
	batch := r.batchSize
	if batch <= 0 {
		batch = auditLogDeleteBatchSize
	}

	counts := make(map[string]int64, len(auditRetentionTables))
	var errs []error
	for _, t := range auditRetentionTables {
		total, err := r.deleteTableBefore(ctx, db, t.physical, cutoff, batch)
		if err != nil {
			r.log.Errorf("audit-retention: delete table %q failed: %s", t.physical, err.Error())
			errs = append(errs, fmt.Errorf("delete table %q failed: %w", t.name, err))
			continue
		}
		counts[t.name] = total
		if total > 0 {
			r.log.Infof("audit-retention: table %q purged %d rows", t.physical, total)
		}
	}

	if len(errs) > 0 {
		return counts, errs[0]
	}
	return counts, nil
}

// deleteTableBefore 分批删除单表中 created_at < cutoff 的行，返回删除总数。
// 批次语义：每批按子查询 LIMIT 取 batch 行再删（对 PostgreSQL/SQLite 通用），
// 删到不足一批为止——并发写入的行留待下一轮周期任务。
func (r *AuditLogRetentionRepo) deleteTableBefore(ctx context.Context, db *sql.DB, physical string, cutoff time.Time, batch int) (int64, error) {
	var total int64
	for {
		res, err := db.ExecContext(ctx,
			`DELETE FROM "`+physical+`" WHERE id IN (SELECT id FROM "`+physical+`" WHERE created_at < ? LIMIT ?)`,
			cutoff, batch)
		if err != nil {
			return total, fmt.Errorf("delete batch from %q failed: %w", physical, err)
		}
		affected, err := res.RowsAffected()
		if err != nil {
			return total, fmt.Errorf("rows affected of %q failed: %w", physical, err)
		}
		total += affected
		if affected < int64(batch) {
			return total, nil
		}
	}
}
