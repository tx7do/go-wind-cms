package data

import (
	"context"
	"strconv"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	paginationFilter "github.com/tx7do/go-crud/pagination/filter"

	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/ent/permission"
	"go-wind-cms/app/core/service/internal/data/ent/predicate"

	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"

	"go-wind-cms/pkg/constants"
	"github.com/tx7do/go-utils/sliceutil"
)

type PermissionRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper          *mapper.CopierMapper[permissionV1.Permission, ent.Permission]
	statusConverter *mapper.EnumTypeConverter[permissionV1.Permission_Status, permission.Status]

	repository *entCrud.Repository[
		ent.PermissionQuery, ent.PermissionSelect,
		ent.PermissionCreate, ent.PermissionCreateBulk,
		ent.PermissionUpdate, ent.PermissionUpdateOne,
		ent.PermissionDelete,
		predicate.Permission,
		permissionV1.Permission, ent.Permission,
	]

	permissionApiRepo  *PermissionApiRepo
	permissionMenuRepo *PermissionMenuRepo
	rolePermissionRepo *RolePermissionRepo
}

func NewPermissionRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
	permissionApiRepo *PermissionApiRepo,
	permissionMenuRepo *PermissionMenuRepo,
	rolePermissionRepo *RolePermissionRepo,
) *PermissionRepo {
	repo := &PermissionRepo{
		log:       ctx.NewLoggerHelper("permission/repo/core-service"),
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[permissionV1.Permission, ent.Permission](),
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.Permission_Status, permission.Status](
			permissionV1.Permission_Status_name, permissionV1.Permission_Status_value,
		),
		permissionApiRepo:  permissionApiRepo,
		permissionMenuRepo: permissionMenuRepo,
		rolePermissionRepo: rolePermissionRepo,
	}

	repo.init()

	return repo
}

func (r *PermissionRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.PermissionQuery, ent.PermissionSelect,
		ent.PermissionCreate, ent.PermissionCreateBulk,
		ent.PermissionUpdate, ent.PermissionUpdateOne,
		ent.PermissionDelete,
		predicate.Permission,
		permissionV1.Permission, ent.Permission,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.statusConverter.NewConverterPair())
}

func (r *PermissionRepo) Count(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.CountPermissionResponse, error) {
	builder := r.entClient.Client().Permission.Query()

	if req != nil {
		whereSelectors, _, err := r.repository.BuildListSelectorWithPaging(builder, req)
		if err != nil {
			return nil, err
		}
		if len(whereSelectors) != 0 {
			builder.Modify(whereSelectors...)
		}
	}

	count, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf("query permission count failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query permission count failed")
	}

	return &permissionV1.CountPermissionResponse{
		Count: int64(count),
	}, nil
}

func clearFilterExprByFieldNames(expr *paginationV1.FilterExpr, fieldName string) {
	if expr == nil {
		return
	}

	for i := len(expr.GetConditions()) - 1; i >= 0; i-- {
		cond := expr.GetConditions()[i]
		if cond.GetField() == fieldName {
			expr.Conditions = append(expr.Conditions[:i], expr.Conditions[i+1:]...)
		}
	}

	for _, subExpr := range expr.GetGroups() {
		clearFilterExprByFieldNames(subExpr, fieldName)
	}
}

