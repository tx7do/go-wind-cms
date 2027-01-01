package data

import (
	"context"
	"fmt"
	"testing"

	"entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/ent"
	entPolicyEvaluationLog "go-wind-cms/app/core/service/internal/data/ent/policyevaluationlog"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

// newPolicyEvaluationLogRepoSqlite 用 enttest helper 构造一个可直接做 CRUD 的
// PolicyEvaluationLogRepo，逐字段复刻 NewPolicyEvaluationLogRepo 的初始化，再调用 init()。
func newPolicyEvaluationLogRepoSqlite(t *testing.T) *PolicyEvaluationLogRepo {
	t.Helper()
	repo := &PolicyEvaluationLogRepo{
		entClient: enttest.NewEntClientForTest(t),
		log:       testNopLogHelper(),
		mapper:    mapper.NewCopierMapper[permissionV1.PolicyEvaluationLog, ent.PolicyEvaluationLog](),
	}
	repo.init()
	return repo
}

// TestPolicyEvaluationLogRepoSqlite_Create 通过 repo.Create 写入一条含全部标量字段的
// 策略评估日志，ent client 直查断言各字段按请求落库。
func TestPolicyEvaluationLogRepoSqlite_Create(t *testing.T) {
	repo := newPolicyEvaluationLogRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	err := repo.Create(ctx, &permissionV1.CreatePolicyEvaluationLogRequest{
		Data: &permissionV1.PolicyEvaluationLog{
			TenantId:          trans.Ptr(int64(3)),
			UserId:            trans.Ptr(int64(12)),
			MembershipId:      trans.Ptr(int64(13)),
			PermissionId:      trans.Ptr(int64(14)),
			PolicyId:          trans.Ptr(int64(15)),
			RequestPath:       trans.Ptr("/sqlite/policy-eval/create"),
			RequestMethod:     trans.Ptr("POST"),
			Result:            trans.Ptr(false),
			EffectDetails:     trans.Ptr(`{"deny":"role_not_bound"}`),
			ScopeSql:          trans.Ptr("tenant_id = 3"),
			IpAddress:         trans.Ptr("10.0.0.6"),
			TraceId:           trans.Ptr("trace-sqlite-pel-create-1"),
			EvaluationContext: trans.Ptr(`{"roles":["r1"]}`),
			LogHash:           trans.Ptr("hash-sqlite-pel-create-1"),
			Signature:         []byte{0x0f},
		},
	})
	require.NoError(t, err, "repo.Create 写入 SQLite 应成功")

	rows, err := repo.entClient.Client().PolicyEvaluationLog.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1, "sys_policy_evaluation_logs 应有 1 条记录")
	row := rows[0]
	require.Equal(t, int64(3), *row.TenantID, "tenant_id 应按请求落库")
	require.Equal(t, int64(12), *row.UserID, "user_id 应按请求落库")
	require.Equal(t, int64(13), *row.MembershipID, "membership_id 应按请求落库")
	require.Equal(t, int64(14), *row.PermissionID, "permission_id 应按请求落库")
	require.Equal(t, int64(15), *row.PolicyID, "policy_id 应按请求落库")
	require.Equal(t, "/sqlite/policy-eval/create", *row.RequestPath, "request_path 应按请求落库")
	require.Equal(t, "POST", *row.RequestMethod, "request_method 应按请求落库")
	require.Equal(t, false, *row.Result, "result 应按请求落库")
	require.Equal(t, `{"deny":"role_not_bound"}`, *row.EffectDetails, "effect_details 应按请求落库")
	require.Equal(t, "tenant_id = 3", *row.ScopeSQL, "scope_sql 应按请求落库")
	require.Equal(t, "10.0.0.6", *row.IPAddress, "ip_address 应按请求落库")
	require.Equal(t, "trace-sqlite-pel-create-1", *row.TraceID, "trace_id 应按请求落库")
	require.Equal(t, `{"roles":["r1"]}`, *row.EvaluationContext, "evaluation_context 应按请求落库")
	require.Equal(t, "hash-sqlite-pel-create-1", *row.LogHash, "log_hash 应按请求落库")
	require.NotNil(t, row.Signature, "signature 应按请求落库")
	require.Equal(t, []byte{0x0f}, *row.Signature, "signature 应按请求落库")
}

