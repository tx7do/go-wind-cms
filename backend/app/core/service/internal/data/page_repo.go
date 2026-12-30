package data

import (
	"context"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/pagination"
	paginationFilter "github.com/tx7do/go-crud/pagination/filter"

	"github.com/tx7do/go-utils/copierutil"
	"github.com/tx7do/go-utils/mapper"
	"github.com/tx7do/go-utils/trans"

	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/ent/page"
	"go-wind-cms/app/core/service/internal/data/ent/predicate"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
)

type PageRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper *mapper.CopierMapper[contentV1.Page, ent.Page]

	repository *entCrud.Repository[
		ent.PageQuery, ent.PageSelect,
		ent.PageCreate, ent.PageCreateBulk,
		ent.PageUpdate, ent.PageUpdateOne,
		ent.PageDelete,
		predicate.Page,
		contentV1.Page, ent.Page,
	]

	statusConverter     *mapper.EnumTypeConverter[contentV1.Page_PageStatus, page.Status]
	typeConverter       *mapper.EnumTypeConverter[contentV1.Page_PageType, page.Type]
	editorTypeConverter *mapper.EnumTypeConverter[contentV1.EditorType, page.EditorType]

	pageTranslationRepo *PageTranslationRepo
	sectionRepo         *SectionRepo
}

func NewPageRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
	pageTranslationRepo *PageTranslationRepo,
	sectionRepo *SectionRepo,
) *PageRepo {
	repo := &PageRepo{
		entClient: entClient,
		log:       ctx.NewLoggerHelper("page/repo/core-service"),
		mapper:    mapper.NewCopierMapper[contentV1.Page, ent.Page](),
		statusConverter: mapper.NewEnumTypeConverter[contentV1.Page_PageStatus, page.Status](
			contentV1.Page_PageStatus_name, contentV1.Page_PageStatus_value,
		),
		typeConverter: mapper.NewEnumTypeConverter[contentV1.Page_PageType, page.Type](
			contentV1.Page_PageType_name, contentV1.Page_PageType_value,
		),
		editorTypeConverter: mapper.NewEnumTypeConverter[contentV1.EditorType, page.EditorType](
			contentV1.EditorType_name, contentV1.EditorType_value,
		),
		pageTranslationRepo: pageTranslationRepo,
		sectionRepo:         sectionRepo,
	}

	repo.init()

	return repo
}

func (r *PageRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.PageQuery, ent.PageSelect,
		ent.PageCreate, ent.PageCreateBulk,
		ent.PageUpdate, ent.PageUpdateOne,
		ent.PageDelete,
		predicate.Page,
		contentV1.Page, ent.Page,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.statusConverter.NewConverterPair())
	r.mapper.AppendConverters(r.typeConverter.NewConverterPair())
	r.mapper.AppendConverters(r.editorTypeConverter.NewConverterPair())
}

func (r *PageRepo) prepareTranslationMaskFields(req *paginationV1.PagingRequest) (
	excludeConditions []*paginationV1.FilterCondition,
	translationMaskFields []string,
	needQueryTranslation bool,
	err error,
) {
	var filterExpr *paginationV1.FilterExpr
	filterExpr, err = paginationFilter.ConvertFilterByPagingRequest(req)
	if err != nil {
		r.log.Errorf("convert filter by paging request failed: %s", err.Error())
		return
	}

	excludeFields := []string{"translations", "available_languages"}
	if req.FieldMask != nil && len(req.FieldMask.Paths) > 0 {
		for _, path := range req.FieldMask.Paths {
			path = strings.TrimSpace(path)

			if path == "translations" || strings.HasPrefix(path, "translations.") {
				needQueryTranslation = true
			}
			if strings.HasPrefix(path, "translations.") {
				excludeFields = append(excludeFields, path)
				path = strings.TrimPrefix(path, "translations.")
				if len(path) > 0 {
					translationMaskFields = append(translationMaskFields, path)
				}
			}
		}

		req.FieldMask = FilterViewMask(excludeFields, req.FieldMask)

	} else {
		needQueryTranslation = true
	}

	excludeConditions = pagination.FilterFields(filterExpr, []string{
		"locale",
	})
	req.FilteringType = &paginationV1.PagingRequest_FilterExpr{FilterExpr: filterExpr}

	return
}

