package data

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"

	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"

	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/ent/category"
	"go-wind-cms/app/core/service/internal/data/ent/componentdefinition"
	"go-wind-cms/app/core/service/internal/data/ent/contentmodel"
	"go-wind-cms/app/core/service/internal/data/ent/contentmodeltranslation"
	"go-wind-cms/app/core/service/internal/data/ent/fielddefinition"
	"go-wind-cms/app/core/service/internal/data/ent/fielddefinitiontranslation"
	"go-wind-cms/app/core/service/internal/data/ent/predicate"
	"go-wind-cms/app/core/service/internal/data/ent/schema"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
)

var (
	// relationEntityTypeWhitelist relation 字段允许引用的实体类型白名单。
	relationEntityTypeWhitelist = map[string]bool{
		"post":     true,
		"page":     true,
		"category": true,
		"tag":      true,
	}
	// mediaRefPrefix image/file 字段值的字符串化引用前缀。
	mediaRefPrefix = "media_asset:"
)

// ContentModelRepo 内容模型仓库：模型 CRUD 与 fields/translations 级联读写，
// 以及字段值校验（ValidateValues，供内容服务在写入 custom_fields 前调用）。
type ContentModelRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper *mapper.CopierMapper[contentV1.ContentModel, ent.ContentModel]

	fieldMapper        *mapper.CopierMapper[contentV1.FieldDefinition, ent.FieldDefinition]
	modelTrMapper      *mapper.CopierMapper[contentV1.ContentModelTranslation, ent.ContentModelTranslation]
	fieldTrMapper      *mapper.CopierMapper[contentV1.FieldDefinitionTranslation, ent.FieldDefinitionTranslation]
	typeConverter      *mapper.EnumTypeConverter[contentV1.FieldDefinition_Type, fielddefinition.Type]
	relationConverter  *mapper.CopierMapper[contentV1.RelationConfig, schema.RelationConfig]
	componentConverter *mapper.CopierMapper[contentV1.ComponentConfig, schema.ComponentConfig]
	componentMapper    *mapper.CopierMapper[contentV1.ComponentDefinition, ent.ComponentDefinition]

	repository *entCrud.Repository[
		ent.ContentModelQuery, ent.ContentModelSelect,
		ent.ContentModelCreate, ent.ContentModelCreateBulk,
		ent.ContentModelUpdate, ent.ContentModelUpdateOne,
		ent.ContentModelDelete,
		predicate.ContentModel,
		contentV1.ContentModel, ent.ContentModel,
	]
}

func NewContentModelRepo(ctx *bootstrap.Context, entClient *entCrud.EntClient[*ent.Client]) *ContentModelRepo {
	repo := &ContentModelRepo{
		log:           ctx.NewLoggerHelper("content-model/repo/core-service"),
		entClient:     entClient,
		mapper:        mapper.NewCopierMapper[contentV1.ContentModel, ent.ContentModel](),
		fieldMapper:   mapper.NewCopierMapper[contentV1.FieldDefinition, ent.FieldDefinition](),
		modelTrMapper: mapper.NewCopierMapper[contentV1.ContentModelTranslation, ent.ContentModelTranslation](),
		fieldTrMapper: mapper.NewCopierMapper[contentV1.FieldDefinitionTranslation, ent.FieldDefinitionTranslation](),
		typeConverter: mapper.NewEnumTypeConverter[contentV1.FieldDefinition_Type, fielddefinition.Type](
			contentV1.FieldDefinition_Type_name, contentV1.FieldDefinition_Type_value,
		),
		relationConverter:  mapper.NewCopierMapper[contentV1.RelationConfig, schema.RelationConfig](),
		componentConverter: mapper.NewCopierMapper[contentV1.ComponentConfig, schema.ComponentConfig](),
		componentMapper:    mapper.NewCopierMapper[contentV1.ComponentDefinition, ent.ComponentDefinition](),
	}

	repo.init()

	return repo
}

func (r *ContentModelRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.ContentModelQuery, ent.ContentModelSelect,
		ent.ContentModelCreate, ent.ContentModelCreateBulk,
		ent.ContentModelUpdate, ent.ContentModelUpdateOne,
		ent.ContentModelDelete,
		predicate.ContentModel,
		contentV1.ContentModel, ent.ContentModel,
	](r.mapper)

	for _, m := range []*mapper.CopierMapper[contentV1.ContentModelTranslation, ent.ContentModelTranslation]{r.modelTrMapper} {
		m.AppendConverters(copierutil.NewTimeStringConverterPair())
		m.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())
	}
	for _, m := range []*mapper.CopierMapper[contentV1.FieldDefinitionTranslation, ent.FieldDefinitionTranslation]{r.fieldTrMapper} {
		m.AppendConverters(copierutil.NewTimeStringConverterPair())
		m.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())
	}
}

func (r *ContentModelRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*contentV1.ListContentModelResponse, error) {
	if req == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().ContentModel.Query()

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &contentV1.ListContentModelResponse{Total: 0, Items: nil}, nil
	}

	return &contentV1.ListContentModelResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

func (r *ContentModelRepo) Count(ctx context.Context, req *paginationV1.PagingRequest) (int, error) {
	builder := r.entClient.Client().ContentModel.Query()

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
		return 0, contentV1.ErrorInternalServerError("query count failed")
	}

	return count, nil
}

func (r *ContentModelRepo) Get(ctx context.Context, req *contentV1.GetContentModelRequest) (*contentV1.ContentModel, error) {
	if req == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().ContentModel.Query()

	switch req.QueryBy.(type) {
	case *contentV1.GetContentModelRequest_Id:
		builder.Where(contentmodel.IDEQ(req.GetId()))
	case *contentV1.GetContentModelRequest_Code:
		builder.Where(contentmodel.CodeEQ(req.GetCode()))
	default:
		return nil, contentV1.ErrorBadRequest("invalid query_by value")
	}

	entity, err := builder.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, contentV1.ErrorNotFound("content model not found")
		}
		r.log.Errorf("query content model failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("query content model failed")
	}

	dto := r.mapper.ToDTO(entity)

	// 填充字段定义与翻译（Get 详情默认全量返回）
	if err := r.fillModelAssociations(ctx, dto); err != nil {
		return nil, err
	}

	return dto, nil
}

