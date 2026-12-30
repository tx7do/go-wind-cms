package server

import (
	"context"
	"strings"

	"github.com/go-kratos/kratos/v2/middleware"
	"github.com/tx7do/go-utils/trans"

	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"

	sqlutil "github.com/tx7do/go-utils/sqlutil"

	"github.com/tx7do/go-crud/viewer"

	appViewer "go-wind-cms/pkg/entgo/viewer"

	"go-wind-cms/pkg/audit"

	"go-wind-cms/app/core/service/internal/data"
)

// AuditAccumulatorMiddleware 数据访问审计的 core 侧落库中间件。
//
// CMS 与上游单体的架构差异：SQL 在 core 执行、审计中间件在 admin BFF——
// ctx 累加器过不了 gRPC 边界，故 SQL 捕获（audit.Driver 包装 ent 驱动）与
// 落库整体下沉 core：pre-handler 种累加器，handler 内每条 SQL 进累加器
//（操作者身份由链路上游 ent.Server 从 OperatorMetadata 注入 viewer），
// post-handler 在 SinkKey+SystemViewer+脱钩 ctx 下逐事件组行落本地 repo
//（零 gRPC hop；SinkKey 短路审计表自身 INSERT 的再采集）。
type AuditAccumulatorMiddleware struct {
	repo *data.DataAccessAuditLogRepo
}

func NewAuditAccumulatorMiddleware(repo *data.DataAccessAuditLogRepo) *AuditAccumulatorMiddleware {
	return &AuditAccumulatorMiddleware{repo: repo}
}

func (m *AuditAccumulatorMiddleware) Name() string {
	return "AuditAccumulatorMiddleware"
}

// accessTypeFromSQL 取 SQL 首词映射 AccessType。
func accessTypeFromSQL(sqlText string) auditV1.DataAccessAuditLog_AccessType {
	s := strings.TrimSpace(sqlText)
	if s == "" {
		return auditV1.DataAccessAuditLog_ACCESS_TYPE_UNSPECIFIED
	}
	head := s
	if i := strings.IndexByte(s, ' '); i > 0 {
		head = s[:i]
	}
	switch strings.ToUpper(head) {
	case "SELECT":
		return auditV1.DataAccessAuditLog_SELECT
	case "INSERT":
		return auditV1.DataAccessAuditLog_INSERT
	case "UPDATE":
		return auditV1.DataAccessAuditLog_UPDATE
	case "DELETE":
		return auditV1.DataAccessAuditLog_DELETE
	default:
		return auditV1.DataAccessAuditLog_ACCESS_TYPE_UNSPECIFIED
	}
}

// Middleware 返回 kratos 中间件。挂在 ent.Server() 之后：handler 阶段 viewer
// 已按 OperatorMetadata 注入，操作者从这里取。
func (m *AuditAccumulatorMiddleware) Middleware() middleware.Middleware {
	return func(handler middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			// pre-handler 植入累加器：handler 内 ent 驱动执行的每条 SQL append 进来
			var events []audit.AuditEvent
			ctx = context.WithValue(ctx, audit.AccumulatorKey(), &events)

			reply, err := handler(ctx, req)

			if len(events) == 0 || m.repo == nil {
				return reply, err
			}

			// 操作者：ent.Server 已注入 viewer（未认证/系统上下文 = 0；匿名公开请求
			// 的 AnonymousTenantViewer 带 Host 解析出的租户）
			userId, tenantId := int64(0), int64(0)
			if vc, ok := viewer.FromContext(ctx); ok && vc != nil {
				userId, tenantId = vc.UserID(), vc.TenantID()
			}

			// 落库 ctx 三件套：脱钩（请求 ctx 可能被取消——历史"context canceled"
			// 丢过整批行）+ SinkKey（审计表自身 INSERT 不再被驱动采集）+ SystemViewer
			//（无租户过滤；行归属由 DTO 的 tenant_id 携带）
			sinkCtx := context.WithValue(context.Background(), audit.SinkKey(), true)
			sinkCtx = appViewer.NewSystemViewerContext(sinkCtx)

			for _, ev := range events {
				rec := &auditV1.DataAccessAuditLog{}
				rec.SqlText = trans.Ptr(ev.SqlText)
				rec.SqlDigest = trans.Ptr(ev.SqlDigest)
				rec.LatencyMs = trans.Ptr(uint32(ev.Latency))
				rec.DataSource = trans.Ptr(ev.Dialect)
				rec.AccessType = trans.Ptr(accessTypeFromSQL(ev.SqlText))
				// affected_rows 仅在真实取到时落库；-1 转 uint32 会溢出成 4294967295
				if ev.AffectedRows >= 0 {
					rec.AffectedRows = trans.Ptr(uint32(ev.AffectedRows))
				}
				rec.DataMasked = trans.Ptr(ev.DataMasked)
				rec.MaskingRules = trans.Ptr(ev.MaskingRules)
				// 从脱敏 SQL 提取被访问表名（多表斜杠连接），首表映射数据分类
				if tables := sqlutil.ExtractTables(ev.SqlText); len(tables) > 0 {
					rec.TableName = trans.Ptr(strings.Join(tables, "/"))
					rec.DataCategory = trans.Ptr(audit.ClassifyTable(tables[0]))
				}
				rec.Success = trans.Ptr(err == nil)
				rec.UserId = trans.Ptr(userId)
				rec.TenantId = trans.Ptr(tenantId)
				_ = m.repo.Create(sinkCtx, &auditV1.CreateDataAccessAuditLogRequest{Data: rec})
			}

			return reply, err
		}
	}
}