func (r *PermissionRepo) List(ctx context.Context, req *paginationV1.PagingRequest, limitPermissionIDs []uint32) (*permissionV1.ListPermissionResponse, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Permission.Query()

	if len(limitPermissionIDs) > 0 {
		filterExpr, err := paginationFilter.ConvertFilterByPagingRequest(req)
		if err != nil {
			return nil, err
		}
		if filterExpr != nil {
			clearFilterExprByFieldNames(filterExpr, "id")
			req.FilteringType = &paginationV1.PagingRequest_FilterExpr{FilterExpr: filterExpr}
		}

		var strIDs []string
		for _, id := range limitPermissionIDs {
			strIDs = append(strIDs, strconv.FormatInt(int64(id), 10))
		}

		condition := &paginationV1.FilterCondition{
			Field:  "id",
			Op:     paginationV1.Operator_IN,
			Values: strIDs,
		}

		if req.FilteringType == nil {
			req.FilteringType = &paginationV1.PagingRequest_FilterExpr{
				FilterExpr: &paginationV1.FilterExpr{
					Type: paginationV1.ExprType_AND,
					Conditions: []*paginationV1.FilterCondition{
						condition,
					},
				},
			}
		} else {
			req.GetFilterExpr().Conditions = append(req.GetFilterExpr().GetConditions(), condition)
		}
	}

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &permissionV1.ListPermissionResponse{Total: 0, Items: nil}, nil
	}

	hasMenuID := hasPath("menu_id", req.GetFieldMask())
	hasApiID := hasPath("api_id", req.GetFieldMask())

	for _, dto := range ret.Items {
		if hasMenuID {
			menuIDs, err := r.permissionMenuRepo.ListMenuIDs(ctx, []int64{dto.GetId()})
			if err != nil {
				return nil, err
			}
			dto.MenuIds = menuIDs
		}
		if hasApiID {
			apiIDs, err := r.permissionApiRepo.ListApiIDs(ctx, []int64{dto.GetId()})
			if err != nil {
				return nil, err
			}
			dto.ApiIds = apiIDs
		}
	}

	return &permissionV1.ListPermissionResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

// GetPermissionCodesByIDs 通过权限ID列表获取权限代码列表
func (r *PermissionRepo) GetPermissionCodesByIDs(ctx context.Context, ids []int64) ([]string, error) {
	q := r.entClient.Client().Permission.Query().
		Where(
			permission.IDIn(ids...),
		)

	codes, err := q.
		Select(permission.FieldCode).
		Strings(ctx)
	if err != nil {
		r.log.Errorf("query permission codes by ids failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query permission codes by ids failed")
	}
	return codes, nil
}

// GetPermissionIDsByCodes 通过权限代码列表获取权限ID列表
func (r *PermissionRepo) GetPermissionIDsByCodes(ctx context.Context, codes []string) ([]int64, error) {
	q := r.entClient.Client().Permission.Query().
		Where(
			permission.CodeIn(codes...),
		)

	intIDs, err := q.
		Select(permission.FieldID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("query permission ids by codes failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query permission ids by codes failed")
	}
	ids := make([]int64, len(intIDs))
	for i, v := range intIDs {
		ids[i] = int64(v)
	}
	return ids, nil
}

// GetPermissionIDsByCodesWithTx 通过权限代码列表获取权限ID列表
func (r *PermissionRepo) GetPermissionIDsByCodesWithTx(ctx context.Context, tx *ent.Tx, codes []string) ([]int64, error) {
	q := tx.Permission.Query().
		Where(
			permission.CodeIn(codes...),
		)

	intIDs, err := q.
		Select(permission.FieldID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("query permission ids by codes failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query permission ids by codes failed")
	}
	ids := make([]int64, len(intIDs))
	for i, v := range intIDs {
		ids[i] = int64(v)
	}
	return ids, nil
}

// IsExist 检查 Permission 是否存在
func (r *PermissionRepo) IsExist(ctx context.Context, id int64) (bool, error) {
	exist, err := r.entClient.Client().Permission.Query().
		Where(permission.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return false, permissionV1.ErrorInternalServerError("query exist failed")
	}
	return exist, nil
}