func (r *ContentModelRepo) Create(ctx context.Context, req *contentV1.CreateContentModelRequest) (*contentV1.ContentModel, error) {
	if req == nil || req.Data == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	var err error
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("start transaction failed")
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
			err = contentV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	builder := tx.ContentModel.Create().
		SetNillableTenantID(req.Data.TenantId).
		SetNillableName(req.Data.Name).
		SetNillableCode(req.Data.Code).
		SetNillableDescription(req.Data.Description).
		SetNillableSortOrder(req.Data.SortOrder).
		SetNillableCreatedBy(req.Data.CreatedBy).
		SetCreatedAt(time.Now())

	var entity *ent.ContentModel
	if entity, err = builder.Save(ctx); err != nil {
		r.log.Errorf("insert content model failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("insert content model failed")
	}

	if err = r.batchCreateFields(ctx, tx, entity.ID, req.Data.Fields); err != nil {
		return nil, err
	}

	if err = r.batchCreateModelTranslations(ctx, tx, entity.ID, req.Data.Translations); err != nil {
		return nil, err
	}

	dto := r.mapper.ToDTO(entity)
	return dto, nil
}

func (r *ContentModelRepo) Update(ctx context.Context, req *contentV1.UpdateContentModelRequest) (*contentV1.ContentModel, error) {
	if req == nil || req.Data == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	var err error
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("start transaction failed")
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
			err = contentV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	// 租户作用域：UpdateOneID 是 ent 变更路径，TenantPrivacy 不覆盖也无法加 Where，
	// 先按 id+租户做作用域存在性检查（查询路径再叠一层显式租户谓词，双保险），
	// 跨租户/不存在一律 NotFound。
	scopedConds := []predicate.ContentModel{contentmodel.IDEQ(req.GetId())}
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		scopedConds = append(scopedConds, contentmodel.TenantIDEQ(tid))
	}
	scopedExist, sErr := tx.ContentModel.Query().
		Where(scopedConds...).
		Exist(ctx)
	if sErr != nil {
		r.log.Errorf("query content model exist failed: %s", sErr.Error())
		return nil, contentV1.ErrorInternalServerError("query content model exist failed")
	}
	if !scopedExist {
		return nil, contentV1.ErrorNotFound("content model not found")
	}

	updateBuilder := tx.ContentModel.UpdateOneID(req.GetId()).
		SetNillableName(req.Data.Name).
		SetNillableDescription(req.Data.Description).
		SetNillableSortOrder(req.Data.SortOrder).
		SetUpdatedAt(time.Now())

	entity, uErr := updateBuilder.Save(ctx)
	if uErr != nil {
		if ent.IsNotFound(uErr) {
			err = contentV1.ErrorNotFound("content model not found")
			return nil, err
		}
		r.log.Errorf("update content model failed: %s", uErr.Error())
		err = contentV1.ErrorInternalServerError("update content model failed")
		return nil, err
	}

	// 字段定义与翻译整体替换（对齐 post translations 惯例）
	if err = r.replaceFields(ctx, tx, req.GetId(), req.Data.Fields); err != nil {
		return nil, err
	}

	if err = r.replaceModelTranslations(ctx, tx, req.GetId(), req.Data.Translations); err != nil {
		return nil, err
	}

	dto := r.mapper.ToDTO(entity)
	return dto, nil
}

func (r *ContentModelRepo) Delete(ctx context.Context, req *contentV1.DeleteContentModelRequest) error {
	if req == nil {
		return contentV1.ErrorBadRequest("invalid parameter")
	}

	var err error
	var tx *ent.Tx
	tx, err = r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("start transaction failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("start transaction failed")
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
			err = contentV1.ErrorInternalServerError("transaction commit failed")
		}
	}()

	modelID := req.GetId()

	// 租户作用域：级联删除全部走 ent 变更路径（翻译/字段定义/模型），TenantPrivacy
	// 不覆盖。先按 id+租户做作用域存在性检查（显式租户谓词 + 查询路径 privacy 注入
	// 双保险），跨租户/不存在一律 NotFound，级联只可能命中本租户的模型。
	scopedConds := []predicate.ContentModel{contentmodel.IDEQ(modelID)}
	if tid, hasTenant := maybeTenantFromViewer(ctx); hasTenant {
		scopedConds = append(scopedConds, contentmodel.TenantIDEQ(tid))
	}
	scopedExist, sErr := tx.ContentModel.Query().
		Where(scopedConds...).
		Exist(ctx)
	if sErr != nil {
		r.log.Errorf("query content model exist failed: %s", sErr.Error())
		return contentV1.ErrorInternalServerError("query content model exist failed")
	}
	if !scopedExist {
		return contentV1.ErrorNotFound("content model not found")
	}

	// 级联清理：字段翻译 → 字段定义 → 模型翻译 → 模型
	fieldIDs, qErr := tx.FieldDefinition.Query().
		Where(fielddefinition.ContentModelIDEQ(modelID)).
		IDs(ctx)
	if qErr != nil {
		r.log.Errorf("query field definition ids failed: %s", qErr.Error())
		err = contentV1.ErrorInternalServerError("query field definition ids failed")
		return err
	}
	if len(fieldIDs) > 0 {
		if _, dErr := tx.FieldDefinitionTranslation.Delete().
			Where(fielddefinitiontranslation.FieldDefinitionIDIn(fieldIDs...)).
			Exec(ctx); dErr != nil {
			r.log.Errorf("delete field definition translations failed: %s", dErr.Error())
			err = contentV1.ErrorInternalServerError("delete field definition translations failed")
			return err
		}
	}
	if _, dErr := tx.FieldDefinition.Delete().
		Where(fielddefinition.ContentModelIDEQ(modelID)).
		Exec(ctx); dErr != nil {
		r.log.Errorf("delete field definitions failed: %s", dErr.Error())
		err = contentV1.ErrorInternalServerError("delete field definitions failed")
		return err
	}
	if _, dErr := tx.ContentModelTranslation.Delete().
		Where(contentmodeltranslation.ContentModelIDEQ(modelID)).
		Exec(ctx); dErr != nil {
		r.log.Errorf("delete content model translations failed: %s", dErr.Error())
		err = contentV1.ErrorInternalServerError("delete content model translations failed")
		return err
	}
	if dErr := tx.ContentModel.DeleteOneID(modelID).Exec(ctx); dErr != nil {
		if ent.IsNotFound(dErr) {
			err = contentV1.ErrorNotFound("content model not found")
			return err
		}
		r.log.Errorf("delete content model failed: %s", dErr.Error())
		err = contentV1.ErrorInternalServerError("delete content model failed")
		return err
	}

	return nil
}

