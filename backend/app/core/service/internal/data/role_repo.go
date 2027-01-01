package data

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"

	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/ent/predicate"
	"go-wind-cms/app/core/service/internal/data/ent/role"

	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"

	"github.com/tx7do/go-utils/sliceutil"
	"go-wind-cms/pkg/constants"
)

type RoleRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper          *mapper.CopierMapper[permissionV1.Role, ent.Role]
	statusConverter *mapper.EnumTypeConverter[permissionV1.Role_Status, role.Status]
	typeConverter   *mapper.EnumTypeConverter[permissionV1.Role_Type, role.Type]

	repository *entCrud.Repository[
		ent.RoleQuery, ent.RoleSelect,
		ent.RoleCreate, ent.RoleCreateBulk,
		ent.RoleUpdate, ent.RoleUpdateOne,
		ent.RoleDelete,
		predicate.Role,
		permissionV1.Role, ent.Role,
	]

	rolePermissionRepo *RolePermissionRepo
	permissionRepo     *PermissionRepo
	roleMetadataRepo   *RoleMetadataRepo
	userRoleRepo       *UserRoleRepo
}

func NewRoleRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
	rolePermissionRepo *RolePermissionRepo,
	permissionRepo *PermissionRepo,
	roleMetadataRepo *RoleMetadataRepo,
	userRoleRepo *UserRoleRepo,
) *RoleRepo {
	repo := &RoleRepo{
		log:       ctx.NewLoggerHelper("role/repo/core-service"),
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[permissionV1.Role, ent.Role](),
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.Role_Status, role.Status](
			permissionV1.Role_Status_name,
			permissionV1.Role_Status_value,
		),
		typeConverter: mapper.NewEnumTypeConverter[permissionV1.Role_Type, role.Type](
			permissionV1.Role_Type_name,
			permissionV1.Role_Type_value,
		),
		permissionRepo:     permissionRepo,
		rolePermissionRepo: rolePermissionRepo,
		roleMetadataRepo:   roleMetadataRepo,
		userRoleRepo:       userRoleRepo,
	}

	repo.init()

	return repo
}

func (r *RoleRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.RoleQuery, ent.RoleSelect,
		ent.RoleCreate, ent.RoleCreateBulk,
		ent.RoleUpdate, ent.RoleUpdateOne,
		ent.RoleDelete,
		predicate.Role,
		permissionV1.Role, ent.Role,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.statusConverter.NewConverterPair())
	r.mapper.AppendConverters(r.typeConverter.NewConverterPair())
}

// Count 统计角色数量
func (r *RoleRepo) count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error) {
	builder := r.entClient.Client().Role.Query()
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

func (r *RoleRepo) Count(ctx context.Context, req *paginationV1.PagingRequest) (int, error) {
	builder := r.entClient.Client().Role.Query()

	if req != nil {
		whereSelectors, _, err := r.repository.BuildListSelectorWithPaging(builder, req)
		if err != nil {
			return 0, err
		}
		if len(whereSelectors) != 0 {
			builder.Modify(whereSelectors...)
		}
	}

	count, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf("query role count failed: %s", err.Error())
		return 0, permissionV1.ErrorInternalServerError("query count failed")
	}

	return count, nil
}

// IsExist 判断角色是否存在
func (r *RoleRepo) IsExist(ctx context.Context, id int64) (bool, error) {
	exist, err := r.entClient.Client().Role.Query().
		Where(role.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return false, permissionV1.ErrorInternalServerError("query exist failed")
	}
	return exist, nil
}

// List 列表角色信息
func (r *RoleRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.ListRoleResponse, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Role.Query()

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &permissionV1.ListRoleResponse{Total: 0, Items: nil}, nil
	}

	for _, item := range ret.Items {
		_ = r.fillPermissionIDs(ctx, item)
	}

	return &permissionV1.ListRoleResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