func (r *PageRepo) IsExist(ctx context.Context, id int64) (bool, error) {
	exist, err := r.entClient.Client().Page.Query().
		Where(page.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query page exist failed: %s", err.Error())
		return false, contentV1.ErrorInternalServerError("query page exist failed")
	}
	return exist, nil
}

// GetTenantID 读页面归属租户（订阅扇出定向用）：tenant_id 不在 Page DTO 里
//（服务端从 viewer 注入），事件发射点拿不到 viewer 租户时只能回读实体列。
// 查无此文返回 0（扇出按无租户跳过，不报错）。
func (r *PageRepo) GetTenantID(ctx context.Context, id int64) (int64, error) {
	if id == 0 {
		return 0, nil
	}
	entity, err := r.entClient.Client().Page.Query().
		Where(page.IDEQ(id)).
		Select(page.FieldTenantID).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, nil
		}
		return 0, err
	}
	if entity.TenantID == nil {
		return 0, nil
	}
	return *entity.TenantID, nil
}

func (r *PageRepo) buildPageTree(items []*contentV1.Page, parentId int64) []*contentV1.Page {
	var tree []*contentV1.Page
	for _, item := range items {
		if item.GetParentId() == parentId {
			// 递归查找子节点
			children := r.buildPageTree(items, item.GetId())
			item.Children = children
			tree = append(tree, item)
		}
	}
	return tree
}