// ListFieldDefinitions 列出模型下的字段定义（含各自翻译），供内容编辑器拉动态表单。
func (r *ContentModelRepo) ListFieldDefinitions(ctx context.Context, req *contentV1.ListFieldDefinitionsRequest) (*contentV1.ListFieldDefinitionsResponse, error) {
	if req == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}
	// component_id 非 0 时列组件字段（组件字段与模型字段同表，按归属二选一）
	if req.GetComponentId() > 0 {
		return r.listComponentFieldDefinitions(ctx, req.GetComponentId())
	}
	if req.GetContentModelId() == 0 {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	entities, err := r.entClient.Client().FieldDefinition.Query().
		Where(fielddefinition.ContentModelIDEQ(req.GetContentModelId())).
		Order(ent.Asc(fielddefinition.FieldSortOrder), ent.Asc(fielddefinition.FieldID)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query field definitions failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("query field definitions failed")
	}

	items := make([]*contentV1.FieldDefinition, 0, len(entities))
	for _, entity := range entities {
		dto := r.fieldDefinitionToDTO(entity)
		translations, tErr := r.listFieldTranslations(ctx, entity.ID)
		if tErr != nil {
			return nil, tErr
		}
		dto.Translations = translations
		items = append(items, dto)
	}

	return &contentV1.ListFieldDefinitionsResponse{
		Items: items,
		Total: int64(len(items)),
	}, nil
}

// ============ 关联读写辅助 ============

func (r *ContentModelRepo) fillModelAssociations(ctx context.Context, dto *contentV1.ContentModel) error {
	fields, err := r.entClient.Client().FieldDefinition.Query().
		Where(fielddefinition.ContentModelIDEQ(dto.GetId())).
		Order(ent.Asc(fielddefinition.FieldSortOrder), ent.Asc(fielddefinition.FieldID)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query field definitions failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("query field definitions failed")
	}

	dto.Fields = make([]*contentV1.FieldDefinition, 0, len(fields))
	for _, f := range fields {
		fieldDTO := r.fieldDefinitionToDTO(f)
		translations, tErr := r.listFieldTranslations(ctx, f.ID)
		if tErr != nil {
			return tErr
		}
		fieldDTO.Translations = translations
		dto.Fields = append(dto.Fields, fieldDTO)
	}

	modelTranslations, err := r.entClient.Client().ContentModelTranslation.Query().
		Where(contentmodeltranslation.ContentModelIDEQ(dto.GetId())).
		Order(ent.Asc(contentmodeltranslation.FieldID)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query content model translations failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("query content model translations failed")
	}
	for _, t := range modelTranslations {
		dto.Translations = append(dto.Translations, r.modelTrMapper.ToDTO(t))
	}

	return nil
}

func (r *ContentModelRepo) listFieldTranslations(ctx context.Context, fieldDefinitionID int64) ([]*contentV1.FieldDefinitionTranslation, error) {
	entities, err := r.entClient.Client().FieldDefinitionTranslation.Query().
		Where(fielddefinitiontranslation.FieldDefinitionIDEQ(fieldDefinitionID)).
		Order(ent.Asc(fielddefinitiontranslation.FieldID)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query field definition translations failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("query field definition translations failed")
	}

	dtos := make([]*contentV1.FieldDefinitionTranslation, 0, len(entities))
	for _, e := range entities {
		dtos = append(dtos, r.fieldTrMapper.ToDTO(e))
	}
	return dtos, nil
}

func (r *ContentModelRepo) fieldDefinitionToDTO(entity *ent.FieldDefinition) *contentV1.FieldDefinition {
	dto := &contentV1.FieldDefinition{
		Id:              trans.Ptr(entity.ID),
		ContentModelId:  entity.ContentModelID,
		Name:            entity.Name,
		Type:            r.typeConverter.ToDTO(entity.Type),
		Label:           entity.Label,
		Description:     entity.Description,
		Placeholder:     entity.Placeholder,
		IsRequired:      entity.IsRequired,
		ValidationRegex: entity.ValidationRegex,
		SortOrder:       entity.SortOrder,
		ComponentId:     entity.ComponentID,
	}
	if entity.Options != nil {
		dto.Options = *entity.Options
	}
	if entity.RelationConfig != nil {
		dto.RelationConfig = r.relationConverter.ToDTO(entity.RelationConfig)
	}
	if entity.ComponentConfig != nil {
		dto.ComponentConfig = r.componentConverter.ToDTO(entity.ComponentConfig)
	}
	return dto
}

func (r *ContentModelRepo) newFieldCreateBuilder(fd *ent.FieldDefinitionClient, data *contentV1.FieldDefinition) *ent.FieldDefinitionCreate {
	builder := fd.Create().
		SetNillableContentModelID(data.ContentModelId).
		SetNillableName(data.Name).
		SetNillableType(r.typeConverter.ToEntity(data.Type)).
		SetNillableLabel(data.Label).
		SetNillableDescription(data.Description).
		SetNillablePlaceholder(data.Placeholder).
		SetNillableIsRequired(data.IsRequired).
		SetNillableValidationRegex(data.ValidationRegex).
		SetNillableSortOrder(data.SortOrder).
		SetNillableCreatedBy(data.CreatedBy).
		SetCreatedAt(time.Now())

	if data.Options != nil {
		builder.SetOptions(&data.Options)
	}
	if data.RelationConfig != nil {
		if rc := r.relationConverter.ToEntity(data.RelationConfig); rc != nil {
			builder.SetRelationConfig(rc)
		}
	}
	builder.SetNillableComponentID(data.ComponentId)
	if data.ComponentConfig != nil {
		if cc := r.componentConverter.ToEntity(data.ComponentConfig); cc != nil {
			builder.SetComponentConfig(cc)
		}
	}

	return builder
}

func (r *ContentModelRepo) batchCreateFields(ctx context.Context, tx *ent.Tx, modelID int64, fields []*contentV1.FieldDefinition) error {
	for _, f := range fields {
		if f == nil || f.GetName() == "" {
			return contentV1.ErrorBadRequest("field definition name is required")
		}
		f.ContentModelId = trans.Ptr(modelID)
		created, err := r.newFieldCreateBuilder(tx.FieldDefinition, f).Save(ctx)
		if err != nil {
			r.log.Errorf("insert field definition failed: %s", err.Error())
			return contentV1.ErrorInternalServerError("insert field definition failed")
		}
		for _, tr := range f.Translations {
			if tr == nil {
				continue
			}
			tr.FieldDefinitionId = trans.Ptr(created.ID)
			if _, err = tx.FieldDefinitionTranslation.Create().
				SetNillableFieldDefinitionID(tr.FieldDefinitionId).
				SetNillableLanguageCode(tr.LanguageCode).
				SetNillableLabel(tr.Label).
				SetNillableDescription(tr.Description).
				SetNillablePlaceholder(tr.Placeholder).
				SetNillableCreatedBy(tr.CreatedBy).
				SetCreatedAt(time.Now()).
				Save(ctx); err != nil {
				r.log.Errorf("insert field definition translation failed: %s", err.Error())
				return contentV1.ErrorInternalServerError("insert field definition translation failed")
			}
		}
	}
	return nil
}

