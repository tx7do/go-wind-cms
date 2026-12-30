package data

import (
	"context"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/ent/api"
	"go-wind-cms/app/core/service/internal/data/ent/permissionapi"
	"go-wind-cms/app/core/service/internal/data/ent/permissionpolicy"
	"go-wind-cms/app/core/service/internal/data/ent/policyevaluationlog"
	"go-wind-cms/app/core/service/internal/data/ent/predicate"
	"go-wind-cms/app/core/service/internal/data/ent/role"
	"go-wind-cms/app/core/service/internal/data/ent/rolepermission"

	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
)

type PolicyEvaluationLogRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper *mapper.CopierMapper[permissionV1.PolicyEvaluationLog, ent.PolicyEvaluationLog]

	repository *entCrud.Repository[
		ent.PolicyEvaluationLogQuery, ent.PolicyEvaluationLogSelect,
		ent.PolicyEvaluationLogCreate, ent.PolicyEvaluationLogCreateBulk,
		ent.PolicyEvaluationLogUpdate, ent.PolicyEvaluationLogUpdateOne,
		ent.PolicyEvaluationLogDelete,
		predicate.PolicyEvaluationLog,
		permissionV1.PolicyEvaluationLog, ent.PolicyEvaluationLog,
	]
}

func NewPolicyEvaluationLogRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *PolicyEvaluationLogRepo {
	repo := &PolicyEvaluationLogRepo{
		log:       ctx.NewLoggerHelper("policy-evaluation-log/repo/core-service"),
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[permissionV1.PolicyEvaluationLog, ent.PolicyEvaluationLog](),
	}

	repo.init()

	return repo
}

func (r *PolicyEvaluationLogRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.PolicyEvaluationLogQuery, ent.PolicyEvaluationLogSelect,
		ent.PolicyEvaluationLogCreate, ent.PolicyEvaluationLogCreateBulk,
		ent.PolicyEvaluationLogUpdate, ent.PolicyEvaluationLogUpdateOne,
		ent.PolicyEvaluationLogDelete,
		predicate.PolicyEvaluationLog,
		permissionV1.PolicyEvaluationLog, ent.PolicyEvaluationLog,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())
}

func (r *PolicyEvaluationLogRepo) Count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error) {
	builder := r.entClient.Client().PolicyEvaluationLog.Query()
	if len(whereCond) != 0 {
		builder.Modify(whereCond...)
	}

	count, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf("query count failed: %s", err.Error())
		return 0, permissionV1.ErrorInternalServerError("query count failed")
	}

	return count, nil
}

func (r *PolicyEvaluationLogRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.ListPolicyEvaluationLogResponse, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().PolicyEvaluationLog.Query()

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &permissionV1.ListPolicyEvaluationLogResponse{Total: 0, Items: nil}, nil
	}

	return &permissionV1.ListPolicyEvaluationLogResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

func (r *PolicyEvaluationLogRepo) IsExist(ctx context.Context, id int64) (bool, error) {
	exist, err := r.entClient.Client().PolicyEvaluationLog.Query().
		Where(policyevaluationlog.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return false, permissionV1.ErrorInternalServerError("query exist failed")
	}
	return exist, nil
}