func (r *PageRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*contentV1.ListPageResponse, error) {
	if req == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Page.Query()

	excludeConditions, translationMaskFields, needQueryTranslation, err := r.prepareTranslationMaskFields(req)
	if err != nil {
		return nil, err
	}

	if req.FieldMask != nil && len(req.FieldMask.Paths) > 0 {
		whereSelectors, err := r.repository.BuildSelectorWithTable(page.Table, req.FieldMask.Paths)
		if err != nil {
			r.log.Errorf("build selector with table failed: %s", err.Error())
			return nil, err
		}

		builder.Modify(whereSelectors)

		req.FieldMask = nil
	}

	ret, err := r.repository.ListWithPaging(ctx, builder, builder.Clone(), req)
	if err != nil {
		return nil, err
	}
	if ret == nil {
		return &contentV1.ListPageResponse{Total: 0, Items: nil}, nil
	}

	if needQueryTranslation {
		viewMask := &fieldmaskpb.FieldMask{
			Paths: translationMaskFields,
		}

		var locale string
		if len(excludeConditions) > 0 {
			for _, cond := range excludeConditions {
				if cond.GetField() == "locale" {
					locale = cond.GetValue()
					break
				}
			}
		}

		for _, item := range ret.Items {
			// 指定语言缺译时回落全量译文，让前端按"匹配当前语言→回退第一条"兜底
			translations, err := r.pageTranslationRepo.ListTranslationsWithFallback(ctx, item.GetId(), locale, viewMask)
			if err != nil {
				r.log.Errorf("query translations failed: %s", err.Error())
				return nil, contentV1.ErrorInternalServerError("query translations failed")
			}
			item.Translations = translations
		}
	}

	for _, item := range ret.Items {
		languages, err := r.pageTranslationRepo.ListAvailedLanguages(ctx, item.GetId())
		if err != nil {
			r.log.Errorf("query availed languages failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("query availed languages failed")
		}
		item.AvailableLanguages = languages

		// 嵌套子部件：水合每页的 section（含各自翻译/可用语言）。
		sections, sErr := r.sectionRepo.ListByPage(ctx, item.GetId())
		if sErr != nil {
			return nil, sErr
		}
		item.Sections = sections
	}

	return &contentV1.ListPageResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

func (r *PageRepo) Get(ctx context.Context, req *contentV1.GetPageRequest) (*contentV1.Page, error) {
	if req == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Page.Query()

	switch req.QueryBy.(type) {
	case *contentV1.GetPageRequest_Id:
		builder.Where(page.IDEQ(req.GetId()))
	case *contentV1.GetPageRequest_Slug:
		builder.Where(page.SlugEQ(req.GetSlug()))
	default:
		return nil, contentV1.ErrorBadRequest("invalid query_by value")
	}

	entity, err := builder.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, contentV1.ErrorFileNotFound("page not found")
		}

		r.log.Errorf("query page failed: %s", err.Error())

		return nil, contentV1.ErrorInternalServerError("query page failed")
	}

	dto := r.mapper.ToDTO(entity)

	// 指定语言优先；缺译时回落全量译文，让前端按"匹配当前语言→回退第一条"兜底，
	// 否则详情页标题/正文将为空
	translations, err := r.pageTranslationRepo.ListTranslationsWithFallback(ctx, dto.GetId(), req.GetLocale(), nil)
	if err != nil {
		r.log.Errorf("query translations failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("query translations failed")
	}
	dto.Translations = translations

	languages, err := r.pageTranslationRepo.ListAvailedLanguages(ctx, dto.GetId())
	if err != nil {
		r.log.Errorf("query availed languages failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("query availed languages failed")
	}
	dto.AvailableLanguages = languages

	// 嵌套子部件：水合页面下的所有 section（含各自翻译/可用语言）。
	sections, err := r.sectionRepo.ListByPage(ctx, dto.GetId())
	if err != nil {
		return nil, err
	}
	dto.Sections = sections

	return dto, nil
}

func (r *PageRepo) Create(ctx context.Context, req *contentV1.CreatePageRequest) (dto *contentV1.Page, err error) {
	if req == nil || req.Data == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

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

	builder := tx.Page.Create().
		SetNillableStatus(r.statusConverter.ToEntity(req.Data.Status)).
		SetNillableType(r.typeConverter.ToEntity(req.Data.Type)).
		SetNillableEditorType(r.editorTypeConverter.ToEntity(req.Data.EditorType)).
		SetNillableSlug(req.Data.Slug).
		SetNillableAuthorID(req.Data.AuthorId).
		SetNillableAuthorName(req.Data.AuthorName).
		SetNillableDisallowComment(req.Data.DisallowComment).
		SetNillableRedirectURL(req.Data.RedirectUrl).
		SetNillableShowInNavigation(req.Data.ShowInNavigation).
		SetNillableSortOrder(req.Data.SortOrder).
		SetNillableTemplate(req.Data.Template).
		SetNillableIsCustomTemplate(req.Data.IsCustomTemplate).
		SetNillableThumbnail(req.Data.Thumbnail).
		SetNillableParentID(req.Data.ParentId).
		SetNillableDepth(req.Data.Depth).
		SetNillablePath(req.Data.Path).
		SetNillableCreatedBy(req.Data.CreatedBy).
		SetCreatedAt(time.Now())

	if req.Data.CustomFields != nil {
		builder.SetCustomFields(trans.Ptr(req.Data.GetCustomFields()))
	}

	builder.SetNillableContentModelID(req.Data.ContentModelId)

	var entity *ent.Page
	if entity, err = builder.Save(ctx); err != nil {
		r.log.Errorf("insert page failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("insert page failed")
	}

	if len(req.Data.Translations) > 0 {
		if err = r.pageTranslationRepo.CleanTranslations(ctx, tx, entity.ID); err != nil {
			r.log.Errorf("clean translations failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("clean translations failed")
		}

		for i := range req.Data.Translations {
			req.Data.Translations[i].PageId = trans.Ptr(entity.ID)
		}

		if err = r.pageTranslationRepo.BatchCreate(ctx, tx, req.Data.GetTranslations()); err != nil {
			r.log.Errorf("batch insert translations failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("batch insert translations failed")
		}
	}

	// 嵌套子部件：随页面整体写入。对齐 content_model.batchCreateFields 惯例，
	// 子 section 的 page_id 强制设为父页面值，tenant 由 viewer 推导。
	if len(req.Data.Sections) > 0 {
		if err = r.sectionRepo.BatchCreateByPage(ctx, tx, entity.ID, req.Data.GetSections()); err != nil {
			return nil, err
		}
	}

	return r.mapper.ToDTO(entity), nil
}

func (r *PageRepo) Update(ctx context.Context, req *contentV1.UpdatePageRequest) (dto *contentV1.Page, err error) {
	if req == nil || req.Data == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	// 如果不存在则创建
	if req.GetAllowMissing() {
		exist, err := r.IsExist(ctx, req.GetId())
		if err != nil {
			return nil, err
		}
		if !exist {
			req.Data.CreatedBy = req.Data.UpdatedBy
			req.Data.UpdatedBy = nil
			_, err = r.Create(ctx, &contentV1.CreatePageRequest{Data: req.Data})
			return nil, err
		}
	}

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

	if len(req.Data.Translations) > 0 {
		// 按语言 upsert：已存在的语言原行更新，新语言插入。不再先清空全表——
		// 旧实现会把未随请求提交的其他语言译文一并删掉（编辑器每次只提交
		// 当前编辑语言），删除译文请走 DeleteTranslation
		if err = r.pageTranslationRepo.UpsertTranslations(ctx, tx, req.GetId(), req.Data.GetTranslations()); err != nil {
			r.log.Errorf("upsert translations failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("upsert translations failed")
		}
	}

	tid, hasTenant := maybeTenantFromViewer(ctx)
	callerUserID, hasUser := viewerUserIDFromContext(ctx)
	// 计数列已从 Page 表移除，统一存于 interaction_counter 表（由 InteractionService 独占写入），
	// 故此处不再需要 FilterBlacklist 保护计数列。
	builder := tx.Page.UpdateOneID(req.GetId())
	builder.Where(page.IDEQ(req.GetId()))
	if hasTenant {
		builder.Where(page.TenantIDEQ(tid))
	}
	result, err := r.repository.UpdateOne(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *contentV1.Page) {
			// 显式状态变更自动退出审核态：直接发布/下架均视为离开审核流
			//（审批 approve/reject 走显式 in_progress 字段，不受影响）
			if req.Data.Status != nil {
				builder.SetNillableInProgress(trans.Ptr(false))
			}
			builder.
				SetNillableStatus(r.statusConverter.ToEntity(req.Data.Status)).
				SetNillableInProgress(req.Data.InProgress).
				SetNillableType(r.typeConverter.ToEntity(req.Data.Type)).
				SetNillableEditorType(r.editorTypeConverter.ToEntity(req.Data.EditorType)).
				SetNillableSlug(req.Data.Slug).
				SetNillableAuthorID(req.Data.AuthorId).
				SetNillableAuthorName(req.Data.AuthorName).
				SetNillableDisallowComment(req.Data.DisallowComment).
				SetNillableRedirectURL(req.Data.RedirectUrl).
				SetNillableShowInNavigation(req.Data.ShowInNavigation).
				SetNillableSortOrder(req.Data.SortOrder).
				SetNillableTemplate(req.Data.Template).
				SetNillableIsCustomTemplate(req.Data.IsCustomTemplate).
				SetNillableThumbnail(req.Data.Thumbnail).
				SetNillableParentID(req.Data.ParentId).
				SetNillableDepth(req.Data.Depth).
				SetNillablePath(req.Data.Path).
				SetUpdatedAt(time.Now())

			// updated_by 强制由服务端 viewer context 推导，忽略客户端传入值
			if hasUser {
				builder.SetUpdatedBy(callerUserID)
			}

			if req.Data.CustomFields != nil {
				builder.SetCustomFields(trans.Ptr(req.Data.GetCustomFields()))
			}

			if req.Data.ContentModelId != nil {
				builder.SetNillableContentModelID(req.Data.ContentModelId)
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(page.FieldID, req.GetId()))
		},
	)

	// 嵌套子部件整体替换：先清旧再建新，对齐 content_model.replaceFields 惯例。
	// 非空守卫确保不含 sections 的普通字段更新不会清空既有 section。
	if len(req.Data.Sections) > 0 {
		if rErr := r.sectionRepo.ReplaceByPage(ctx, tx, req.GetId(), req.Data.GetSections()); rErr != nil {
			return nil, rErr
		}
	}

	return result, err
}

func (r *PageRepo) Delete(ctx context.Context, req *contentV1.DeletePageRequest) (err error) {
	if req == nil {
		return contentV1.ErrorBadRequest("invalid parameter")
	}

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

	tid, hasTenant := maybeTenantFromViewer(ctx)
	delBuilder := tx.Page.Delete()
	delBuilder.Where(page.IDEQ(req.GetId()))
	if hasTenant {
		delBuilder.Where(page.TenantIDEQ(tid))
	}
	if _, err = delBuilder.Exec(ctx); err != nil {
		r.log.Errorf("delete one data failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("delete one data failed")
	}

	if err = r.pageTranslationRepo.CleanTranslations(ctx, tx, req.GetId()); err != nil {
		r.log.Errorf("clean translations failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("clean translations failed")
	}

	// 清理该页面下的所有 section 及其翻译，防止孤儿记录
	if err = r.sectionRepo.CleanByPageID(ctx, tx, req.GetId()); err != nil {
		r.log.Errorf("clean sections by page id failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("clean sections by page id failed")
	}

	return nil
}

func (r *PageRepo) TranslationExists(ctx context.Context, pageId int64, languageCode string) (bool, error) {
	return r.pageTranslationRepo.TranslationExists(ctx, pageId, languageCode)
}

func (r *PageRepo) CreateTranslation(ctx context.Context, req *contentV1.CreatePageTranslationRequest) (*contentV1.PageTranslation, error) {
	if req == nil || req.Data == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	if len(req.Data.GetLanguageCode()) == 0 {
		return nil, contentV1.ErrorBadRequest("language code is required")
	}

	if req.GetPageId() == 0 {
		return nil, contentV1.ErrorBadRequest("post id is required")
	}

	req.Data.PageId = trans.Ptr(req.GetPageId())

	return r.pageTranslationRepo.CreateTranslation(ctx, req.Data)
}

func (r *PageRepo) UpdateTranslation(ctx context.Context, req *contentV1.UpdatePageTranslationRequest) (*contentV1.PageTranslation, error) {
	if req == nil || req.Data == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	if len(req.Data.GetLanguageCode()) == 0 {
		return nil, contentV1.ErrorBadRequest("language code is required")
	}

	if req.Data.GetPageId() == 0 {
		return nil, contentV1.ErrorBadRequest("post id is required")
	}

	if exist, err := r.TranslationExists(ctx, req.Data.GetPageId(), req.Data.GetLanguageCode()); err != nil {
		return nil, err
	} else if !exist {
		if req.GetAllowMissing() {
			return r.CreateTranslation(ctx, &contentV1.CreatePageTranslationRequest{
				Data:   req.Data,
				PageId: req.Data.GetPageId(),
			})
		}

		return nil, contentV1.ErrorFileNotFound("translation not found")
	}

	return r.pageTranslationRepo.UpdateTranslation(ctx, req.GetId(), req.Data, req.GetUpdateMask())
}

func (r *PageRepo) GetTranslation(ctx context.Context, req *contentV1.GetPageRequest) (*contentV1.PageTranslation, error) {
	if req == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	return r.pageTranslationRepo.GetTranslation(ctx, req.GetId(), req.GetLocale())
}

func (r *PageRepo) ListTranslations(ctx context.Context, pageID int64, locale string, viewMask *fieldmaskpb.FieldMask) ([]*contentV1.PageTranslation, error) {
	return r.pageTranslationRepo.ListTranslations(ctx, pageID, locale, viewMask)
}

func (r *PageRepo) DeleteTranslation(ctx context.Context, req *contentV1.DeletePageTranslationRequest) error {
	return r.pageTranslationRepo.DeleteTranslation(ctx, req)
}

func (r *PageRepo) CleanTranslations(ctx context.Context, tx *ent.Tx, pageID int64) error {
	return r.pageTranslationRepo.CleanTranslations(ctx, tx, pageID)
}