func (r *ContentModelRepo) replaceFields(ctx context.Context, tx *ent.Tx, modelID int64, fields []*contentV1.FieldDefinition) error {
	// 清旧（含字段翻译）
	oldIDs, err := tx.FieldDefinition.Query().
		Where(fielddefinition.ContentModelIDEQ(modelID)).
		IDs(ctx)
	if err != nil {
		r.log.Errorf("query old field definition ids failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("query old field definition ids failed")
	}
	if len(oldIDs) > 0 {
		if _, err = tx.FieldDefinitionTranslation.Delete().
			Where(fielddefinitiontranslation.FieldDefinitionIDIn(oldIDs...)).
			Exec(ctx); err != nil {
			r.log.Errorf("delete old field translations failed: %s", err.Error())
			return contentV1.ErrorInternalServerError("delete old field translations failed")
		}
	}
	if _, err = tx.FieldDefinition.Delete().
		Where(fielddefinition.ContentModelIDEQ(modelID)).
		Exec(ctx); err != nil {
		r.log.Errorf("delete old field definitions failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("delete old field definitions failed")
	}

	return r.batchCreateFields(ctx, tx, modelID, fields)
}

func (r *ContentModelRepo) batchCreateModelTranslations(ctx context.Context, tx *ent.Tx, modelID int64, translations []*contentV1.ContentModelTranslation) error {
	for _, tr := range translations {
		if tr == nil || tr.GetLanguageCode() == "" {
			continue
		}
		tr.ContentModelId = trans.Ptr(modelID)
		if _, err := tx.ContentModelTranslation.Create().
			SetNillableContentModelID(tr.ContentModelId).
			SetNillableLanguageCode(tr.LanguageCode).
			SetNillableName(tr.Name).
			SetNillableDescription(tr.Description).
			SetNillableCreatedBy(tr.CreatedBy).
			SetCreatedAt(time.Now()).
			Save(ctx); err != nil {
			r.log.Errorf("insert content model translation failed: %s", err.Error())
			return contentV1.ErrorInternalServerError("insert content model translation failed")
		}
	}
	return nil
}

func (r *ContentModelRepo) replaceModelTranslations(ctx context.Context, tx *ent.Tx, modelID int64, translations []*contentV1.ContentModelTranslation) error {
	if _, err := tx.ContentModelTranslation.Delete().
		Where(contentmodeltranslation.ContentModelIDEQ(modelID)).
		Exec(ctx); err != nil {
		r.log.Errorf("delete old model translations failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("delete old model translations failed")
	}
	return r.batchCreateModelTranslations(ctx, tx, modelID, translations)
}

// ============ 字段值校验 ============

// ResolveModelIDByCategories 返回分类列表里第一个绑定模型的 ID（0=无绑定）。
// 用于 Post 写入 custom_fields 前解析其所属分类链上的模型。
func (r *ContentModelRepo) ResolveModelIDByCategories(ctx context.Context, categoryIds []int64) int64 {
	if len(categoryIds) == 0 {
		return 0
	}

	entities, err := r.entClient.Client().Category.Query().
		Where(category.IDIn(categoryIds...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query categories for model resolution failed: %s", err.Error())
		return 0
	}

	for _, c := range entities {
		if c.ContentModelID != nil && *c.ContentModelID != 0 {
			return *c.ContentModelID
		}
	}

	return 0
}

// ValidateValues 校验 custom_fields 的值符合绑定模型的字段定义。
// 校验项：必填、text 正则、number 可解析、image/file 引用格式（media_asset:ID）、
// relation 引用格式（entity:ID）+ 实体类型白名单 + 目标实体存在性与租户归属
// （AllowCrossTenant=false 时目标 tenant_id 必须等于当前租户）。
// 未在模型字段定义中的多余键会被拒绝，防止匿名写入任意键。
func (r *ContentModelRepo) ValidateValues(ctx context.Context, contentModelID int64, customFields map[string]string, tenantID int64) error {
	if contentModelID == 0 {
		// 未绑定模型：customFields 必须为空，防止绕过模型校验写入任意键
		if len(customFields) > 0 {
			return contentV1.ErrorBadRequest("custom fields are not allowed without a bound content model")
		}
		return nil
	}

	fieldEntities, err := r.entClient.Client().FieldDefinition.Query().
		Where(fielddefinition.ContentModelIDEQ(contentModelID)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query field definitions for validation failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("query field definitions failed")
	}

	// derefStr 解引用 *string（ent Nillable 字段），nil 安全返回空串
	derefStr := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}

	defMap := make(map[string]*ent.FieldDefinition, len(fieldEntities))
	for _, f := range fieldEntities {
		defMap[derefStr(f.Name)] = f
	}

	// 多余键检查
	for key := range customFields {
		if _, ok := defMap[key]; !ok {
			return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q is not defined in the bound content model", key))
		}
	}

	for _, def := range fieldEntities {
		name := derefStr(def.Name)
		value, exists := customFields[name]

		isRequired := def.IsRequired != nil && *def.IsRequired
		if isRequired && (!exists || strings.TrimSpace(value) == "") {
			return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q is required", name))
		}
		if !exists || value == "" {
			continue
		}

		fieldType := fielddefinition.DefaultType
		if def.Type != nil {
			fieldType = *def.Type
		}

		switch fieldType {
		case fielddefinition.TypeFIELD_TYPE_TEXT:
			if def.ValidationRegex != nil && *def.ValidationRegex != "" {
				re, cErr := regexp.Compile(*def.ValidationRegex)
				if cErr != nil {
					return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q has an invalid validation regex", name))
				}
				if !re.MatchString(value) {
					return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q does not match the validation rule", name))
				}
			}

		case fielddefinition.TypeFIELD_TYPE_NUMBER:
			if _, pErr := strconv.ParseFloat(value, 64); pErr != nil {
				return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q must be a number", name))
			}

		case fielddefinition.TypeFIELD_TYPE_IMAGE, fielddefinition.TypeFIELD_TYPE_FILE:
			id, ok := parseStringRef(value, mediaRefPrefix)
			if !ok {
				return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q must be a media reference like %s<id>", name, mediaRefPrefix))
			}
			// 媒体归属校验：存在且属于当前租户（与站点配置读取的字段裁剪同理，防止跨租户引用）
			media, mErr := r.entClient.Client().MediaAsset.Get(ctx, id)
			if mErr != nil {
				return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q references a non-existent media asset", name))
			}
			if media.TenantID != nil && tenantID != 0 && *media.TenantID != tenantID {
				return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q references a media asset from another tenant", name))
			}

		case fielddefinition.TypeFIELD_TYPE_RELATION:
			if def.RelationConfig == nil {
				return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q is a relation without relation config", name))
			}
			entityType, id, ok := parseEntityRef(value)
			if !ok {
				return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q must be an entity reference like post:<id>", name))
			}
			if !relationEntityTypeWhitelist[entityType] {
				return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q references an unsupported entity type %q", name, entityType))
			}
			if def.RelationConfig.TargetEntityType != "" && def.RelationConfig.TargetEntityType != entityType {
				return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q must reference a %s", name, def.RelationConfig.TargetEntityType))
			}
			targetTenant, tErr := r.queryEntityTenant(ctx, entityType, id)
			if tErr != nil {
				return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q references a non-existent %s", name, entityType))
			}
			if !def.RelationConfig.AllowCrossTenant && tenantID != 0 && targetTenant != tenantID {
				return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q references a %s from another tenant", name, entityType))
			}

		case fielddefinition.TypeFIELD_TYPE_COMPONENT, fielddefinition.TypeFIELD_TYPE_DYNAMIC_ZONE:
			if vErr := r.validateComponentFieldValue(ctx, def, name, value, tenantID); vErr != nil {
				return vErr
			}
		}
	}

	return nil
}

// parseStringRef 解析 "<prefix><id>" 形式的字符串化引用。
func parseStringRef(value, prefix string) (int64, bool) {
	if !strings.HasPrefix(value, prefix) {
		return 0, false
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(value, prefix), 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return int64(id), true
}

// parseEntityRef 解析 "entity:id" 形式的关联引用。
func parseEntityRef(value string) (string, int64, bool) {
	parts := strings.SplitN(value, ":", 2)
	if len(parts) != 2 {
		return "", 0, false
	}
	entityType := strings.ToLower(strings.TrimSpace(parts[0]))
	id, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
	if err != nil || id == 0 {
		return "", 0, false
	}
	return entityType, int64(id), true
}

// queryEntityTenant 查询目标实体的租户归属（白名单实体类型）。
func (r *ContentModelRepo) queryEntityTenant(ctx context.Context, entityType string, id int64) (int64, error) {
	var tenantID *int64
	var err error
	switch entityType {
	case "post":
		var e *ent.Post
		if e, err = r.entClient.Client().Post.Get(ctx, id); err == nil {
			tenantID = e.TenantID
		}
	case "page":
		var e *ent.Page
		if e, err = r.entClient.Client().Page.Get(ctx, id); err == nil {
			tenantID = e.TenantID
		}
	case "category":
		var e *ent.Category
		if e, err = r.entClient.Client().Category.Get(ctx, id); err == nil {
			tenantID = e.TenantID
		}
	case "tag":
		var e *ent.Tag
		if e, err = r.entClient.Client().Tag.Get(ctx, id); err == nil {
			tenantID = e.TenantID
		}
	default:
		return 0, fmt.Errorf("unsupported entity type: %s", entityType)
	}
	if err != nil {
		return 0, err
	}
	if tenantID == nil {
		return 0, nil
	}
	return *tenantID, nil
}

// ============ 组件定义（Components / 可重复字段组 / 动态区，见设计文档 §2/§5） ============

// listComponentFieldDefinitions 列组件字段（与模型字段同表，按 component_id 归属）。
func (r *ContentModelRepo) listComponentFieldDefinitions(ctx context.Context, componentID int64) (*contentV1.ListFieldDefinitionsResponse, error) {
	entities, err := r.entClient.Client().FieldDefinition.Query().
		Where(fielddefinition.ComponentIDEQ(componentID)).
		Order(ent.Asc(fielddefinition.FieldSortOrder), ent.Asc(fielddefinition.FieldID)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query component field definitions failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("query field definitions failed")
	}
	items := make([]*contentV1.FieldDefinition, 0, len(entities))
	for _, entity := range entities {
		dto := r.fieldDefinitionToDTO(entity)
		translations, tErr := r.listFieldTranslations(ctx, entity.ID)
		if tErr != nil {
			return nil, tErr
		}
		dto.Translations = translations
		items = append(items, dto)
	}
	return &contentV1.ListFieldDefinitionsResponse{Items: items, Total: int64(len(items))}, nil
}

// ListComponentDefinitions 组件定义列表（含字段数统计）。
func (r *ContentModelRepo) ListComponentDefinitions(ctx context.Context, req *paginationV1.PagingRequest) (*contentV1.ListComponentDefinitionsResponse, error) {
	builder := r.entClient.Client().ComponentDefinition.Query()
	total, err := builder.Clone().Count(ctx)
	if err != nil {
		r.log.Errorf("count component definitions failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("list component definitions failed")
	}
	rows, err := builder.Order(ent.Desc(componentdefinition.FieldID)).All(ctx)
	if err != nil {
		r.log.Errorf("list component definitions failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("list component definitions failed")
	}

	counts, cErr := r.componentFieldCounts(ctx)
	if cErr != nil {
		return nil, cErr
	}
	items := make([]*contentV1.ComponentDefinition, 0, len(rows))
	for _, row := range rows {
		dto := r.componentMapper.ToDTO(row)
		dto.FieldCount = trans.Ptr(counts[row.ID])
		items = append(items, dto)
	}
	return &contentV1.ListComponentDefinitionsResponse{Items: items, Total: int64(total)}, nil
}

// componentFieldCounts 一次查询统计各组件的字段数（组件字段行 component_id 非空）。
func (r *ContentModelRepo) componentFieldCounts(ctx context.Context) (map[int64]uint32, error) {
	rows, err := r.entClient.Client().FieldDefinition.Query().
		Where(fielddefinition.ComponentIDNotNil()).
		Select(fielddefinition.FieldComponentID).
		All(ctx)
	if err != nil {
		r.log.Errorf("count component fields failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("count component fields failed")
	}
	counts := make(map[int64]uint32)
	for _, row := range rows {
		if row.ComponentID != nil {
			counts[*row.ComponentID]++
		}
	}
	return counts, nil
}

// GetComponentDefinition 组件定义详情。
func (r *ContentModelRepo) GetComponentDefinition(ctx context.Context, id int64) (*contentV1.ComponentDefinition, error) {
	row, err := r.entClient.Client().ComponentDefinition.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, contentV1.ErrorNotFound("component definition not found")
		}
		r.log.Errorf("get component definition failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("get component definition failed")
	}
	dto := r.componentMapper.ToDTO(row)
	counts, cErr := r.componentFieldCounts(ctx)
	if cErr != nil {
		return nil, cErr
	}
	dto.FieldCount = trans.Ptr(counts[row.ID])
	return dto, nil
}

// CreateComponentDefinition 创建组件定义（code 租户内唯一；字段经 FieldDefinition 面另行保存）。
func (r *ContentModelRepo) CreateComponentDefinition(ctx context.Context, dto *contentV1.ComponentDefinition) (*contentV1.ComponentDefinition, error) {
	code := strings.TrimSpace(dto.GetCode())
	if code == "" || strings.TrimSpace(dto.GetName()) == "" {
		return nil, contentV1.ErrorBadRequest("component code and name are required")
	}
	exists, err := r.entClient.Client().ComponentDefinition.Query().
		Where(componentdefinition.CodeEQ(code)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("check component code failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("create component definition failed")
	}
	if exists {
		return nil, contentV1.ErrorConflict("component code %q already exists", code)
	}
	row, err := r.entClient.Client().ComponentDefinition.Create().
		SetCode(code).
		SetName(dto.GetName()).
		SetNillableDescription(dto.Description).
		Save(ctx)
	if err != nil {
		r.log.Errorf("create component definition failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("create component definition failed")
	}
	return r.componentMapper.ToDTO(row), nil
}

// UpdateComponentDefinition 更新组件定义（code 创建后不可改——模型字段按 code 引用）。
func (r *ContentModelRepo) UpdateComponentDefinition(ctx context.Context, id int64, dto *contentV1.ComponentDefinition) (*contentV1.ComponentDefinition, error) {
	// 归属校验：UpdateOneID 是 ent 变更路径，TenantPrivacy 不覆盖，无条件先做
	// 作用域读（Get 走 ent 查询，租户视图下自动注入 tenant_id 过滤），
	// 跨租户/不存在一律 NotFound——不能只在改 code 的分支才读。
	existing, err := r.entClient.Client().ComponentDefinition.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, contentV1.ErrorNotFound("component definition not found")
		}
		return nil, contentV1.ErrorInternalServerError("update component definition failed")
	}
	if dto.Code != nil && strings.TrimSpace(dto.GetCode()) != "" && existing.Code != strings.TrimSpace(dto.GetCode()) {
		return nil, contentV1.ErrorBadRequest("component code is immutable")
	}
	builder := r.entClient.Client().ComponentDefinition.UpdateOneID(id)
	if dto.Name != nil {
		if strings.TrimSpace(dto.GetName()) == "" {
			return nil, contentV1.ErrorBadRequest("component name is required")
		}
		builder.SetName(dto.GetName())
	}
	if dto.Description != nil {
		builder.SetNillableDescription(dto.Description)
	}
	row, err := builder.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, contentV1.ErrorNotFound("component definition not found")
		}
		r.log.Errorf("update component definition failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("update component definition failed")
	}
	return r.componentMapper.ToDTO(row), nil
}

// DeleteComponentDefinition 删除组件定义：被模型字段的 component_config 按 code
// 引用时拒绝（先解绑再删）；组件自身字段随删（含翻译）。
func (r *ContentModelRepo) DeleteComponentDefinition(ctx context.Context, id int64) error {
	row, err := r.entClient.Client().ComponentDefinition.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return contentV1.ErrorNotFound("component definition not found")
		}
		return contentV1.ErrorInternalServerError("delete component definition failed")
	}

	refs, err := r.entClient.Client().FieldDefinition.Query().
		Where(fielddefinition.TypeIn(
			fielddefinition.TypeFIELD_TYPE_COMPONENT,
			fielddefinition.TypeFIELD_TYPE_DYNAMIC_ZONE,
		)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query component references failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("delete component definition failed")
	}
	for _, fd := range refs {
		cc := fd.ComponentConfig
		if cc == nil {
			continue
		}
		if cc.ComponentCode == row.Code || containsString(cc.AllowedComponentCodes, row.Code) {
			return contentV1.ErrorConflict("component %q is referenced by model fields; unbind it first", row.Code)
		}
	}

	fieldIDs, err := r.entClient.Client().FieldDefinition.Query().
		Where(fielddefinition.ComponentIDEQ(id)).
		IDs(ctx)
	if err != nil {
		r.log.Errorf("query component field ids failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("delete component definition failed")
	}
	if len(fieldIDs) > 0 {
		if _, err = r.entClient.Client().FieldDefinitionTranslation.Delete().
			Where(fielddefinitiontranslation.FieldDefinitionIDIn(fieldIDs...)).
			Exec(ctx); err != nil {
			r.log.Errorf("delete component field translations failed: %s", err.Error())
			return contentV1.ErrorInternalServerError("delete component definition failed")
		}
		if _, err = r.entClient.Client().FieldDefinition.Delete().
			Where(fielddefinition.ComponentIDEQ(id)).
			Exec(ctx); err != nil {
			r.log.Errorf("delete component fields failed: %s", err.Error())
			return contentV1.ErrorInternalServerError("delete component definition failed")
		}
	}
	if err = r.entClient.Client().ComponentDefinition.DeleteOneID(id).Exec(ctx); err != nil {
		r.log.Errorf("delete component definition failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("delete component definition failed")
	}
	return nil
}

// SaveComponentFieldDefinitions 整体替换组件字段集（replace 语义，同模型字段）。
func (r *ContentModelRepo) SaveComponentFieldDefinitions(ctx context.Context, componentID int64, fields []*contentV1.FieldDefinition) (*contentV1.ListFieldDefinitionsResponse, error) {
	if _, err := r.entClient.Client().ComponentDefinition.Get(ctx, componentID); err != nil {
		if ent.IsNotFound(err) {
			return nil, contentV1.ErrorNotFound("component definition not found")
		}
		return nil, contentV1.ErrorInternalServerError("save component fields failed")
	}

	tx, err := r.entClient.Client().Tx(ctx)
	if err != nil {
		r.log.Errorf("begin tx failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("save component fields failed")
	}
	rollback := func() { _ = tx.Rollback() }

	oldIDs, err := tx.FieldDefinition.Query().
		Where(fielddefinition.ComponentIDEQ(componentID)).
		IDs(ctx)
	if err != nil {
		rollback()
		r.log.Errorf("query old component field ids failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("save component fields failed")
	}
	if len(oldIDs) > 0 {
		if _, err = tx.FieldDefinitionTranslation.Delete().
			Where(fielddefinitiontranslation.FieldDefinitionIDIn(oldIDs...)).
			Exec(ctx); err != nil {
			rollback()
			r.log.Errorf("delete old component field translations failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("save component fields failed")
		}
		if _, err = tx.FieldDefinition.Delete().
			Where(fielddefinition.ComponentIDEQ(componentID)).
			Exec(ctx); err != nil {
			rollback()
			r.log.Errorf("delete old component fields failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("save component fields failed")
		}
	}
	for _, f := range fields {
		if f == nil || f.GetName() == "" {
			rollback()
			return nil, contentV1.ErrorBadRequest("field definition name is required")
		}
		if f.GetType() == contentV1.FieldDefinition_FIELD_TYPE_COMPONENT ||
			f.GetType() == contentV1.FieldDefinition_FIELD_TYPE_DYNAMIC_ZONE {
			rollback()
			return nil, contentV1.ErrorBadRequest("nested component fields are not supported")
		}
		f.ComponentId = trans.Ptr(componentID)
		created, err := r.newFieldCreateBuilder(tx.FieldDefinition, f).Save(ctx)
		if err != nil {
			rollback()
			r.log.Errorf("insert component field definition failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("save component fields failed")
		}
		for _, tr := range f.Translations {
			if tr == nil {
				continue
			}
			tr.FieldDefinitionId = trans.Ptr(created.ID)
			if _, err = tx.FieldDefinitionTranslation.Create().
				SetNillableFieldDefinitionID(tr.FieldDefinitionId).
				SetNillableLanguageCode(tr.LanguageCode).
				SetNillableLabel(tr.Label).
				SetNillableDescription(tr.Description).
				SetNillablePlaceholder(tr.Placeholder).
				SetNillableCreatedBy(tr.CreatedBy).
				SetCreatedAt(time.Now()).
				Save(ctx); err != nil {
				rollback()
				r.log.Errorf("insert component field translation failed: %s", err.Error())
				return nil, contentV1.ErrorInternalServerError("save component fields failed")
			}
		}
	}
	if err = tx.Commit(); err != nil {
		r.log.Errorf("commit component fields failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("save component fields failed")
	}
	return r.listComponentFieldDefinitions(ctx, componentID)
}

func containsString(list []string, target string) bool {
	for _, v := range list {
		if v == target {
			return true
		}
	}
	return false
}

// validateComponentLeafValue 组件叶子字段值校验（文本/数字/媒体引用/关联引用，
// 与 ValidateValues 主链的叶子规则同款——组件实例内独立成函数，避免动主链）。
func (r *ContentModelRepo) validateComponentLeafValue(ctx context.Context, fd *ent.FieldDefinition, qualName, value string, tenantID int64) error {
	fieldType := fielddefinition.DefaultType
	if fd.Type != nil {
		fieldType = *fd.Type
	}
	switch fieldType {
	case fielddefinition.TypeFIELD_TYPE_NUMBER:
		if _, pErr := strconv.ParseFloat(value, 64); pErr != nil {
			return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q must be a number", qualName))
		}
	case fielddefinition.TypeFIELD_TYPE_IMAGE, fielddefinition.TypeFIELD_TYPE_FILE:
		id, ok := parseStringRef(value, mediaRefPrefix)
		if !ok {
			return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q must be a media reference like %s<id>", qualName, mediaRefPrefix))
		}
		media, mErr := r.entClient.Client().MediaAsset.Get(ctx, id)
		if mErr != nil {
			return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q references a non-existent media asset", qualName))
		}
		if media.TenantID != nil && tenantID != 0 && *media.TenantID != tenantID {
			return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q references a media asset from another tenant", qualName))
		}
	case fielddefinition.TypeFIELD_TYPE_RELATION:
		entityType, id, ok := parseEntityRef(value)
		if !ok {
			return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q must be an entity reference like post:<id>", qualName))
		}
		if !relationEntityTypeWhitelist[entityType] {
			return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q references an unsupported entity type %q", qualName, entityType))
		}
		targetTenant, tErr := r.queryEntityTenant(ctx, entityType, id)
		if tErr != nil {
			return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q references a non-existent %s", qualName, entityType))
		}
		if tenantID != 0 && targetTenant != tenantID {
			return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q references a %s from another tenant", qualName, entityType))
		}
	}
	// TEXT（含 validation_regex）与未约束类型：组件叶子文本不做正则校验
	//（组件字段定义的 validation_regex 列暂不透出，后续需要时再接）
	return nil
}

// componentFieldsByCode 批量加载引用到的组件及其字段定义（校验用）。
// 返回 code → 字段实体列表；组件缺失/无字段返回错误（模型侧及时暴露配置错误）。
func (r *ContentModelRepo) componentFieldsByCode(ctx context.Context, codes []string) (map[string][]*ent.FieldDefinition, error) {
	out := make(map[string][]*ent.FieldDefinition)
	if len(codes) == 0 {
		return out, nil
	}
	comps, err := r.entClient.Client().ComponentDefinition.Query().
		Where(componentdefinition.CodeIn(codes...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query component definitions for validation failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("query component definitions failed")
	}
	byID := make(map[int64]string, len(comps))
	for _, c := range comps {
		byID[c.ID] = c.Code
	}
	if len(byID) == 0 {
		return nil, contentV1.ErrorBadRequest("referenced components do not exist")
	}
	rows, err := r.entClient.Client().FieldDefinition.Query().
		Where(fielddefinition.ComponentIDIn(keysOf(byID)...)).
		Order(ent.Asc(fielddefinition.FieldSortOrder), ent.Asc(fielddefinition.FieldID)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query component fields for validation failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("query component definitions failed")
	}
	for _, code := range byID {
		out[code] = nil // 先置位：存在但零字段的组件与不存在区分开
	}
	for _, row := range rows {
		code := byID[*row.ComponentID]
		out[code] = append(out[code], row)
	}
	for _, code := range codes {
		fields, ok := out[code]
		if !ok {
			return nil, contentV1.ErrorBadRequest("referenced component %q does not exist", code)
		}
		if len(fields) == 0 {
			return nil, contentV1.ErrorBadRequest("referenced component %q has no field definitions", code)
		}
	}
	return out, nil
}

func keysOf(m map[int64]string) []int64 {
	keys := make([]int64, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// validateComponentInstances 校验组件实例数组/对象：键集 ⊆ 组件字段、组件内
// 必填、叶子值类型与引用合法性。instances 为解析后的实例切片。
func (r *ContentModelRepo) validateComponentInstances(ctx context.Context, fields []*ent.FieldDefinition, instances []map[string]any, qualName string, tenantID int64) error {
	derefStr := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	defMap := make(map[string]*ent.FieldDefinition, len(fields))
	for _, f := range fields {
		defMap[derefStr(f.Name)] = f
	}
	for i, inst := range instances {
		instName := fmt.Sprintf("%s[%d]", qualName, i)
		for key := range inst {
			if key == "_component" {
				continue
			}
			if _, ok := defMap[key]; !ok {
				return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %s.%s is not defined in the component", qualName, key))
			}
		}
		for _, f := range fields {
			fName := derefStr(f.Name)
			raw, exists := inst[fName]
			required := f.IsRequired != nil && *f.IsRequired
			s, isStr := raw.(string)
			filled := exists && (!isStr || strings.TrimSpace(s) != "")
			if required && !filled {
				return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %s.%s is required", qualName, fName))
			}
			if !exists || !isStr || s == "" {
				continue
			}
			if vErr := r.validateComponentLeafValue(ctx, f, instName+"."+fName, s, tenantID); vErr != nil {
				return vErr
			}
		}
	}
	return nil
}

// validateComponentFieldValue COMPONENT/DYNAMIC_ZONE 字段值校验（值形状见设计文档 §3）。
func (r *ContentModelRepo) validateComponentFieldValue(ctx context.Context, def *ent.FieldDefinition, name, value string, tenantID int64) error {
	if def.ComponentConfig == nil {
		return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q is a component field without component config", name))
	}
	cc := def.ComponentConfig

	switch *def.Type {
	case fielddefinition.TypeFIELD_TYPE_COMPONENT:
		if cc.ComponentCode == "" {
			return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q has no component code configured", name))
		}
		comps, err := r.componentFieldsByCode(ctx, []string{cc.ComponentCode})
		if err != nil {
			return err
		}
		if cc.Repeatable {
			var instances []map[string]any
			if err := json.Unmarshal([]byte(value), &instances); err != nil {
				return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q must be a JSON array of component instances", name))
			}
			return r.validateComponentInstances(ctx, comps[cc.ComponentCode], instances, name, tenantID)
		}
		var inst map[string]any
		if err := json.Unmarshal([]byte(value), &inst); err != nil {
			return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q must be a JSON object", name))
		}
		return r.validateComponentInstances(ctx, comps[cc.ComponentCode], []map[string]any{inst}, name, tenantID)

	case fielddefinition.TypeFIELD_TYPE_DYNAMIC_ZONE:
		if len(cc.AllowedComponentCodes) == 0 {
			return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q has no allowed component codes configured", name))
		}
		comps, err := r.componentFieldsByCode(ctx, cc.AllowedComponentCodes)
		if err != nil {
			return err
		}
		var instances []map[string]any
		if err := json.Unmarshal([]byte(value), &instances); err != nil {
			return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %q must be a JSON array of component instances", name))
		}
		for i, inst := range instances {
			code, _ := inst["_component"].(string)
			if code == "" || !containsString(cc.AllowedComponentCodes, code) {
				return contentV1.ErrorBadRequest("%s", fmt.Sprintf("custom field %s._component must be one of the allowed components", fmt.Sprintf("%s[%d]", name, i)))
			}
			if vErr := r.validateComponentInstances(ctx, comps[code], []map[string]any{inst}, fmt.Sprintf("%s[%d]", name, i), tenantID); vErr != nil {
				return vErr
			}
		}
		return nil
	}
	return nil
}

// FillModelComponents 按模型 fields 里的 COMPONENT/DYNAMIC_ZONE 配置解析引用到的
// 组件定义 + 字段，填入 dto.Components（公开读侧；无引用时置空切片）。
func (r *ContentModelRepo) FillModelComponents(ctx context.Context, dto *contentV1.ContentModel) error {
	dto.Components = make([]*contentV1.ContentModelComponent, 0)
	codes := make([]string, 0)
	seen := make(map[string]struct{})
	for _, f := range dto.GetFields() {
		cc := f.GetComponentConfig()
		if cc == nil {
			continue
		}
		if cc.GetComponentCode() != "" {
			if _, dup := seen[cc.GetComponentCode()]; !dup {
				seen[cc.GetComponentCode()] = struct{}{}
				codes = append(codes, cc.GetComponentCode())
			}
		}
		for _, code := range cc.GetAllowedComponentCodes() {
			if _, dup := seen[code]; !dup {
				seen[code] = struct{}{}
				codes = append(codes, code)
			}
		}
	}
	if len(codes) == 0 {
		return nil
	}

	comps, err := r.entClient.Client().ComponentDefinition.Query().
		Where(componentdefinition.CodeIn(codes...)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query components for model failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("query components failed")
	}
	byID := make(map[int64]string, len(comps))
	byCode := make(map[string]*contentV1.ContentModelComponent, len(comps))
	items := make([]*contentV1.ContentModelComponent, 0, len(comps))
	for _, c := range comps {
		byID[c.ID] = c.Code
		entry := &contentV1.ContentModelComponent{
			Definition: r.componentMapper.ToDTO(c),
			Fields:     make([]*contentV1.FieldDefinition, 0),
		}
		byCode[c.Code] = entry
		items = append(items, entry)
	}
	if len(byID) == 0 {
		return nil
	}
	rows, err := r.entClient.Client().FieldDefinition.Query().
		Where(fielddefinition.ComponentIDIn(keysOf(byID)...)).
		Order(ent.Asc(fielddefinition.FieldSortOrder), ent.Asc(fielddefinition.FieldID)).
		All(ctx)
	if err != nil {
		r.log.Errorf("query component fields for model failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("query components failed")
	}
	for _, row := range rows {
		code := byID[*row.ComponentID]
		entry := byCode[code]
		if entry == nil {
			continue
		}
		entry.Fields = append(entry.Fields, r.fieldDefinitionToDTO(row))
	}
	dto.Components = items
	return nil
}
