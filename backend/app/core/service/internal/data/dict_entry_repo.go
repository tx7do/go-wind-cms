package data

import (
	"context"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"

	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/ent/dictentry"
	"go-wind-cms/app/core/service/internal/data/ent/dicttype"
	"go-wind-cms/app/core/service/internal/data/ent/predicate"

	dictV1 "go-wind-cms/api/gen/go/dict/service/v1"
)

type DictEntryRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper *mapper.CopierMapper[dictV1.DictEntry, ent.DictEntry]

	repository *entCrud.Repository[
		ent.DictEntryQuery, ent.DictEntrySelect,
		ent.DictEntryCreate, ent.DictEntryCreateBulk,
		ent.DictEntryUpdate, ent.DictEntryUpdateOne,
		ent.DictEntryDelete,
		predicate.DictEntry,
		dictV1.DictEntry, ent.DictEntry,
	]

	i18n *DictEntryI18nRepo
}

func NewDictEntryRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
	i18n *DictEntryI18nRepo,
) *DictEntryRepo {
	repo := &DictEntryRepo{
		log:       ctx.NewLoggerHelper("dict-entry/repo/admin-service"),
		entClient: entClient,
		mapper:    mapper.NewCopierMapper[dictV1.DictEntry, ent.DictEntry](),
		i18n:      i18n,
	}

	repo.init()

	return repo
}

func (r *DictEntryRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.DictEntryQuery, ent.DictEntrySelect,
		ent.DictEntryCreate, ent.DictEntryCreateBulk,
		ent.DictEntryUpdate, ent.DictEntryUpdateOne,
		ent.DictEntryDelete,
		predicate.DictEntry,
		dictV1.DictEntry, ent.DictEntry,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())
}

func (r *DictEntryRepo) count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error) {
	builder := r.entClient.Client().DictEntry.Query()
	if len(whereCond) != 0 {
		builder.Modify(whereCond...)
	}

	count, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf("query count failed: %s", err.Error())
		return 0, dictV1.ErrorInternalServerError("query count failed")
	}

	return count, nil
}

func (r *DictEntryRepo) Count(ctx context.Context, req *paginationV1.PagingRequest) (int, error) {
	builder := r.entClient.Client().DictEntry.Query()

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
		return 0, dictV1.ErrorInternalServerError("query count failed")
	}

	return count, nil
}

