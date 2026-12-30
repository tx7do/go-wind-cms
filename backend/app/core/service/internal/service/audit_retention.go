package service

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	appViewer "go-wind-cms/pkg/entgo/viewer"
	"go-wind-cms/pkg/task"
)

// auditLogRetentionEnv 审计日志保留期环境变量（天）。
// 与 BACKUP_RETENTION_DAYS 同款运维面约定：清理策略与部署形态（磁盘/表容量）
// 强相关而与业务租户无关，故走环境变量而非配置表；非正值（0/负数）显式关闭
// 清扫——运维显式关掉比悄悄清空更安全。
const auditLogRetentionEnv = "AUDIT_LOG_RETENTION_DAYS"

// auditLogRetentionDefault 审计日志保留期默认值（天）。
//
// 365 而非贴线 180：《网络安全法》第 21 条要求网络日志留存不少于六个月，
// 贴线裁剪（180 天≈5.9 个月）会在边界上越线，默认取一年留足余量；
// 超过一年的留痕走备份对象（BACKUP_RETENTION_DAYS 30 天）之外的口径由运维自决。
const auditLogRetentionDefault = 365

// parseAuditLogRetentionDays 解析保留期环境变量；未设/非法回默认 365。
// 非正值（0/负数）原样返回，视为"关闭清扫"。
func parseAuditLogRetentionDays(raw string) int {
	if raw == "" {
		return auditLogRetentionDefault
	}
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return auditLogRetentionDefault
	}
	return v
}

// AsyncAuditRetentionSweep 审计日志保留期清扫 worker（每日 04:23 周期任务）。
//
// 分批删除六张审计日志表中超过保留期的行（表集与批次语义见
// AuditLogRetentionRepo）。与备份任务互补：等保"审计记录保护/定期备份"由
// 备份工具链承担，本清扫只负责给大体量日志表设界——行被删除前已被多轮
// hourly 备份覆盖。单表失败不阻断其余表，整体失败随 error 上抛交给 asynq
// 重试（重试幂等）。系统级常驻任务，不进 sys_tasks。
func (s *TaskService) AsyncAuditRetentionSweep(taskType string, _ *task.AuditRetentionSweepTaskData) error {
	if s.auditLogRetentionRepo == nil || !s.auditLogRetentionRepo.IsConfigured() {
		return fmt.Errorf("audit retention dependencies not configured (auditLogRetentionRepo is nil)")
	}

	days := parseAuditLogRetentionDays(os.Getenv(auditLogRetentionEnv))
	if days <= 0 {
		s.log.Infof("audit retention sweep: disabled (%s<=%d)", auditLogRetentionEnv, days)
		return nil
	}

	// SystemViewer 旁路：清扫跨租户全量（与备份任务同款；repo 走原生 SQL，
	// viewer 不参与过滤，仅保持任务链上下文形状一致）。
	ctx := appViewer.NewSystemViewerContext(context.Background())

	cutoff := time.Now().AddDate(0, 0, -days)
	counts, err := s.auditLogRetentionRepo.DeleteAuditLogsBefore(ctx, cutoff)
	if err != nil {
		return err
	}
	s.log.Infof("audit retention sweep [%s]: purged %v (retention=%dd)", taskType, counts, days)
	return nil
}
