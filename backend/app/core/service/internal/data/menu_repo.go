package data

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/genproto/protobuf/field_mask"

	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/pagination"

	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/ent/menu"
	"go-wind-cms/app/core/service/internal/data/ent/predicate"

	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
)

type MenuRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper          *mapper.CopierMapper[permissionV1.Menu, ent.Menu]
	statusConverter *mapper.EnumTypeConverter[permissionV1.Menu_Status, menu.Status]
	typeConverter   *mapper.EnumTypeConverter[permissionV1.Menu_Type, menu.Type]

	repository *entCrud.Repository[
		ent.MenuQuery, ent.MenuSelect,
		ent.MenuCreate, ent.MenuCreateBulk,
		ent.MenuUpdate, ent.MenuUpdateOne,
		ent.MenuDelete,
		predicate.Menu,
		permissionV1.Menu, ent.Menu,
	]
}

func NewMenuRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *MenuRepo {
	repo := &MenuRepo{
		log:             ctx.NewLoggerHelper("menu/repo/core-service"),
		entClient:       entClient,
		mapper:          mapper.NewCopierMapper[permissionV1.Menu, ent.Menu](),
		statusConverter: mapper.NewEnumTypeConverter[permissionV1.Menu_Status, menu.Status](permissionV1.Menu_Status_name, permissionV1.Menu_Status_value),
		typeConverter:   mapper.NewEnumTypeConverter[permissionV1.Menu_Type, menu.Type](permissionV1.Menu_Type_name, permissionV1.Menu_Type_value),
	}

	repo.init()

	return repo
}

func (r *MenuRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.MenuQuery, ent.MenuSelect,
		ent.MenuCreate, ent.MenuCreateBulk,
		ent.MenuUpdate, ent.MenuUpdateOne,
		ent.MenuDelete,
		predicate.Menu,
		permissionV1.Menu, ent.Menu,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.statusConverter.NewConverterPair())
	r.mapper.AppendConverters(r.typeConverter.NewConverterPair())
}

func (r *MenuRepo) count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error) {
	builder := r.entClient.Client().Menu.Query()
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

func (r *MenuRepo) Count(ctx context.Context, req *paginationV1.PagingRequest) (int, error) {
	builder := r.entClient.Client().Menu.Query()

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
		r.log.Errorf("query count failed: %s", err.Error())
		return 0, permissionV1.ErrorInternalServerError("query count failed")
	}

	return count, nil
}

func (r *MenuRepo) buildMenuTree(items []*permissionV1.Menu, parentId int64) []*permissionV1.Menu {
	var tree []*permissionV1.Menu
	for _, item := range items {
		if item.GetParentId() == parentId {
			// 递归查找子节点
			children := r.buildMenuTree(items, item.GetId())
			item.Children = children
			tree = append(tree, item)
		}
	}
	return tree
}

func (r *MenuRepo) List(ctx context.Context, req *paginationV1.PagingRequest, treeTravel bool) (*permissionV1.ListMenuResponse, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Menu.Query()

	whereSelectors, _, err := r.repository.BuildListSelectorWithPaging(builder, req)
	if err != nil {
		r.log.Errorf("parse list param error [%s]", err.Error())
		return nil, permissionV1.ErrorBadRequest("invalid query parameter")
	}

	entities, err := builder.All(ctx)
	if err != nil {
		r.log.Errorf("query menu list failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query menu list failed")
	}

	// 转换所有实体为 DTO
	dtos := make([]*permissionV1.Menu, 0, len(entities))
	for _, entity := range entities {
		dto := r.mapper.ToDTO(entity)
		dtos = append(dtos, dto)
	}

	// 构建树形结构
	if treeTravel {
		dtos = pagination.BuildTree(
			dtos,
			func(node *permissionV1.Menu) *int64 { return node.Id },
			func(node *permissionV1.Menu) *int64 { return node.ParentId },
			func(node *permissionV1.Menu) *[]*permissionV1.Menu { return &node.Children },
		)
	}

	count, err := r.count(ctx, whereSelectors)
	if err != nil {
		return nil, err
	}

	return &permissionV1.ListMenuResponse{
		Total: int64(count),
		Items: dtos,
	}, nil
}

