package task

// 审计日志保留期清扫任务。
//
// 与 post.scheduled.sweep 等兜底扫描同款：系统级常驻周期任务（cron 见下），
// 不进 sys_tasks（任务管理页不可见不可停）。订阅与周期注册必须同生共死，
// 缺任一行任务即静默丢失（前缀兜底/handler not found 事故先例，见 AGENTS.md）。
//
// 命名遵守前缀路由约定：audit.retention.sweep 与现有任务类型互不为前缀。
const AuditRetentionSweepTaskType = "audit.retention.sweep"

// AuditRetentionSweepCronSpec 每日 04:23 低峰清扫。
// 避开既有夜间任务：03:00 备份、03:17 内容健康度、04:44 搜索全量重索引。
const AuditRetentionSweepCronSpec = "23 4 * * *"

// AuditRetentionSweepTaskData 周期任务载荷（无参数，与其它 sweep 同款空结构）。
type AuditRetentionSweepTaskData struct{}
