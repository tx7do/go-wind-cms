package data

import (
	"context"
	"database/sql"
	"fmt"
)

// 通知域「订阅并入路由规则」迁移（2026-12 批次）。
//
// 规则表从「一事件一行（event_type 全局唯一）」改为「一事件多行（(tenant_id, event_type)
// 普通索引，路由取首条平台优先）」；渠道表从「name 全局唯一」改为「(tenant_id, name) 唯一」。
// ent 的迁移只加不删，旧唯一索引必须在这里显式 DROP，否则多渠道扇出的第二行插不进去。
//
// 上游同款重构（go-wind-admin 9dfc6ebcb）还有「订阅行转规则行」与「渠道行 webhook 参数
// 回填规则行」两步：CMS 从未有过订阅实体，无需转换；渠道行 webhook 参数与规则行参数
// 各自独立（规则参数空 = sender 走渠道行遗留回退），无需回填。

// MigrateNotificationSubscriptionMerge 幂等迁移：删除两条被重构废止的旧唯一索引。
// 失败只告警不阻断启动（温和迁移原则：索引冲突只影响「同一事件配第二条规则」，
// 不影响既有投递）。挂点在 NotificationRuleService.init()（构造期、播种之前）。
func (r *NotificationRuleRepo) MigrateNotificationSubscriptionMerge(ctx context.Context) error {
	dialect := r.entClient.Driver().Dialect()
	db := r.entClient.DB()
	if db == nil {
		return fmt.Errorf("ent client has no underlying sql.DB")
	}

	if err := dropIndexIfExists(ctx, db, dialect, "notification_rules", "uidx_notification_rule_event_type"); err != nil {
		return fmt.Errorf("drop legacy rule event_type unique index: %w", err)
	}
	if err := dropIndexIfExists(ctx, db, dialect, "notification_channels", "uidx_notification_channel_name"); err != nil {
		return fmt.Errorf("drop legacy channel name unique index: %w", err)
	}
	return nil
}

// dropIndexIfExists 按方言删除索引：postgres/sqlite 用 DROP INDEX IF EXISTS，
// mysql 用 ALTER TABLE ... DROP INDEX（它没有 IF EXISTS，先查 information_schema）。
// 表/索引名是代码里的字面量而非用户输入，直接拼接没有注入面。
func dropIndexIfExists(ctx context.Context, db *sql.DB, dialect, table, index string) error {
	switch dialect {
	case "mysql", "mymysql":
		var count int
		if err := db.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM information_schema.statistics WHERE table_schema = DATABASE() AND table_name = ? AND index_name = ?`,
			table, index,
		).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			return nil
		}
		if _, err := db.ExecContext(ctx, fmt.Sprintf("ALTER TABLE `%s` DROP INDEX `%s`", table, index)); err != nil {
			return err
		}
		return nil
	default: // postgres / sqlite / pgx ...
		if _, err := db.ExecContext(ctx, fmt.Sprintf(`DROP INDEX IF EXISTS "%s"`, index)); err != nil {
			return err
		}
		return nil
	}
}