func (r *MenuRepo) IsExist(ctx context.Context, id int64) (bool, error) {
	exist, err := r.entClient.Client().Menu.Query().
		Where(menu.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return false, permissionV1.ErrorInternalServerError("query exist failed")
	}
	return exist, nil
}

func (r *MenuRepo) Get(ctx context.Context, req *permissionV1.GetMenuRequest) (*permissionV1.Menu, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Menu.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *permissionV1.GetMenuRequest_Id:
		whereCond = append(whereCond, menu.IDEQ(req.GetId()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}

	return dto, err
}

func (r *MenuRepo) Create(ctx context.Context, req *permissionV1.CreateMenuRequest) error {
	if req == nil || req.Data == nil {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Menu.Create().
		SetNillableParentID(req.Data.ParentId).
		SetNillableType(r.typeConverter.ToEntity(req.Data.Type)).
		SetNillablePath(req.Data.Path).
		SetNillableRedirect(req.Data.Redirect).
		SetNillableAlias(req.Data.Alias).
		SetNillableName(req.Data.Name).
		SetNillableComponent(req.Data.Component).
		SetNillableStatus(r.statusConverter.ToEntity(req.Data.Status)).
		SetNillableCreatedBy(req.Data.CreatedBy).
		SetCreatedAt(time.Now())

	if req.Data.Meta != nil {
		builder.SetMeta(req.Data.Meta)
	}

	if req.Data.Id != nil {
		builder.SetID(req.GetData().GetId())
	}

	if err := builder.Exec(ctx); err != nil {
		r.log.Errorf("insert menu failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("insert menu failed")
	}

	return nil
}

func (r *MenuRepo) Update(ctx context.Context, req *permissionV1.UpdateMenuRequest) error {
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
			createReq := &permissionV1.CreateMenuRequest{Data: req.Data}
			createReq.Data.CreatedBy = createReq.Data.UpdatedBy
			createReq.Data.UpdatedBy = nil
			return r.Create(ctx, createReq)
		}
	}

	var metaPaths []string
	if req.UpdateMask != nil {
		for _, v := range req.UpdateMask.GetPaths() {
			if strings.HasPrefix(v, "meta.") {
				metaPaths = append(metaPaths, strings.SplitAfter(v, "meta.")[1])
			}
		}
	}

	// go-crud UpdateX 会先 NormalizeFieldMaskPaths（把 "meta.title" 拗平成
	// "meta_title"）再 FilterByFieldMask 按消息字段校验，点路径会让整次更新被拒。
	// meta 子字段的落库走下方 updateMetaField(metaPaths)，所以喂给 UpdateX 的
	// 掩码只保留顶层路径；meta 整体带上（非空值不会被 NULL 校验削掉），
	// 保住 Data.Meta 不被过滤器从 dto 上剥走。
	var sanitizedMask *field_mask.FieldMask
	if req.UpdateMask != nil {
		var topPaths []string
		for _, v := range req.UpdateMask.GetPaths() {
			if !strings.Contains(v, ".") {
				topPaths = append(topPaths, v)
			}
		}
		if len(metaPaths) > 0 {
			topPaths = append(topPaths, "meta")
		}
		sanitizedMask = &field_mask.FieldMask{Paths: topPaths}
	}

	builder := r.entClient.Client().Menu.Update()
	// 租户作用域：仅更新本租户菜单，避免跨租户改他人菜单
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		builder.Where(menu.TenantIDEQ(tid))
	}
	callerUserID, hasUser := viewerUserIDFromContext(ctx)
	err := r.repository.UpdateX(ctx, builder, req.Data, sanitizedMask,
		func(dto *permissionV1.Menu) {
			builder.
				SetNillableParentID(req.Data.ParentId).
				SetNillableType(r.typeConverter.ToEntity(req.Data.Type)).
				SetNillablePath(req.Data.Path).
				SetNillableRedirect(req.Data.Redirect).
				SetNillableAlias(req.Data.Alias).
				SetNillableName(req.Data.Name).
				SetNillableComponent(req.Data.Component).
				SetNillableStatus(r.statusConverter.ToEntity(req.Data.Status)).
				SetUpdatedAt(time.Now())

			// updated_by 强制由服务端 viewer context 推导，忽略客户端传入值
			if hasUser {
				builder.SetUpdatedBy(callerUserID)
			}

			if req.Data.Meta != nil {
				r.updateMetaField(builder, req.Data.Meta, metaPaths)
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(menu.FieldID, req.GetId()))
		},
	)

	return err
}