// fillPermissionIDs 填充角色权限ID列表
func (r *RoleRepo) fillPermissionIDs(ctx context.Context, dto *permissionV1.Role) error {
	permissionIDs, err := r.rolePermissionRepo.ListPermissionIDs(ctx, dto.GetId())
	if err != nil {
		r.log.Errorf("list permission ids failed: %s", err.Error())
		return err
	}
	dto.Permissions = permissionIDs
	return nil
}

// ListRoleCodesByIds 通过角色ID列表获取角色编码列表
func (r *RoleRepo) ListRoleCodesByIds(ctx context.Context, roleIDs []int64) ([]string, error) {
	if len(roleIDs) == 0 {
		return []string{}, nil
	}

	entities, err := r.entClient.Client().Role.Query().
		Where(role.IDIn(roleIDs...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query role codes failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query role codes failed")
	}

	codes := make([]string, 0, len(entities))
	for _, entity := range entities {
		if entity.Code != nil {
			codes = append(codes, *entity.Code)
		}
	}

	return codes, nil
}

// ListRolesByRoleCodes 通过角色编码列表获取角色列表
func (r *RoleRepo) ListRolesByRoleCodes(ctx context.Context, codes []string) ([]*permissionV1.Role, error) {
	if len(codes) == 0 {
		return []*permissionV1.Role{}, nil
	}

	// role.code 仅在 (tenant_id, code) 维度唯一，平台上下文(tid=0)下按 code 列表查询
	// 会跨租户返回所有匹配角色，造成跨租户角色/权限泄露。仅允许在具名租户上下文(tid>0)下查询。
	if _, hasTenant := maybeTenantFromViewer(ctx); !hasTenant {
		return nil, permissionV1.ErrorBadRequest("tenant scope required to query roles by codes")
	}

	entities, err := r.entClient.Client().Role.Query().
		Where(role.CodeIn(codes...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query roles by codes failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query roles by codes failed")
	}

	dtos := make([]*permissionV1.Role, 0, len(entities))
	for _, entity := range entities {
		dto := r.mapper.ToDTO(entity)
		dtos = append(dtos, dto)
	}

	for _, item := range dtos {
		_ = r.fillPermissionIDs(ctx, item)
	}

	return dtos, nil
}

// ListRolesByRoleIds 通过角色ID列表获取角色列表
func (r *RoleRepo) ListRolesByRoleIds(ctx context.Context, ids []int64) ([]*permissionV1.Role, error) {
	if len(ids) == 0 {
		return []*permissionV1.Role{}, nil
	}

	entities, err := r.entClient.Client().Role.Query().
		Where(role.IDIn(ids...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query roles by ids failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query roles by ids failed")
	}

	dtos := make([]*permissionV1.Role, 0, len(entities))
	for _, entity := range entities {
		dto := r.mapper.ToDTO(entity)
		dtos = append(dtos, dto)
	}

	for _, item := range dtos {
		_ = r.fillPermissionIDs(ctx, item)
	}

	return dtos, nil
}

// ListRoleCodesByRoleIds 通过角色ID列表获取角色编码列表
func (r *RoleRepo) ListRoleCodesByRoleIds(ctx context.Context, ids []int64) ([]string, error) {
	if len(ids) == 0 {
		return []string{}, nil
	}

	entities, err := r.entClient.Client().Role.Query().
		Where(role.IDIn(ids...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query role codes failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query role codes failed")
	}

	codes := make([]string, 0, len(entities))
	for _, entity := range entities {
		if entity.Code != nil {
			codes = append(codes, *entity.Code)
		}
	}

	return codes, nil
}

// ListRoleIDsByRoleCodes 通过角色编码列表获取角色ID列表
func (r *RoleRepo) ListRoleIDsByRoleCodes(ctx context.Context, codes []string) ([]int64, error) {
	if len(codes) == 0 {
		return []int64{}, nil
	}

	// role.code 仅在 (tenant_id, code) 维度唯一，平台上下文(tid=0)下按 code 列表查询
	// 会跨租户返回所有匹配角色 ID，造成跨租户角色/权限泄露。仅允许在具名租户上下文(tid>0)下查询。
	if _, hasTenant := maybeTenantFromViewer(ctx); !hasTenant {
		return nil, permissionV1.ErrorBadRequest("tenant scope required to query role ids by codes")
	}

	entities, err := r.entClient.Client().Role.Query().
		Where(role.CodeIn(codes...)).
		Select(role.FieldID).
		All(ctx)
	if err != nil {
		r.log.Errorf("query role ids failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query role ids failed")
	}

	ids := make([]int64, 0, len(entities))
	for _, entity := range entities {
		ids = append(ids, entity.ID)
	}

	return ids, nil
}

// Get 获取角色信息
func (r *RoleRepo) Get(ctx context.Context, req *permissionV1.GetRoleRequest) (*permissionV1.Role, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Role.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *permissionV1.GetRoleRequest_Id:
		whereCond = append(whereCond, role.IDEQ(req.GetId()))
	case *permissionV1.GetRoleRequest_Name:
		// role.name 连租户内都不唯一，平台上下文(tid=0)下按 name 查询必然跨租户匹配多行，
		// .Only() 会报 not singular。仅允许在具名租户上下文(tid>0)下按 name 查询。
		if _, hasTenant := maybeTenantFromViewer(ctx); !hasTenant {
			return nil, permissionV1.ErrorBadRequest("tenant scope required to query role by name")
		}
		whereCond = append(whereCond, role.NameEQ(req.GetName()))
	case *permissionV1.GetRoleRequest_Code:
		// role.code 仅在 (tenant_id, code) 维度唯一，平台上下文(tid=0)下按 code 查询
		// 会跨租户匹配多行导致 .Only() 报 not singular。模板角色查询请用 GetTemplateRole。
		// 仅允许在具名租户上下文(tid>0)下按 code 查询。
		if _, hasTenant := maybeTenantFromViewer(ctx); !hasTenant {
			return nil, permissionV1.ErrorBadRequest("tenant scope required to query role by code")
		}
		whereCond = append(whereCond, role.CodeEQ(req.GetCode()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}

	_ = r.fillPermissionIDs(ctx, dto)

	return dto, err
}

// GetTenantRoleByCode 在指定租户内按 code 查找角色。
// 使用显式 tenantID 而非 viewer context，用于注册流程中为新用户查找其租户的默认角色。
func (r *RoleRepo) GetTenantRoleByCode(ctx context.Context, tenantID int64, code string) (*permissionV1.Role, error) {
	if tenantID == 0 || code == "" {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Role.Query().
		Where(
			role.TenantIDEQ(tenantID),
			role.CodeEQ(code),
			role.StatusEQ(role.StatusOn),
		)

	ret, err := r.repository.Get(ctx, builder, nil)
	if err != nil {
		return nil, err
	}

	_ = r.fillPermissionIDs(ctx, ret)

	return ret, err
}

// GetTemplateRole 获取角色模板信息
// GetPlatformRoleByCode 按代码查找平台级角色（tenant_id=0，种子数据约定）。
// 用于平台上下文内解析受保护角色，如 OIDC 首登自动建号的默认角色绑定。
func (r *RoleRepo) GetPlatformRoleByCode(ctx context.Context, code string) (*permissionV1.Role, error) {
	if code == "" {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Role.Query().
		Where(
			role.CodeEQ(code),
			role.StatusEQ(role.StatusOn),
			role.TenantIDEQ(0),
		)

	ret, err := r.repository.Get(ctx, builder, nil)
	if err != nil {
		return nil, err
	}

	_ = r.fillPermissionIDs(ctx, ret)

	return ret, err
}

func (r *RoleRepo) GetTemplateRole(ctx context.Context, templateCode string) (*permissionV1.Role, error) {
	if templateCode == "" {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	code := constants.TemplateRoleCodePrefix + templateCode
	builder := r.entClient.Client().Role.Query().
		Where(
			role.CodeEQ(code),
			role.StatusEQ(role.StatusOn),
			role.IsProtectedEQ(true),
			role.Or(
				role.TenantIDIsNil(),
				role.TenantIDEQ(0),
			),
		)

	dto, err := r.repository.Get(ctx, builder, nil)
	if err != nil {
		return nil, err
	}

	_ = r.fillPermissionIDs(ctx, dto)

	return dto, err
}

// CreateTenantRoleFromTemplate 从模版创建租户角色
func (r *RoleRepo) CreateTenantRoleFromTemplate(ctx context.Context, tx *ent.Tx, tenantID, operatorID int64) (dto *permissionV1.Role, err error) {
	// 通过专门的 GetTemplateRole 查询模板角色（tenant_id=0 的受保护模板），
	// 它自带 TenantIDIsNil/TenantIDEQ(0) 过滤，避免通用 Get(Code) 在平台上下文下
	// 跨租户匹配多行或误中非模板角色。
	roleTemplate, err := r.GetTemplateRole(ctx, constants.TenantAdminRoleCode)
	if err != nil {
		return nil, err
	}

	roleTemplate.Id = nil
	roleTemplate.Name = trans.Ptr(constants.DefaultTenantManagerRoleName)
	roleTemplate.Code = trans.Ptr(constants.ExtractRoleCodeFromTemplate(roleTemplate.GetCode()))
	roleTemplate.Type = trans.Ptr(permissionV1.Role_TENANT)
	roleTemplate.IsProtected = trans.Ptr(true)
	roleTemplate.TenantId = trans.Ptr(tenantID)
	roleTemplate.CreatedBy = trans.Ptr(operatorID)
	// 模板副本永远是根角色：模板本体可能挂了平台侧父角色，若把 parent_id 带进
	// 租户副本会形成跨租户父引用（永远过不了父子绑定校验，副本一编辑即被拒）。
	roleTemplate.ParentId = nil
	roleTemplate.CreatedAt = nil
	roleTemplate.UpdatedBy = nil
	roleTemplate.UpdatedAt = nil

	//r.log.Infof("Creating tenant role from template: %+v", roleTemplate)

	dto, err = r.CreateWithTx(ctx, tx, roleTemplate)
	if err != nil {
		return nil, err
	}

	return dto, nil
}

// Create 创建角色
func (r *RoleRepo) Create(ctx context.Context, req *permissionV1.CreateRoleRequest) (dto *permissionV1.Role, err error) {
	if req == nil || req.Data == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("start transaction failed")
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

	return r.CreateWithTx(ctx, tx, req.GetData())
}

// CreateWithTx 创建角色
func (r *RoleRepo) CreateWithTx(ctx context.Context, tx *ent.Tx, data *permissionV1.Role) (dto *permissionV1.Role, err error) {
	if data == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := tx.Role.Create().
		SetNillableTenantID(data.TenantId).
		SetNillableName(data.Name).
		SetNillableCode(data.Code).
		SetNillableSortOrder(data.SortOrder).
		SetNillableIsProtected(data.IsProtected).
		SetNillableType(r.typeConverter.ToEntity(data.Type)).
		SetNillableStatus(r.statusConverter.ToEntity(data.Status)).
		SetNillableDescription(data.Description).
		SetNillableParentID(data.ParentId).
		SetNillableCreatedBy(data.CreatedBy).
		SetCreatedAt(time.Now())

	if data.Id != nil {
		builder.SetID(data.GetId())
	}

	var ret *ent.Role
	if ret, err = builder.Save(ctx); err != nil {
		r.log.Errorf("insert role failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("insert role failed")
	}

	// 创建角色元数据
	var isTemplate bool
	var scope *permissionV1.RoleMetadata_Scope
	switch data.GetType() {
	case permissionV1.Role_SYSTEM:
		scope = permissionV1.RoleMetadata_PLATFORM.Enum()
	case permissionV1.Role_TEMPLATE:
		scope = permissionV1.RoleMetadata_PLATFORM.Enum()
		isTemplate = true
	case permissionV1.Role_TENANT:
		scope = permissionV1.RoleMetadata_TENANT.Enum()
	}

	var templateFor string
	if isTemplate {
		templateFor = constants.ExtractRoleCodeFromTemplate(data.GetCode())
	}
	if err = r.roleMetadataRepo.Create(ctx, tx, &permissionV1.RoleMetadata{
		RoleId:      trans.Ptr(ret.ID),
		TenantId:    data.TenantId,
		CreatedBy:   data.CreatedBy,
		IsTemplate:  trans.Ptr(isTemplate),
		TemplateFor: trans.Ptr(templateFor),
		SyncPolicy:  permissionV1.RoleMetadata_AUTO.Enum(),
		Scope:       scope,
	}); err != nil {
		r.log.Errorf("create role metadata failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("create role metadata failed")
	}

	// 分配权限到角色
	if len(data.Permissions) > 0 {
		if err = r.assignPermissionsToRole(ctx, tx,
			data.GetTenantId(), data.GetCreatedBy(),
			ret.ID, data.Permissions); err != nil {
			r.log.Errorf("assign permissions to role failed: %s", err.Error())
			return nil, permissionV1.ErrorInternalServerError("assign permissions to role failed")
		}
	}

	return r.mapper.ToDTO(ret), nil
}

// Update 更新角色信息
func (r *RoleRepo) Update(ctx context.Context, req *permissionV1.UpdateRoleRequest) (err error) {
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
			createReq := &permissionV1.CreateRoleRequest{Data: req.Data}
			createReq.Data.CreatedBy = createReq.Data.UpdatedBy
			createReq.Data.UpdatedBy = nil
			_, cErr := r.Create(ctx, createReq)
			return cErr
		}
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

	// permissions 是关联字段（存于 sys_role_permissions），并非 sys_roles 表的列。
	// 若留在 updateMask 中，当其为空时会被当作 nil 字段生成 SET permissions=NULL 的 SQL，触发列不存在错误。
	// 关联关系由下方的 ReplacePermissions 单独维护。
	// 同时记录是否需要处理权限（用户在表单中提交了权限项，含清空场景）。
	// 全量更新语义（mask 为空）：关联字段载荷非 nil 即处理（显式空数组=清空，
	// 未设置=保持原值）。此前仅认 mask 声明，全量表单提交改权限会被静默丢弃。
	fullUpdate := req.UpdateMask == nil || len(req.UpdateMask.GetPaths()) == 0
	updatePermissions := fullUpdate && req.Data.Permissions != nil ||
		(req.UpdateMask != nil && hasPath("permissions", req.UpdateMask))
	updateParentID := req.UpdateMask != nil &&
		(hasPath("parent_id", req.UpdateMask) || hasPath("parentId", req.UpdateMask))
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = sliceutil.FilterBlacklist(req.UpdateMask.GetPaths(), []string{
			"permissions",
		})
	}

	var entity *permissionV1.Role
	builder := tx.Role.UpdateOneID(req.GetId())
	// 租户作用域：仅更新本租户角色，避免跨租户改他人角色（系统角色 tenant 为 nil，按 hasTenant 条件加）
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		builder.Where(role.TenantIDEQ(tid))
	}
	callerUserID, hasUser := viewerUserIDFromContext(ctx)
	entity, err = r.repository.UpdateOne(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *permissionV1.Role) {
			builder.
				SetNillableName(req.Data.Name).
				SetNillableCode(req.Data.Code).
				SetNillableSortOrder(req.Data.SortOrder).
				SetNillableIsProtected(req.Data.IsProtected).
				SetNillableType(r.typeConverter.ToEntity(req.Data.Type)).
				SetNillableStatus(r.statusConverter.ToEntity(req.Data.Status)).
				SetNillableDescription(req.Data.Description).
				SetUpdatedAt(time.Now())
			// updated_by 强制取调用者身份，保证审计归属真实，忽略客户端值
			if hasUser {
				builder.SetUpdatedBy(callerUserID)
			}

			// parent_id 三态：mask 声明了 parentId 而载荷为 nil ⇒ 显式清空（解除父子
			// 关系）——SetNillable 对 nil 不动旧值，不特殊处理会导致"清空父角色"静默
			// 失效；载荷显式 0 表示降级为根角色，照常落库（本表无自引用外键）。
			if updateParentID && req.Data.ParentId == nil {
				builder.ClearParentID()
			} else {
				builder.SetNillableParentID(req.Data.ParentId)
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(role.FieldID, req.GetId()))
		},
	)
	if err != nil {
		r.log.Errorf("update role failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("update role failed")
	}

	// 升级角色元数据模板版本
	if err = r.roleMetadataRepo.UpgradeTemplateVersion(ctx, tx, req.GetId()); err != nil {
		r.log.Errorf("upgrade role metadata template version failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("upgrade role metadata template version failed")
	}

	// 处理权限关联：只要用户提交了权限项（含清空场景），即整体替换角色的权限。
	// 使用 entity.GetTenantId() 避免 SYSTEM 角色（TenantId 为 nil）解引用 panic。
	if updatePermissions {
		if err = r.rolePermissionRepo.ReplacePermissions(ctx, tx,
			entity.GetTenantId(), req.Data.GetUpdatedBy(),
			req.GetId(), req.Data.Permissions); err != nil {
			r.log.Errorf("assign permissions to role failed: %s", err.Error())
			return permissionV1.ErrorInternalServerError("assign permissions to role failed")
		}
	}

	return nil
}

// Delete 删除角色
func (r *RoleRepo) Delete(ctx context.Context, req *permissionV1.DeleteRoleRequest) (err error) {
	if req == nil {
		return permissionV1.ErrorBadRequest("invalid parameter")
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

	roleQuery := tx.Role.Query().Where(role.IDEQ(req.GetId()))
	// 租户作用域：仅查询本租户角色，避免跨租户删他人角色（系统角色 tenant 为 nil，按 hasTenant 条件加）
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		roleQuery.Where(role.TenantIDEQ(tid))
	}
	ret, err := roleQuery.Only(ctx)
	if err != nil {
		// 行不存在（并发删除/重复删除）按 404 语义返回，而非 500。
		if ent.IsNotFound(err) {
			return permissionV1.ErrorNotFound("role not found")
		}
		r.log.Errorf("get role failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("get role failed")
	}

	// 保护角色禁止删除
	if ret.IsProtected != nil && *ret.IsProtected {
		return permissionV1.ErrorForbidden("protected role cannot be deleted")
	}

	// 删除角色记录
	roleDel := tx.Role.Delete().Where(role.IDEQ(req.GetId()))
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		roleDel.Where(role.TenantIDEQ(tid))
	}
	if _, err = roleDel.Exec(ctx); err != nil {
		r.log.Errorf("delete role failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete role failed")
	}

	// 子角色自动解除父子关系（parent_id 置空），绑定权限保持不变——编辑时校验
	// 语义下子角色既有权限不因父角色删除而扩大，删除父角色无需先处理子角色。
	if _, err = tx.Role.Update().
		Where(role.ParentIDEQ(req.GetId())).
		ClearParentID().
		Save(ctx); err != nil {
		r.log.Errorf("detach child roles failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("detach child roles failed")
	}

	if err = r.rolePermissionRepo.CleanPermissions(ctx, tx, req.GetId()); err != nil {
		return err
	}

	return nil
}

// ListPermissionIDsByRoleIDs 通过角色ID列表获取权限ID列表
func (r *RoleRepo) ListPermissionIDsByRoleIDs(ctx context.Context, roleIDs []int64) ([]int64, error) {
	return r.rolePermissionRepo.ListPermissionIDsByRoleIDs(ctx, roleIDs)
}

// ListPermissionIDsByRoleCodes 通过角色编码列表获取权限ID列表
func (r *RoleRepo) ListPermissionIDsByRoleCodes(ctx context.Context, roleCodes []string) ([]int64, error) {
	roleIDs, err := r.ListRoleIDsByRoleCodes(ctx, roleCodes)
	if err != nil {
		return nil, err
	}

	return r.rolePermissionRepo.ListPermissionIDsByRoleIDs(ctx, roleIDs)
}

func (r *RoleRepo) ListPermissionIDsByUserID(ctx context.Context, userID int64) ([]int64, error) {
	roleIDs, err := r.userRoleRepo.ListRoleIDs(ctx, userID, false)
	if err != nil {
		return nil, err
	}

	return r.rolePermissionRepo.ListPermissionIDsByRoleIDs(ctx, roleIDs)
}

// assignPermissionCodesToRole 分配权限编码给角色
func (r *RoleRepo) assignPermissionCodesToRole(ctx context.Context, tx *ent.Tx,
	tenantID, operatorID int64,
	roleID int64,
	codes []string,
) error {
	ids, err := r.permissionRepo.GetPermissionIDsByCodesWithTx(ctx, tx, codes)
	if err != nil {
		return err
	}

	return r.rolePermissionRepo.AssignPermissions(ctx, tx, tenantID, operatorID, roleID, ids)
}

// assignPermissionsToRole 分配权限给角色
func (r *RoleRepo) assignPermissionsToRole(ctx context.Context, tx *ent.Tx,
	tenantID, operatorID int64,
	roleID int64,
	permissionIDs []int64,
) error {
	return r.rolePermissionRepo.AssignPermissions(ctx, tx, tenantID, operatorID, roleID, permissionIDs)
}

// GetRolePermissionApiIDs 获取角色关联的权限API资源ID列表
func (r *RoleRepo) GetRolePermissionApiIDs(ctx context.Context, roleID int64) ([]int64, error) {
	permissionIDs, err := r.rolePermissionRepo.ListPermissionIDs(ctx, roleID)
	if err != nil {
		return nil, err
	}

	apiIDs, err := r.permissionRepo.ListApiIDsByPermissionIDs(ctx, permissionIDs)
	if err != nil {
		return nil, err
	}

	return apiIDs, nil
}

// GetRolePermissionMenuIDs 获取角色关联的权限菜单ID列表
func (r *RoleRepo) GetRolePermissionMenuIDs(ctx context.Context, roleID int64) ([]int64, error) {
	permissionIDs, err := r.rolePermissionRepo.ListPermissionIDs(ctx, roleID)
	if err != nil {
		return nil, err
	}

	menuIDs, err := r.permissionRepo.ListMenuIDsByPermissionIDs(ctx, permissionIDs)
	if err != nil {
		return nil, err
	}

	return menuIDs, nil
}

// GetRolesPermissionMenuIDs 获取多个角色关联的权限菜单ID列表
func (r *RoleRepo) GetRolesPermissionMenuIDs(ctx context.Context, roleIDs []int64) ([]int64, error) {
	permissionIDs, err := r.rolePermissionRepo.ListPermissionIDsByRoleIDs(ctx, roleIDs)
	if err != nil {
		return nil, err
	}

	menuIDs, err := r.permissionRepo.ListMenuIDsByPermissionIDs(ctx, permissionIDs)
	if err != nil {
		return nil, err
	}

	return menuIDs, nil
}

// CanAssignRole 判断角色是否可以被分配（非保护且启用状态）
func (r *RoleRepo) CanAssignRole(ctx context.Context, roleID int64) (bool, error) {
	aRole, err := r.Get(ctx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Id{Id: roleID}})
	if err != nil {
		return false, err
	}

	// 确认角色是否为开启状态
	if aRole.GetStatus() != permissionV1.Role_ON {
		return false, permissionV1.ErrorForbidden("角色未启用，禁止分配")
	}

	metadata, err := r.roleMetadataRepo.Get(ctx, roleID)
	if err != nil {
		return false, err
	}

	// 确认角色是否为模板角色
	if metadata.GetIsTemplate() {
		return false, permissionV1.ErrorForbidden("角色模板不可分配")
	}

	// 确认角色是否为阻断同步角色
	if metadata.GetSyncPolicy() == permissionV1.RoleMetadata_BLOCKED {
		return false, permissionV1.ErrorForbidden("该角色为阻断同步角色，禁止分配")
	}

	// 确认角色是否为平台管理员模板角色
	if metadata.GetTemplateFor() == constants.PlatformAdminRoleCode {
		return false, permissionV1.ErrorForbidden("平台管理员模板角色禁止分配")
	}

	return true, nil
}
