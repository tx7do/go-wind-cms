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

	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/ent/dicttype"
	"go-wind-cms/app/core/service/internal/data/ent/predicate"

	dictV1 "go-wind-cms/api/gen/go/dict/service/v1"
)

type DictTypeRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	dictEntryRepo *DictEntryRepo

	mapper *mapper.CopierMapper[dictV1.DictType, ent.DictType]

	repository *entCrud.Repository[
		ent.DictTypeQuery, ent.DictTypeSelect,
		ent.DictTypeCreate, ent.DictTypeCreateBulk,
		ent.DictTypeUpdate, ent.DictTypeUpdateOne,
		ent.DictTypeDelete,
		predicate.DictType,
		dictV1.DictType, ent.DictType,
	]
}

func NewDictTypeRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
	dictEntryRepo *DictEntryRepo,
) *DictTypeRepo {
	repo := &DictTypeRepo{
		log:           ctx.NewLoggerHelper("dict-type/repo/admin-service"),
		entClient:     entClient,
		dictEntryRepo: dictEntryRepo,
		mapper:        mapper.NewCopierMapper[dictV1.DictType, ent.DictType](),
	}

	repo.init()

	return repo
}

func (r *DictTypeRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.DictTypeQuery, ent.DictTypeSelect,
		ent.DictTypeCreate, ent.DictTypeCreateBulk,
		ent.DictTypeUpdate, ent.DictTypeUpdateOne,
		ent.DictTypeDelete,
		predicate.DictType,
		dictV1.DictType, ent.DictType,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())
}

func (r *DictTypeRepo) count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error) {
	builder := r.entClient.Client().DictType.Query()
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

func (r *DictTypeRepo) Count(ctx context.Context, req *paginationV1.PagingRequest) (int, error) {
	builder := r.entClient.Client().DictType.Query()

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

func (r *DictTypeRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*dictV1.ListDictTypeResponse, error) {
	if req == nil {
		return nil, dictV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().DictType.Query()

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &dictV1.ListDictTypeResponse{Total: 0, Items: nil}, nil
	}

	return &dictV1.ListDictTypeResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

func (r *DictTypeRepo) IsExist(ctx context.Context, id int64) (bool, error) {
	exist, err := r.entClient.Client().DictType.Query().
		Where(dicttype.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query exist failed: %s", err.Error())
		return false, dictV1.ErrorInternalServerError("query exist failed")
	}
	return exist, nil
}

func (r *DictTypeRepo) Get(ctx context.Context, req *dictV1.GetDictTypeRequest) (*dictV1.DictType, error) {
	if req == nil {
		return nil, dictV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().DictType.Query()

	var whereCond []func(s *sql.Selector)
	switch req.QueryBy.(type) {
	default:
	case *dictV1.GetDictTypeRequest_Id:
		whereCond = append(whereCond, dicttype.IDEQ(req.GetId()))
	case *dictV1.GetDictTypeRequest_Code:
		// type_code 仅在 (tenant_id, type_code) 维度唯一，平台上下文(tid=0)下按 type_code 查询
		// 会跨租户匹配多行导致 .Only() 报 not singular，且会泄露其他租户字典类型。
		// 仅允许在具名租户上下文(tid>0)下按 type_code 查询。
		if _, hasTenant := maybeTenantFromViewer(ctx); !hasTenant {
			return nil, dictV1.ErrorBadRequest("tenant scope required to query dict type by code")
		}
		builder.Where(dicttype.TypeCodeEQ(req.GetCode()))
	}

	dto, err := r.repository.Get(ctx, builder, req.GetViewMask(), whereCond...)
	if err != nil {
		return nil, err
	}

	return dto, err
}

func (r *DictTypeRepo) Create(ctx context.Context, req *dictV1.CreateDictTypeRequest) (err error) {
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

	builder := tx.DictType.Create().
		SetNillableTenantID(req.Data.TenantId).
		SetNillableTypeCode(req.Data.TypeCode).
		SetNillableTypeName(req.Data.TypeName).
		SetNillableSortOrder(req.Data.SortOrder).
		SetNillableIsEnabled(req.Data.IsEnabled).
		SetNillableCreatedBy(req.Data.CreatedBy).
		SetCreatedAt(time.Now())

	if req.Data.Id != nil {
		builder.SetID(req.GetData().GetId())
	}

	if _, err = builder.Save(ctx); err != nil {
		r.log.Errorf("insert dict type failed: %s", err.Error())
		return dictV1.ErrorInternalServerError("insert dict type failed")
	}

	return nil
}

func (r *DictTypeRepo) Update(ctx context.Context, req *dictV1.UpdateDictTypeRequest) (err error) {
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
			createReq := &dictV1.CreateDictTypeRequest{Data: req.Data}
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

	builder := tx.DictType.UpdateOneID(req.GetId())
	// 租户作用域：仅更新本租户字典类型，避免跨租户改他人数据（按 hasTenant 条件加）
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		builder.Where(dicttype.TenantIDEQ(tid))
	}
	callerUserID, hasUser := viewerUserIDFromContext(ctx)
	_, err = r.repository.UpdateOne(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *dictV1.DictType) {
			builder.
				SetNillableTypeName(req.Data.TypeName).
				SetNillableSortOrder(req.Data.SortOrder).
				SetNillableIsEnabled(req.Data.IsEnabled).
				SetUpdatedAt(time.Now())

			// updated_by 强制取调用者身份，保证审计归属真实，忽略客户端值
			if hasUser {
				builder.SetUpdatedBy(callerUserID)
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(dicttype.FieldID, req.GetId()))
		},
	)
	if err != nil {
		r.log.Errorf("update dict type failed: %s", err.Error())
		return dictV1.ErrorInternalServerError("update dict type failed")
	}

	return err
}

func (r *DictTypeRepo) Delete(ctx context.Context, id int64) (err error) {
	if id == 0 {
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

	// 级联清理该类型下的所有字典项及其多语言数据
	if err = r.dictEntryRepo.CleanByTypeID(ctx, tx, id); err != nil {
		return err
	}

	// 删除字典类型本身（事务内）
	delBuilder := tx.DictType.DeleteOneID(id)
	// 租户作用域：仅删除本租户字典类型，避免跨租户删他人数据（按 hasTenant 条件加）
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		delBuilder.Where(dicttype.TenantIDEQ(tid))
	}
	if err = delBuilder.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return dictV1.ErrorNotFound("dict not found")
		}

		r.log.Errorf("delete one data failed: %s", err.Error())

		return dictV1.ErrorInternalServerError("delete failed")
	}

	return nil
}

func (r *DictTypeRepo) BatchDelete(ctx context.Context, ids []int64) (err error) {
	if len(ids) == 0 {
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

	// 级联清理每个类型下的所有字典项及其多语言数据
	for _, id := range ids {
		if err = r.dictEntryRepo.CleanByTypeID(ctx, tx, id); err != nil {
			return err
		}
	}

	// 删除字典类型本身（事务内）
	delBuilder := tx.DictType.Delete().Where(dicttype.IDIn(ids...))
	// 租户作用域：仅删除本租户字典类型，避免跨租户删他人数据（按 hasTenant 条件加）
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		delBuilder.Where(dicttype.TenantIDEQ(tid))
	}
	if _, err = delBuilder.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return dictV1.ErrorNotFound("dict not found")
		}

		r.log.Errorf("delete one data failed: %s", err.Error())

		return dictV1.ErrorInternalServerError("delete failed")
	}

	return nil
}