// allowedMenuMetaFields 允许通过 update_mask 局部更新的 MenuMeta jsonb 键白名单，
// 防止客户端通过恶意 update_mask 注入任意 JSON 键或 SQL 片段（同步上游 ddb5fa1a+8e362383）。
var allowedMenuMetaFields = map[string]struct{}{
	"activeIcon": {}, "activePath": {}, "affixTab": {}, "affixTabOrder": {},
	"authority": {}, "badge": {}, "badgeType": {}, "badgeVariants": {},
	"hideChildrenInMenu": {}, "hideInBreadcrumb": {}, "hideInMenu": {}, "hideInTab": {},
	"icon": {}, "iframeSrc": {}, "ignoreAccess": {}, "keepAlive": {},
	"link": {}, "loaded": {}, "maxNumOfOpenTab": {}, "menuVisibleWithForbidden": {},
	"openInNewWindow": {}, "order": {}, "title": {},
}

func (r *MenuRepo) updateMetaField(builder *ent.MenuUpdate, meta *permissionV1.MenuMeta, metaPaths []string) {
	if meta == nil || len(metaPaths) == 0 {
		return
	}

	// 仅保留白名单内的合法键；构造 JSON patch 对象并通过参数化占位符更新，
	// 杜绝 fmt.Sprintf 拼 SQL 表达式导致的注入风险。
	patch := make(map[string]any, len(metaPaths))
	rawJSON, err := json.Marshal(meta)
	if err != nil {
		r.log.Errorf("marshal menu meta failed: %v", err)
		return
	}
	var metaMap map[string]any
	if err = json.Unmarshal(rawJSON, &metaMap); err != nil {
		r.log.Errorf("unmarshal menu meta failed: %v", err)
		return
	}
	for _, rawPath := range metaPaths {
		key := strings.TrimSpace(rawPath)
		if _, ok := allowedMenuMetaFields[key]; !ok {
			continue
		}
		if val, exists := metaMap[key]; exists {
			patch[key] = val
		} else {
			// 掩码选中但值为空时显式写 null，清空旧值
			patch[key] = nil
		}
	}
	if len(patch) == 0 {
		return
	}
	patchBytes, err := json.Marshal(patch)
	if err != nil {
		r.log.Errorf("marshal menu meta patch failed: %v", err)
		return
	}
	builder.Modify(func(u *sql.UpdateBuilder) {
		u.Set(menu.FieldMeta, sql.ExprFunc(func(b *sql.Builder) {
			b.WriteString(fmt.Sprintf(`COALESCE("%s", '{}'::jsonb) || `, menu.FieldMeta))
			b.Arg(string(patchBytes))
			b.WriteString("::jsonb")
		}))
	})
}

func (r *MenuRepo) Delete(ctx context.Context, req *permissionV1.DeleteMenuRequest) error {
	if req == nil {
		return permissionV1.ErrorBadRequest("invalid parameter")
	}

	childrenIds, err := entCrud.QueryAllChildrenIds64(ctx, r.entClient, "sys_menus", req.GetId())
	if err != nil {
		r.log.Errorf("query child menus failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("query child menus failed")
	}
	childrenIds = append(childrenIds, req.GetId())

	//r.log.Info("menu childrenIds to delete: ", childrenIds)

	var ids []any
	for _, id := range childrenIds {
		ids = append(ids, id)
	}

	builder := r.entClient.Client().Menu.Delete()

	deletePreds := []predicate.Menu{
		func(s *sql.Selector) {
			s.Where(sql.In(menu.FieldID, ids...))
		},
	}
	// 租户作用域：仅删除本租户的菜单节点，避免递归 CTE 跨租户误删
	tid, hasTenant := maybeTenantFromViewer(ctx)
	if hasTenant {
		deletePreds = append(deletePreds, menu.TenantIDEQ(tid))
	}

	_, err = r.repository.Delete(ctx, builder, deletePreds...)
	if err != nil {
		r.log.Errorf("delete menu failed: %s", err.Error())
		return permissionV1.ErrorInternalServerError("delete menu failed")
	}

	return nil
}