func (r *DictEntryRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*dictV1.ListDictEntryResponse, error) {
	if req == nil {
		return nil, dictV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().DictEntry.Query().WithDictType()

	whereSelectors, _, err := r.repository.BuildListSelectorWithPaging(builder, req)
	if err != nil {
		r.log.Errorf("parse list param error [%s]", err.Error())
		return nil, permissionV1.ErrorBadRequest("invalid query parameter")
	}

	entities, err := builder.All(ctx)
	if err != nil {
		r.log.Errorf("query dict entry list failed: %s", err.Error())
		return nil, permissionV1.ErrorInternalServerError("query dict entry list failed")
	}

	dtos := make([]*dictV1.DictEntry, 0, len(entities))
	for _, entity := range entities {
		dto := r.mapper.ToDTO(entity)
		if entity.Edges.DictType != nil {
			dto.TypeId = &entity.Edges.DictType.ID
		}
		dtos = append(dtos, dto)
		r.log.Debugf("dict entry entity ID: %v", entity.Edges.DictType.ID)
	}

	count, err := r.count(ctx, whereSelectors)
	if err != nil {
		return nil, err
	}

	var i18ns map[string]*dictV1.DictEntryI18N
	for _, item := range dtos {
		i18ns, err = r.i18n.ListByEntryID(ctx, item.GetId())
		if err != nil {
			return nil, err
		}
		item.I18N = i18ns

		r.log.Debugf("dict entry: %v", item)
	}

	return &dictV1.ListDictEntryResponse{
		Total: int64(count),
		Items: dtos,
	}, nil
}

func (r *DictEntryRepo) Get(ctx context.Context, req *dictV1.GetDictEntryRequest) (*dictV1.DictEntry, error) {
	if req == nil {
		return nil, dictV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().DictEntry.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *dictV1.GetDictEntryRequest_Id:
		whereCond = append(whereCond, dictentry.IDEQ(req.GetId()))
	case *dictV1.GetDictEntryRequest_Value:
		builder.Where(dictentry.EntryValueEQ(req.GetValue()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}

	i18ns, err := r.i18n.ListByEntryID(ctx, dto.GetId())
	if err != nil {
		return nil, err
	}
	dto.I18N = i18ns

	return dto, err
}

func (r *DictEntryRepo) IsExist(ctx context.Context, id int64) (bool, error) {
	exist, err := r.entClient.Client().DictEntry.Query().
		Where(dictentry.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return false, dictV1.ErrorInternalServerError("query exist failed")
	}
	return exist, nil
}

func (r *DictEntryRepo) Create(ctx context.Context, req *dictV1.CreateDictEntryRequest) (err error) {
	if req == nil || req.Data == nil {
		return dictV1.ErrorBadRequest("invalid parameter")
	}

	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return dictV1.ErrorInternalServerError("start transaction failed")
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
			err = dictV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	builder := tx.DictEntry.Create().
		SetNillableTenantID(req.Data.TenantId).
		SetEntryValue(req.Data.GetEntryValue()).
		SetNillableNumericValue(req.Data.NumericValue).
		SetNillableIsEnabled(req.Data.IsEnabled).
		SetNillableSortOrder(req.Data.SortOrder).
		SetNillableCreatedBy(req.Data.CreatedBy).
		SetCreatedAt(time.Now())

	// 条件不能写反：仅在携带 type_id 时才设置，否则关联类型丢失
	if req.Data.TypeId != nil {
		builder.SetDictTypeID(req.Data.GetTypeId())
	}

	if req.Data.Id != nil {
		builder.SetID(req.GetData().GetId())
	}

	var entity *ent.DictEntry
	if entity, err = builder.Save(ctx); err != nil {
		r.log.Errorf("insert dict entry failed: %s", err.Error())
		return dictV1.ErrorInternalServerError("insert dict entry failed")
	}

	if len(req.Data.I18N) > 0 {
		if err = r.i18n.ReplaceByEntryID(
			ctx,
			tx,
			req.Data.GetTenantId(), req.Data.GetCreatedBy(),
			entity.ID,
			req.Data.I18N,
		); err != nil {
			return err
		}
	}

	return nil
}

func (r *DictEntryRepo) Update(ctx context.Context, req *dictV1.UpdateDictEntryRequest) (err error) {
	if req == nil || req.Data == nil {
		return dictV1.ErrorBadRequest("invalid parameter")
	}

	// 如果不存在则创建
	if req.GetAllowMissing() {
		var exist bool
		exist, err = r.IsExist(ctx, req.GetId())
		if err != nil {
			return err
		}
		if !exist {
			createReq := &dictV1.CreateDictEntryRequest{Data: req.Data}
			createReq.Data.CreatedBy = createReq.Data.UpdatedBy
			createReq.Data.UpdatedBy = nil
			return r.Create(ctx, createReq)
		}
	}

	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return dictV1.ErrorInternalServerError("start transaction failed")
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
			err = dictV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	var hasI18n bool
	var i18n map[string]*dictV1.DictEntryI18N
	// 构建剔除 i18n 后的字段掩码，避免在遍历时原地修改切片
	originalPaths := req.GetUpdateMask().GetPaths()
	filteredPaths := make([]string, 0, len(originalPaths))
	for _, p := range originalPaths {
		if strings.ToLower(p) == "i18n" {
			hasI18n = true
			i18n = req.Data.I18N
			continue
		}
		filteredPaths = append(filteredPaths, p)
	}
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = filteredPaths
	}

	builder := tx.DictEntry.UpdateOneID(req.GetId())
	// 租户作用域：仅更新本租户字典项，避免跨租户改他人数据（按 hasTenant 条件加）
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		builder.Where(dictentry.TenantIDEQ(tid))
	}
	callerUserID, hasUser := viewerUserIDFromContext(ctx)
	dto, err := r.repository.UpdateOne(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *dictV1.DictEntry) {
			builder.
				SetNillableEntryValue(req.Data.EntryValue).
				SetNillableNumericValue(req.Data.NumericValue).
				SetNillableIsEnabled(req.Data.IsEnabled).
				SetNillableSortOrder(req.Data.SortOrder).
				SetUpdatedAt(time.Now())

			// updated_by 强制取调用者身份，保证审计归属真实，忽略客户端值
			if hasUser {
				builder.SetUpdatedBy(callerUserID)
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(dictentry.FieldID, req.GetId()))
		},
	)
	if err != nil {
		r.log.Errorf("update dict entry failed: %s", err.Error())
		return dictV1.ErrorInternalServerError("update dict entry failed")
	}

	if hasI18n && len(i18n) > 0 {
		if err = r.i18n.ReplaceByEntryID(
			ctx,
			tx,
			req.Data.GetTenantId(),
			req.Data.GetUpdatedBy(),
			dto.GetId(),
			i18n,
		); err != nil {
			return err
		}
	}

	return err
}