// TestPolicyEvaluationLogRepoSqlite_ListFilterAndPaging 验证 List 的无过滤全量、
// request_path 列 contains 模糊搜索、id 列等值过滤与分页语义。
func TestPolicyEvaluationLogRepoSqlite_ListFilterAndPaging(t *testing.T) {
	repo := newPolicyEvaluationLogRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	for i, marker := range []string{"MARKERLAMBDA", "MARKERMU"} {
		require.NoError(t, repo.Create(ctx, &permissionV1.CreatePolicyEvaluationLogRequest{
			Data: &permissionV1.PolicyEvaluationLog{
				RequestPath:   trans.Ptr("/" + marker + "/path"),
				RequestMethod: trans.Ptr(fmt.Sprintf("list-pel-%d", i)),
			},
		}), "写入第 %d 行应成功", i)
	}

	rows, err := repo.entClient.Client().PolicyEvaluationLog.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	firstID := rows[0].ID
	secondID := rows[1].ID

	all, err := repo.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(2), all.Total, "无过滤时应统计全部 2 条")
	require.Len(t, all.Items, 2)

	filtered, err := repo.List(ctx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{
						Field:      "request_path",
						Op:         paginationV1.Operator_CONTAINS,
						ValueOneof: &paginationV1.FilterCondition_Value{Value: "MARKERLAMBDA"},
					},
				},
			},
		},
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), filtered.Total, "contains 过滤应只统计命中行")
	require.Len(t, filtered.Items, 1, "contains 过滤应只返回命中行")
	require.Contains(t, filtered.Items[0].GetRequestPath(), "MARKERLAMBDA", "命中行应为含标记的那条")

	byID, err := repo.List(ctx, &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_FilterExpr{
			FilterExpr: &paginationV1.FilterExpr{
				Type: paginationV1.ExprType_AND,
				Conditions: []*paginationV1.FilterCondition{
					{
						Field:      "id",
						Op:         paginationV1.Operator_EQ,
						ValueOneof: &paginationV1.FilterCondition_Value{Value: fmt.Sprintf("%d", secondID)},
					},
				},
			},
		},
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), byID.Total, "id 等值过滤应只统计目标行")
	require.Len(t, byID.Items, 1, "id 等值过滤应只返回目标行")
	require.Equal(t, secondID, byID.Items[0].GetId())

	page1, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(1)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), page1.Total, "分页时 Total 应仍为全量 2")
	require.Len(t, page1.Items, 1, "pageSize=1 第一页应只含 1 行")

	page2, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(2)),
		PageSize: trans.Ptr(uint32(1)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(2), page2.Total, "分页时 Total 应仍为全量 2")
	require.Len(t, page2.Items, 1, "pageSize=1 第二页应只含 1 行")
	require.ElementsMatch(t, []int64{firstID, secondID},
		[]int64{page1.Items[0].GetId(), page2.Items[0].GetId()}, "两页合并应覆盖全部行")
}

// TestPolicyEvaluationLogRepoSqlite_Get 验证 Get 按主键的命中与未命中。
func TestPolicyEvaluationLogRepoSqlite_Get(t *testing.T) {
	repo := newPolicyEvaluationLogRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	require.NoError(t, repo.Create(ctx, &permissionV1.CreatePolicyEvaluationLogRequest{
		Data: &permissionV1.PolicyEvaluationLog{
			RequestPath:   trans.Ptr("/sqlite/policy-eval/get"),
			RequestMethod: trans.Ptr("GET"),
		},
	}))

	rows, err := repo.entClient.Client().PolicyEvaluationLog.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	createdID := rows[0].ID

	got, err := repo.Get(ctx, &permissionV1.GetPolicyEvaluationLogRequest{
		QueryBy: &permissionV1.GetPolicyEvaluationLogRequest_Id{Id: createdID},
	})
	require.NoError(t, err, "按存在的 ID 查询应命中")
	require.Equal(t, createdID, got.GetId())
	require.Equal(t, "/sqlite/policy-eval/get", got.GetRequestPath(), "命中记录的 request_path 应与写入一致")
	require.Equal(t, "GET", got.GetRequestMethod(), "命中记录的 request_method 应与写入一致")

	_, err = repo.Get(ctx, &permissionV1.GetPolicyEvaluationLogRequest{
		QueryBy: &permissionV1.GetPolicyEvaluationLogRequest_Id{Id: 99999},
	})
	require.Error(t, err, "查询不存在的主键应返回错误")
}

// TestPolicyEvaluationLogRepoSqlite_CountAndIsExist 验证 Count 的带谓词/无谓词语义
// 与 IsExist 的命中/未命中。
func TestPolicyEvaluationLogRepoSqlite_CountAndIsExist(t *testing.T) {
	repo := newPolicyEvaluationLogRepoSqlite(t)
	ctx := enttest.NewSystemContext(context.Background())

	require.NoError(t, repo.Create(ctx, &permissionV1.CreatePolicyEvaluationLogRequest{
		Data: &permissionV1.PolicyEvaluationLog{
			RequestPath:   trans.Ptr("/a/count"),
			RequestMethod: trans.Ptr("GET"),
		},
	}))
	require.NoError(t, repo.Create(ctx, &permissionV1.CreatePolicyEvaluationLogRequest{
		Data: &permissionV1.PolicyEvaluationLog{
			RequestPath:   trans.Ptr("/b/count"),
			RequestMethod: trans.Ptr("POST"),
		},
	}))

	rows, err := repo.entClient.Client().PolicyEvaluationLog.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 2)
	createdID := rows[0].ID

	total, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 2, total, "无谓词 Count 应为全量 2")

	byID, err := repo.Count(ctx, []func(s *sql.Selector){entPolicyEvaluationLog.IDEQ(createdID)})
	require.NoError(t, err)
	require.Equal(t, 1, byID, "主键等值谓词应只命中 1 行")

	byMethod, err := repo.Count(ctx, []func(s *sql.Selector){entPolicyEvaluationLog.RequestMethodEQ("POST")})
	require.NoError(t, err)
	require.Equal(t, 1, byMethod, "request_method 等值谓词应只命中 1 行")

	exist, err := repo.IsExist(ctx, createdID)
	require.NoError(t, err)
	require.True(t, exist, "存在的主键 IsExist 应为 true")
	exist, err = repo.IsExist(ctx, 99999)
	require.NoError(t, err)
	require.False(t, exist, "不存在的主键 IsExist 应为 false")
}