// Get 获取 Permission
func (r *PermissionRepo) Get(ctx context.Context, req *permissionV1.GetPermissionRequest) (*permissionV1.Permission, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Permission.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *permissionV1.GetPermissionRequest_Id:
		whereCond = append(whereCond, permission.IDEQ(req.GetId()))
	case *permissionV1.GetPermissionRequest_Code:
		whereCond = append(whereCond, permission.CodeEQ(req.GetCode()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}

	if hasPath("api_id", req.GetViewMask()) {
		apiIDs, err := r.permissionApiRepo.ListApiIDs(ctx, []int64{dto.GetId()})
		if err != nil {
			return nil, err
		}
		dto.ApiIds = apiIDs
	}
	if hasPath("menu_id", req.GetViewMask()) {
		menuIDs, err := r.permissionMenuRepo.ListMenuIDs(ctx, []int64{dto.GetId()})
		if err != nil {
			return nil, err
		}
		dto.MenuIds = menuIDs
	}

	return dto, err
}

func hasPath(path string, fieldMask *fieldmaskpb.FieldMask) bool {
	if fieldMask == nil {
		return true
	}
	for _, p := range fieldMask.GetPaths() {
		if path == p {
			return true
		}
	}
	return false
}

// Create 创建 Permission
func (r *PermissionRepo) Create(ctx context.Context, req *permissionV1.CreatePermissionRequest) error {
	if req == nil || req.Data == nil {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.newPermissionCreate(req.Data)

	var entity *ent.Permission
	var err error
	if entity, err = builder.Save(ctx); err != nil {
		r.log.Errorf("insert permission failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("insert permission failed")
	}

	if len(req.Data.ApiIds) > 0 {
		if err = r.permissionApiRepo.AssignApis(ctx, entity.ID, req.Data.GetApiIds()); err != nil {
			return err
		}
	}
	if len(req.Data.MenuIds) > 0 {
		if err = r.permissionMenuRepo.AssignMenus(ctx, entity.ID, req.Data.GetMenuIds()); err != nil {
			return err
		}
	}

	return nil
}

// BatchCreate 批量创建 Permission
func (r *PermissionRepo) BatchCreate(ctx context.Context, permissions []*permissionV1.Permission) (err error) {
	if len(permissions) == 0 {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

	var permissionCreates []*ent.PermissionCreate
	for _, perm := range permissions {
		pc := r.newPermissionCreate(perm)
		permissionCreates = append(permissionCreates, pc)
	}

	builder := r.entClient.Client().Permission.CreateBulk(permissionCreates...)

	var entities []*ent.Permission
	if entities, err = builder.Save(ctx); err != nil {
		r.log.Errorf("batch insert permissions failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("batch insert permissions failed")
	}

	for i, perm := range permissions {
		entity := entities[i]

		if err = r.permissionApiRepo.AssignApis(ctx, entity.ID, perm.GetApiIds()); err != nil {
			return err
		}

		if err = r.permissionMenuRepo.AssignMenus(ctx, entity.ID, perm.GetMenuIds()); err != nil {
			return err
		}
	}

	return nil
}

// newPermissionCreate 创建 Permission Create 构造器
func (r *PermissionRepo) newPermissionCreate(permission *permissionV1.Permission) *ent.PermissionCreate {
	builder := r.entClient.Client().Permission.Create().
		SetName(permission.GetName()).
		SetCode(permission.GetCode()).
		SetNillableStatus(r.statusConverter.ToEntity(permission.Status)).
		SetNillableDescription(permission.Description).
		SetNillableGroupID(permission.GroupId).
		SetNillableCreatedBy(permission.CreatedBy).
		SetCreatedAt(time.Now())

	if permission.Id != nil {
		builder.SetID(permission.GetId())
	}

	return builder
}

// Update 更新 Permission
func (r *PermissionRepo) Update(ctx context.Context, req *permissionV1.UpdatePermissionRequest) error {
	if req == nil || req.Data == nil {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

	// 如果不存在则创建
	if req.GetAllowMissing() {
		exist, err := r.IsExist(ctx, req.GetId())
		if err != nil {
			return err
		}
		if !exist {
			createReq := &permissionV1.CreatePermissionRequest{Data: req.Data}
			createReq.Data.CreatedBy = createReq.Data.UpdatedBy
			createReq.Data.UpdatedBy = nil
			return r.Create(ctx, createReq)
		}
	}

	// 剔除关联字段：api_ids / menu_ids 是关联表字段，并非 sys_permissions 表的列。
	// 若保留在 updateMask 中，当其值为空时会被当作 nil 字段生成 SET api_ids=NULL 的 SQL，触发列不存在错误。
	// 关联关系由下方的 AssignApis / AssignMenus 单独维护。
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = sliceutil.FilterBlacklist(req.UpdateMask.GetPaths(), []string{
			"api_ids", "menu_ids",
		})
	}

	builder := r.entClient.Client().Permission.UpdateOneID(req.GetId())
	// 租户作用域：仅更新本租户权限，避免跨租户改他人数据（按 hasTenant 条件加）
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		builder.Where(permission.TenantIDEQ(tid))
	}
	callerUserID, hasUser := viewerUserIDFromContext(ctx)
	perm, err := r.repository.UpdateOne(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *permissionV1.Permission) {
			builder.
				SetNillableName(req.Data.Name).
				SetNillableCode(req.Data.Code).
				SetNillableGroupID(req.Data.GroupId).
				SetNillableStatus(r.statusConverter.ToEntity(req.Data.Status)).
				SetNillableDescription(req.Data.Description).
				SetUpdatedAt(time.Now())

			// updated_by 强制取调用者身份，保证审计归属真实，忽略客户端值
			if hasUser {
				builder.SetUpdatedBy(callerUserID)
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(permission.FieldID, req.GetId()))
		},
	)
	if err != nil {
		return err
	}

	if err = r.permissionApiRepo.AssignApis(ctx, perm.GetId(), req.Data.GetApiIds()); err != nil {
		return err
	}

	if err = r.permissionMenuRepo.AssignMenus(ctx, perm.GetId(), req.Data.GetMenuIds()); err != nil {
		return err
	}

	return nil
}

// Delete 删除 Permission
func (r *PermissionRepo) Delete(ctx context.Context, req *permissionV1.DeletePermissionRequest) (err error) {
	if req == nil {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

	// 先解析受影响的权限 ID（用于级联清理），解析阶段使用非事务读
	var permissionIDs []int64
	switch req.QueryBy.(type) {
	default:
	case *permissionV1.DeletePermissionRequest_Id:
		permissionIDs = append(permissionIDs, req.GetId())

	case *permissionV1.DeletePermissionRequest_Code:
		codeQuery := r.entClient.Client().Permission.Query().Where(permission.CodeEQ(req.GetCode()))
		// 租户作用域：仅解析本租户权限，避免按 code 跨租户级联删他人关联（按 hasTenant 条件加）
		if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
			codeQuery.Where(permission.TenantIDEQ(tid))
		}
		permissionIDs, err = codeQuery.IDs(ctx)
		if err != nil {
			r.log.Errorf("get permission ids by code failed: %s", err.Error())
			return permissionV1.ErrorInternalServerError("get permission ids by code failed")
		}

	case *permissionV1.DeletePermissionRequest_GroupId:
		groupQuery := r.entClient.Client().Permission.Query().Where(permission.GroupIDEQ(req.GetGroupId()))
		// 租户作用域：仅解析本租户权限，避免按 group 跨租户级联删他人关联（按 hasTenant 条件加）
		if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
			groupQuery.Where(permission.TenantIDEQ(tid))
		}
		permissionIDs, err = groupQuery.IDs(ctx)
		if err != nil {
			r.log.Errorf("get permission ids by group id failed: %s", err.Error())
			return permissionV1.ErrorInternalServerError("get permission ids by group id failed")
		}
	}

	// 主删除 + 级联清理必须在同一事务内，避免中途失败留下悬空关联
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = permissionV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	// 主删除：按 QueryBy 选择对应谓词，全部在同一事务内执行
	var primaryBuilder *ent.PermissionDelete
	switch req.QueryBy.(type) {
	default:
	case *permissionV1.DeletePermissionRequest_Id:
		primaryBuilder = tx.Permission.Delete().Where(permission.IDEQ(req.GetId()))
	case *permissionV1.DeletePermissionRequest_Code:
		primaryBuilder = tx.Permission.Delete().Where(permission.CodeEQ(req.GetCode()))
	case *permissionV1.DeletePermissionRequest_GroupId:
		primaryBuilder = tx.Permission.Delete().Where(permission.GroupIDEQ(req.GetGroupId()))
	}
	// 租户作用域：仅删除本租户权限，避免跨租户删他人数据（按 hasTenant 条件加）
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		primaryBuilder.Where(permission.TenantIDEQ(tid))
	}
	if _, err = primaryBuilder.Exec(ctx); err != nil {
		r.log.Errorf("delete permission failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete permission failed")
	}

	// 级联清理：permission_api / permission_menu / role_permission
	// 这些关联表必须与主删除一起提交/回滚，否则会留下指向已删除权限的悬空行
	if err = r.permissionApiRepo.CleanByPermissionIDs(ctx, tx, permissionIDs); err != nil {
		r.log.Errorf("clean permission apis failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("clean permission apis failed")
	}

	if err = r.permissionMenuRepo.CleanByPermissionIDs(ctx, tx, permissionIDs); err != nil {
		r.log.Errorf("clean permission menus failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("clean permission menus failed")
	}

	if err = r.rolePermissionRepo.CleanByPermissionIDs(ctx, tx, permissionIDs); err != nil {
		r.log.Errorf("clean role permissions failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("clean role permissions failed")
	}

	return nil
}

// Truncate 清空表数据
func (r *PermissionRepo) Truncate(ctx context.Context) error {
	if _, err := r.entClient.Client().Permission.Delete().Exec(ctx); err != nil {
		r.log.Errorf("failed to truncate permission table: %s", err.Error())
		return permissionV1.ErrorInternalServerError("truncate failed")
	}

	if err := r.permissionApiRepo.Truncate(ctx); err != nil {
		return err
	}

	if err := r.permissionMenuRepo.Truncate(ctx); err != nil {
		return err
	}

	return nil
}

// CleanPermissionsByCodes 清理指定权限代码的权限
func (r *PermissionRepo) CleanPermissionsByCodes(ctx context.Context, codes []string) error {
	builder := r.entClient.Client().Permission.Delete().
		Where(
			permission.CodeIn(codes...),
		)

	_, err := builder.Exec(ctx)
	if err != nil {
		r.log.Errorf("delete permissions by codes failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete permissions by codes failed")
	}

	return nil
}

// CleanApiPermissions 清理API相关权限
func (r *PermissionRepo) CleanApiPermissions(ctx context.Context) error {
	return r.permissionApiRepo.Truncate(ctx)
}

// CleanDataPermissions 清理数据权限
func (r *PermissionRepo) CleanDataPermissions(ctx context.Context) error {
	return nil
}

// CleanMenuPermissions 清理菜单相关权限
func (r *PermissionRepo) CleanMenuPermissions(ctx context.Context) error {
	return r.permissionMenuRepo.Truncate(ctx)
}

// TruncateBizPermissions 清理业务权限
func (r *PermissionRepo) TruncateBizPermissions(ctx context.Context) error {
	builder := r.entClient.Client().Permission.Delete().
		Where(
			permission.Not(permission.CodeHasPrefix(constants.SystemPermissionCodePrefix)),
		)

	_, err := builder.Exec(ctx)
	if err != nil {
		r.log.Errorf("truncate biz permissions failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("truncate biz permissions failed")
	}

	_ = r.CleanApiPermissions(ctx)
	_ = r.CleanMenuPermissions(ctx)

	return nil
}

// ListBizPermissions 列出全部业务权限行（code 非空且非 sys: 前缀）的最小视图
//（id+code+name），权限同步 MERGE 的 diff 基线用；规模有界，无分页必要。
func (r *PermissionRepo) ListBizPermissions(ctx context.Context) ([]*permissionV1.Permission, error) {
	rows, err := r.entClient.Client().Permission.Query().
		Where(
			permission.CodeNEQ(""),
			permission.Not(permission.CodeHasPrefix(constants.SystemPermissionCodePrefix)),
		).
		All(ctx)
	if err != nil {
		r.log.Errorf("list biz permissions failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("list biz permissions failed")
	}

	dtos := make([]*permissionV1.Permission, 0, len(rows))
	for _, row := range rows {
		dtos = append(dtos, &permissionV1.Permission{
			Id:   trans.Ptr(row.ID),
			Code: row.Code,
			Name: row.Name,
		})
	}
	return dtos, nil
}

// UpdateForSync 权限同步 MERGE 的更新段：按派生集原位更新（名称/分组），
// **保 id**——sys_role_permissions 角色授权、接口/菜单绑定因此免于漂移；
// **不触碰 status**——管理端手工停用的权限不被同步重新启用。
func (r *PermissionRepo) UpdateForSync(ctx context.Context, id int64, derived *permissionV1.Permission) error {
	builder := r.entClient.Client().Permission.UpdateOneID(id).
		SetNillableName(derived.Name).
		SetNillableGroupID(derived.GroupId).
		SetUpdatedAt(time.Now())
	if err := builder.Exec(ctx); err != nil {
		r.log.Errorf("sync update permission failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("sync update permission failed")
	}
	return nil
}

// AssignSyncBindings 权限同步 MERGE 的绑定替换段：按派生集整体替换接口/菜单
// 绑定（AssignApis/AssignMenus 自带替换语义，空派生 = 清空该权限的绑定）。
func (r *PermissionRepo) AssignSyncBindings(ctx context.Context, id int64, apiIDs, menuIDs []int64) error {
	if err := r.permissionApiRepo.AssignApis(ctx, id, apiIDs); err != nil {
		return err
	}
	return r.permissionMenuRepo.AssignMenus(ctx, id, menuIDs)
}

// DeleteByIDs 按 id 集合删除权限行并级联清理全部从属绑定（接口/菜单快照、
// 角色授权 sys_role_permissions）——权限同步 MERGE 的删除段用。主删除与级联
// 在同一事务内，避免中途失败留下悬空绑定。
func (r *PermissionRepo) DeleteByIDs(ctx context.Context, permissionIDs []int64) (err error) {
	if len(permissionIDs) == 0 {
		return nil
	}

	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("start transaction failed")
	}
	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				r.log.Errorf("transaction rollback failed: %s", rollbackErr.Error())
			}
			return
		}
		if commitErr := tx.Commit(); commitErr != nil {
			r.log.Errorf("transaction commit failed: %s", commitErr.Error())
			err = permissionV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	if _, err = tx.Permission.Delete().
		Where(permission.IDIn(permissionIDs...)).
		Exec(ctx); err != nil {
		r.log.Errorf("delete permissions by ids failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete permissions by ids failed")
	}

	if err = r.permissionApiRepo.CleanByPermissionIDs(ctx, tx, permissionIDs); err != nil {
		return err
	}
	if err = r.permissionMenuRepo.CleanByPermissionIDs(ctx, tx, permissionIDs); err != nil {
		return err
	}
	if err = r.rolePermissionRepo.CleanByPermissionIDs(ctx, tx, permissionIDs); err != nil {
		return err
	}

	return nil
}

// ListPermissionIdsByCodes 通过权限代码列表获取权限ID列表
func (r *PermissionRepo) ListPermissionIdsByCodes(ctx context.Context, codes []string) ([]int64, error) {
	q := r.entClient.Client().Permission.Query().
		Where(
			permission.CodeIn(codes...),
		)

	intIDs, err := q.
		Select(permission.FieldID).
		Ints(ctx)
	if err != nil {
		r.log.Errorf("query permission ids by codes failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query permission ids by codes failed")
	}
	ids := make([]int64, len(intIDs))
	for i, v := range intIDs {
		ids[i] = int64(v)
	}
	return ids, nil
}

// ListPermissionCodesByIds 通过权限ID列表获取权限代码列表
func (r *PermissionRepo) ListPermissionCodesByIds(ctx context.Context, ids []int64) ([]string, error) {
	q := r.entClient.Client().Permission.Query().
		Where(
			permission.IDIn(ids...),
		)

	codes, err := q.
		Select(permission.FieldCode).
		Strings(ctx)
	if err != nil {
		r.log.Errorf("query permission codes by ids failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query permission codes by ids failed")
	}
	return codes, nil
}

// ListApiIDsByPermissionIDs 列出权限关联的API资源ID列表
func (r *PermissionRepo) ListApiIDsByPermissionIDs(ctx context.Context, permissionIDs []int64) ([]int64, error) {
	apiIDs, err := r.permissionApiRepo.ListApiIDs(ctx, permissionIDs)
	if err != nil {
		return nil, err
	}

	return apiIDs, nil
}

func (r *PermissionRepo) ListApiIDsByPermissionCodes(ctx context.Context, permissionCodes []string) ([]int64, error) {
	permissionIDs, err := r.ListPermissionIdsByCodes(ctx, permissionCodes)
	if err != nil {
		return nil, err
	}

	apiIDs, err := r.permissionApiRepo.ListApiIDs(ctx, permissionIDs)
	if err != nil {
		return nil, err
	}

	return apiIDs, nil
}

// ListMenuIDsByPermissionIDs 列出权限关联的菜单ID列表
func (r *PermissionRepo) ListMenuIDsByPermissionIDs(ctx context.Context, permissionIDs []int64) ([]int64, error) {
	apiIDs, err := r.permissionMenuRepo.ListMenuIDs(ctx, permissionIDs)
	if err != nil {
		return nil, err
	}

	return apiIDs, nil
}

func (r *PermissionRepo) ListMenuIDsByPermissionCodes(ctx context.Context, permissionCodes []string) ([]int64, error) {
	permissionIDs, err := r.ListPermissionIdsByCodes(ctx, permissionCodes)
	if err != nil {
		return nil, err
	}

	apiIDs, err := r.permissionMenuRepo.ListMenuIDs(ctx, permissionIDs)
	if err != nil {
		return nil, err
	}

	return apiIDs, nil
}

func (r *PermissionRepo) ListPermissionResources(ctx context.Context, req *permissionV1.ListPermissionResourcesRequest) (*permissionV1.ListPermissionResourcesResponse, error) {
	if len(req.GetPermissionIds()) == 0 {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	resp := &permissionV1.ListPermissionResourcesResponse{
		Resources: make(map[int32]*permissionV1.PermissionResourceIds),
	}

	for _, pid := range req.GetResourceTypes() {
		switch pid {
		case permissionV1.ListPermissionResourcesRequest_API:
			apiIDs, err := r.permissionApiRepo.ListApiIDs(ctx, req.GetPermissionIds())
			if err != nil {
				return nil, err
			}
			resp.Resources[int32(permissionV1.ListPermissionResourcesRequest_API)] = &permissionV1.PermissionResourceIds{
				Ids: apiIDs,
			}

		case permissionV1.ListPermissionResourcesRequest_MENU:
			menuIDs, err := r.permissionMenuRepo.ListMenuIDs(ctx, req.GetPermissionIds())
			if err != nil {
				return nil, err
			}
			resp.Resources[int32(permissionV1.ListPermissionResourcesRequest_MENU)] = &permissionV1.PermissionResourceIds{
				Ids: menuIDs,
			}

		default:
			continue
		}
	}

	return resp, nil
}