func (r *DictEntryRepo) Delete(ctx context.Context, id int64) error {
	if id == 0 {
		return dictV1.ErrorBadRequest("invalid parameter")
	}

	delBuilder := r.entClient.Client().DictEntry.DeleteOneID(id)
	// 租户作用域：仅删除本租户字典项，避免跨租户删他人数据（按 hasTenant 条件加）
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		delBuilder.Where(dictentry.TenantIDEQ(tid))
	}
	if err := delBuilder.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return dictV1.ErrorNotFound("dict not found")
		}

		r.log.Errorf("delete one data failed: %s", err.Error())

		return dictV1.ErrorInternalServerError("delete failed")
	}

	return nil
}

func (r *DictEntryRepo) BatchDelete(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return dictV1.ErrorBadRequest("invalid parameter")
	}

	delBuilder := r.entClient.Client().DictEntry.Delete().Where(dictentry.IDIn(ids...))
	// 租户作用域：仅删除本租户字典项，避免跨租户删他人数据（按 hasTenant 条件加）
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		delBuilder.Where(dictentry.TenantIDEQ(tid))
	}
	if _, err := delBuilder.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return dictV1.ErrorNotFound("dict not found")
		}

		r.log.Errorf("delete one data failed: %s", err.Error())

		return dictV1.ErrorInternalServerError("delete failed")
	}

	return nil
}

// CleanByTypeID 清理指定字典类型下的所有字典项及其多语言数据。
// 必须在调用方事务中执行，保证类型删除与条目/i18n 删除的原子性。
func (r *DictEntryRepo) CleanByTypeID(ctx context.Context, tx *ent.Tx, typeID int64) error {
	if typeID == 0 {
		return dictV1.ErrorBadRequest("invalid parameter")
	}

	// 查询该类型下所有条目 ID（事务内）
	entries, err := tx.DictEntry.Query().
		Where(dictentry.HasDictTypeWith(dicttype.IDEQ(typeID))).
		All(ctx)
	if err != nil {
		r.log.Errorf("query dict entries by type id failed: %s", err.Error())
		return dictV1.ErrorInternalServerError("query dict entries by type id failed")
	}

	// 清理每个条目的多语言数据（事务内）
	for _, entry := range entries {
		if err := r.i18n.CleanByEntryID(ctx, tx, entry.ID); err != nil {
			r.log.Errorf("clean dict entry i18n failed: %s", err.Error())
			return dictV1.ErrorInternalServerError("clean dict entry i18n failed")
		}
	}

	// 删除该类型下所有条目（事务内）
	if _, err := tx.DictEntry.Delete().
		Where(dictentry.HasDictTypeWith(dicttype.IDEQ(typeID))).
		Exec(ctx); err != nil {
		r.log.Errorf("delete dict entries by type id failed: %s", err.Error())
		return dictV1.ErrorInternalServerError("delete dict entries by type id failed")
	}

	return nil
}

func (r *DictEntryRepo) ListByTypeCode(ctx context.Context, req *dictV1.ListDictEntryByTypeCodeRequest) (*dictV1.ListDictEntryByTypeCodeResponse, error) {
	if req == nil {
		return nil, dictV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().DictEntry.Query().
		Where(
			dictentry.HasDictTypeWith(
				dicttype.TypeCodeEQ(req.GetTypeCode()),
			),
			dictentry.IsEnabledEQ(true),
		).
		Order(ent.Asc(dictentry.FieldSortOrder))

	entities, err := builder.All(ctx)
	if err != nil {
		r.log.Errorf("query dict entry by type code failed: %s", err.Error())
		return nil, dictV1.ErrorInternalServerError("query dict entry by type code failed")
	}

	var dtos []*dictV1.DictEntry
	for _, entity := range entities {
		dtos = append(dtos, r.mapper.ToDTO(entity))
	}

	if req.GetLocal() != "" {
		var i18n *dictV1.DictEntryI18N
		for _, item := range dtos {
			i18n, err = r.i18n.GetByEntryIDAndLangCode(ctx, item.GetId(), req.GetLocal())
			if err != nil {
				return nil, err
			}
			item.I18N = map[string]*dictV1.DictEntryI18N{
				req.GetLocal(): i18n,
			}
		}
	} else {
		var i18ns map[string]*dictV1.DictEntryI18N
		for _, item := range dtos {
			i18ns, err = r.i18n.ListByEntryID(ctx, item.GetId())
			if err != nil {
				return nil, err
			}
			item.I18N = i18ns
		}
	}

	return &dictV1.ListDictEntryByTypeCodeResponse{
		Items: dtos,
	}, nil
}