func (r *PolicyEvaluationLogRepo) Get(ctx context.Context, req *permissionV1.GetPolicyEvaluationLogRequest) (*permissionV1.PolicyEvaluationLog, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().PolicyEvaluationLog.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *permissionV1.GetPolicyEvaluationLogRequest_Id:
		whereCond = append(whereCond, policyevaluationlog.IDEQ(req.GetId()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}

	return dto, err
}

func (r *PolicyEvaluationLogRepo) Create(ctx context.Context, req *permissionV1.CreatePolicyEvaluationLogRequest) error {
	if req == nil || req.Data == nil {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().PolicyEvaluationLog.
		Create().
		SetNillableTenantID(req.Data.TenantId).
		SetUserID(req.Data.GetUserId()).
		SetMembershipID(req.Data.GetMembershipId()).
		SetPermissionID(req.Data.GetPermissionId()).
		SetNillablePolicyID(req.Data.PolicyId).
		SetNillableRequestPath(req.Data.RequestPath).
		SetNillableRequestMethod(req.Data.RequestMethod).
		SetNillableResult(req.Data.Result).
		SetNillableEffectDetails(req.Data.EffectDetails).
		SetNillableScopeSQL(req.Data.ScopeSql).
		SetIPAddress(req.Data.GetIpAddress()).
		SetNillableTraceID(req.Data.TraceId).
		SetNillableEvaluationContext(req.Data.EvaluationContext).
		SetNillableLogHash(req.Data.LogHash).
		SetSignature(req.Data.Signature).
		SetCreatedAt(time.Now())

	err := builder.Exec(ctx)
	if err != nil {
		r.log.Errorf("insert policy evaluation log failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("insert policy evaluation log failed")
	}

	return err
}

// ResolvePermissionPolicyByRoute 按路由反查权限点与策略：角色码+路径+方法 →
// sys_permission_apis（路径方法快照）→ 校验角色经 sys_role_permissions 持有该
// 权限 → sys_permission_policies 首条（eval_order 升序）。评估埋点的 enrichment：
// 全程 best-effort，任何一步未命中返回 0/0，不报错。
func (r *PolicyEvaluationLogRepo) ResolvePermissionPolicyByRoute(ctx context.Context, roleCode, path, method string) (permissionID int64, policyID int64) {
	if roleCode == "" || path == "" || method == "" {
		return 0, 0
	}
	client := r.entClient.Client()

	// CMS 形态与上游不同：path/method 存在 sys_apis（Api 实体），PermissionApi
	// 是 (permission_id, api_id) 关联表。先按路由找 API，再经关联表取权限点。
	// 方法形态：接口同步存的是 openapi 小写，请求侧传入多为大写——三种形态
	// 各试一查，命中即止（评估埋点，不值得为排序做 OR 谓词）。
	var apiRow *ent.Api
	var err error
	for _, m := range []string{method, strings.ToUpper(method), strings.ToLower(method)} {
		apiRow, err = client.Api.Query().
			Where(api.PathEQ(path), api.MethodEQ(m)).
			First(ctx)
		if err == nil {
			break
		}
		if ent.IsNotFound(err) {
			continue
		}
		return 0, 0
	}
	if apiRow == nil || err != nil || apiRow.ID == 0 {
		return 0, 0
	}

	// CMS 的 permission_api 是多对多（一个 API 可挂多个权限点）：取该 API 的
	// 全部权限点，返回该角色实际持有的第一个（上游是单行直取，语义等价——
	// 都是"这个路由经这个角色命中了哪个权限点"）。
	pas, err := client.PermissionApi.Query().
		Where(permissionapi.APIIDEQ(apiRow.ID)).
		All(ctx)
	if err != nil {
		return 0, 0
	}

	// 校验该角色确实持有其中某个权限（经 sys_role_permissions）
	roleID, err := client.Role.Query().
		Where(role.CodeEQ(roleCode)).
		FirstID(ctx)
	if err != nil {
		return 0, 0
	}

	for _, pa := range pas {
		if pa.PermissionID == nil {
			continue
		}
		candidate := *pa.PermissionID
		held, err := client.RolePermission.Query().
			Where(rolepermission.RoleIDEQ(roleID), rolepermission.PermissionIDEQ(candidate)).
			Exist(ctx)
		if err != nil || !held {
			continue
		}
		permissionID = candidate

		policyID, err = client.PermissionPolicy.Query().
			Where(permissionpolicy.PermissionIDEQ(permissionID)).
			Order(ent.Asc(permissionpolicy.FieldEvalOrder)).
			FirstID(ctx)
		if err != nil {
			return permissionID, 0
		}
		return permissionID, policyID
	}
	return 0, 0
}
