package data

import (
	"context"
	"strconv"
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
	"github.com/tx7do/go-utils/timeutil"
	"github.com/tx7do/go-utils/trans"

	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/ent/post"
	"go-wind-cms/app/core/service/internal/data/ent/postcategory"
	"go-wind-cms/app/core/service/internal/data/ent/posttag"
	"go-wind-cms/app/core/service/internal/data/ent/predicate"
	"go-wind-cms/app/core/service/internal/data/ent/user"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
)

type PostRepo struct {
	entClient *entCrud.EntClient[*ent.Client]
	log       *log.Helper

	mapper *mapper.CopierMapper[contentV1.Post, ent.Post]

	repository *entCrud.Repository[
		ent.PostQuery, ent.PostSelect,
		ent.PostCreate, ent.PostCreateBulk,
		ent.PostUpdate, ent.PostUpdateOne,
		ent.PostDelete,
		predicate.Post,
		contentV1.Post, ent.Post,
	]

	statusConverter     *mapper.EnumTypeConverter[contentV1.Post_PostStatus, post.Status]
	editorTypeConverter *mapper.EnumTypeConverter[contentV1.EditorType, post.EditorType]

	postTranslationRepo *PostTranslationRepo

	postCategoryRepo *PostCategoryRepo
	postTagRepo      *PostTagRepo
}

func NewPostRepo(
	ctx *bootstrap.Context,
	entClient *entCrud.EntClient[*ent.Client],
	postTranslationRepo *PostTranslationRepo,
	postCategoryRepo *PostCategoryRepo,
	postTagRepo *PostTagRepo,
) *PostRepo {
	repo := &PostRepo{
		entClient: entClient,
		log:       ctx.NewLoggerHelper("post/repo/core-service"),
		mapper:    mapper.NewCopierMapper[contentV1.Post, ent.Post](),
		statusConverter: mapper.NewEnumTypeConverter[contentV1.Post_PostStatus, post.Status](
			contentV1.Post_PostStatus_name, contentV1.Post_PostStatus_value,
		),
		editorTypeConverter: mapper.NewEnumTypeConverter[contentV1.EditorType, post.EditorType](
			contentV1.EditorType_name, contentV1.EditorType_value,
		),
		postTranslationRepo: postTranslationRepo,
		postCategoryRepo:    postCategoryRepo,
		postTagRepo:         postTagRepo,
	}

	repo.init()

	return repo
}

func (r *PostRepo) init() {
	r.repository = entCrud.NewRepository[
		ent.PostQuery, ent.PostSelect,
		ent.PostCreate, ent.PostCreateBulk,
		ent.PostUpdate, ent.PostUpdateOne,
		ent.PostDelete,
		predicate.Post,
		contentV1.Post, ent.Post,
	](r.mapper)

	r.mapper.AppendConverters(copierutil.NewTimeStringConverterPair())
	r.mapper.AppendConverters(copierutil.NewTimeTimestamppbConverterPair())

	r.mapper.AppendConverters(r.statusConverter.NewConverterPair())
	r.mapper.AppendConverters(r.editorTypeConverter.NewConverterPair())
}

func (r *PostRepo) count(ctx context.Context, whereCond []func(s *sql.Selector)) (int, error) {
	builder := r.entClient.Client().Post.Query()
	if len(whereCond) != 0 {
		builder.Modify(whereCond...)
	}

	cnt, err := builder.Count(ctx)
	if err != nil {
		r.log.Errorf("query count failed: %s", err.Error())
	}

	return cnt, err
}

func (r *PostRepo) IsExist(ctx context.Context, id int64) (bool, error) {
	exist, err := r.entClient.Client().Post.Query().
		Where(post.IDEQ(id)).
		Exist(ctx)
	if err != nil {
		r.log.Errorf("query post exist failed: %s", err.Error())
		return false, contentV1.ErrorInternalServerError("query post exist failed")
	}
	return exist, nil
}

// GetTenantID 读文章归属租户（订阅扇出定向用）：tenant_id 不在 Post DTO 里
//（服务端从 viewer 注入，DTO 刻意不带），事件发射点（定时发布走系统上下文）
// 拿不到 viewer 租户，只能回读实体列。查无此文返回 0（扇出按无租户跳过，不报错）。
func (r *PostRepo) GetTenantID(ctx context.Context, id int64) (int64, error) {
	if id == 0 {
		return 0, nil
	}
	entity, err := r.entClient.Client().Post.Query().
		Where(post.IDEQ(id)).
		Select(post.FieldTenantID).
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

func (r *PostRepo) prepareTranslationMaskFields(req *paginationV1.PagingRequest) (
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

	excludeFields := []string{"translations", "available_languages", "category_ids", "tag_ids"}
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
		"tag_ids",
		"category_ids",
		"title",
	})
	req.FilteringType = &paginationV1.PagingRequest_FilterExpr{FilterExpr: filterExpr}

	return
}

func (r *PostRepo) List(ctx context.Context, req *paginationV1.PagingRequest) (*contentV1.ListPostResponse, error) {
	if req == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	builder := r.entClient.Client().Post.Query()

	excludeConditions, translationMaskFields, needQueryTranslation, err := r.prepareTranslationMaskFields(req)
	if err != nil {
		return nil, err
	}

	if len(excludeConditions) > 0 {
		var postIDs []int64

		var tagIDs []int64
		var categoryIDs []int64
		var titleKeyword string
		for _, cond := range excludeConditions {
			//r.log.Debugf("exclude condition: %s %v", cond.GetField(), cond.GetValues())

			var val int64
			switch cond.GetField() {
			case "title":
				if kw := strings.TrimSpace(cond.GetValue()); kw != "" {
					titleKeyword = kw
				} else if len(cond.GetValues()) > 0 {
					titleKeyword = strings.TrimSpace(cond.GetValues()[0])
				}

			case "tag_ids":
				for _, v := range cond.GetValues() {
					if val, err = strconv.ParseInt(v, 10, 64); err == nil {
						tagIDs = append(tagIDs, int64(val))
					} else {
						r.log.Errorf("parse tag_ids value failed: %s", err.Error())
					}
				}

			case "category_ids":
				for _, v := range cond.GetValues() {
					if val, err = strconv.ParseInt(v, 10, 64); err == nil {
						categoryIDs = append(categoryIDs, int64(val))
					} else {
						r.log.Errorf("parse category_ids value failed: %s", err.Error())
					}
				}
			}
		}

		if len(tagIDs) > 0 {
			var tempIDs []int64
			tempIDs, err = r.postTagRepo.ListPostIDsByTagIDs(ctx, tagIDs)
			if err != nil {
				r.log.Errorf("query post IDs by tag IDs failed: %s", err.Error())
				return nil, contentV1.ErrorInternalServerError("query post IDs by tag IDs failed")
			}
			postIDs = append(postIDs, tempIDs...)
		}

		if len(categoryIDs) > 0 {
			var tempIDs []int64
			tempIDs, err = r.postCategoryRepo.ListPostIDsByCategoryIDs(ctx, categoryIDs)
			if err != nil {
				r.log.Errorf("query post IDs by category IDs failed: %s", err.Error())
				return nil, contentV1.ErrorInternalServerError("query post IDs by category IDs failed")
			}
			postIDs = append(postIDs, tempIDs...)
		}

		if titleKeyword != "" {
			matchedIDs, err := r.postTranslationRepo.ListPostIDsByTitleContains(ctx, titleKeyword)
			if err != nil {
				r.log.Errorf("query post IDs by title failed: %s", err.Error())
				return nil, contentV1.ErrorInternalServerError("query post IDs by title failed")
			}
			if len(matchedIDs) == 0 {
				return &contentV1.ListPostResponse{Total: 0, Items: nil}, nil
			}
			builder.Where(post.IDIn(matchedIDs...))
		}

		builder.Modify(func(s *sql.Selector) {
			if len(tagIDs) > 0 {
				s.Join(
					sql.Table(posttag.Table).
						As("t1"),
				).
					On("\"t1\".post_id", "\"posts\".id")

				var ids = make([]any, 0, len(tagIDs))
				for _, id := range tagIDs {
					ids = append(ids, id)
				}
				s.Where(
					sql.In("\"t1\".tag_id", ids...),
				)
			}

			if len(categoryIDs) > 0 {
				s.Join(
					sql.Table(postcategory.Table).
						As("t1"),
				).
					On("\"t1\".post_id", "\"posts\".id")

				var ids = make([]any, 0, len(categoryIDs))
				for _, id := range categoryIDs {
					ids = append(ids, id)
				}
				s.Where(
					sql.In("\"t1\".category_id", ids...),
				)
			}
		})
	}

	if req.FieldMask != nil && len(req.FieldMask.Paths) > 0 {
		// 作者名称读时回填依赖 author_id，而前端 fieldMask 一般不含该列，这里补选
		hasAuthorID := false
		for _, path := range req.FieldMask.Paths {
			if path == post.FieldAuthorID {
				hasAuthorID = true
				break
			}
		}
		if !hasAuthorID {
			req.FieldMask.Paths = append(req.FieldMask.Paths, post.FieldAuthorID)
		}

		whereSelectors, err := r.repository.BuildSelectorWithTable(post.Table, req.FieldMask.Paths)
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
		return &contentV1.ListPostResponse{Total: 0, Items: nil}, nil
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
			translations, err := r.postTranslationRepo.ListTranslationsWithFallback(ctx, item.GetId(), locale, viewMask)
			if err != nil {
				r.log.Errorf("query translations failed: %s", err.Error())
				return nil, contentV1.ErrorInternalServerError("query translations failed")
			}
			item.Translations = translations
		}
	}

	for _, item := range ret.Items {
		languages, err := r.postTranslationRepo.ListAvailedLanguages(ctx, item.GetId())
		if err != nil {
			r.log.Errorf("query availed languages failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("query availed languages failed")
		}
		item.AvailableLanguages = languages

		if tagIds, err := r.postTagRepo.ListTagIDs(ctx, item.GetId()); err != nil {
			r.log.Errorf("query tag ids failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("query tag ids failed")
		} else {
			item.TagIds = tagIds
		}

		if categoryIds, err := r.postCategoryRepo.ListCategoryIDs(ctx, item.GetId()); err != nil {
			r.log.Errorf("query category ids failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("query category ids failed")
		} else {
			item.CategoryIds = categoryIds
		}
	}

	r.fillAuthorNames(ctx, ret.Items)

	return &contentV1.ListPostResponse{
		Total: ret.Total,
		Items: ret.Items,
	}, nil
}

// fillAuthorNames 为缺失作者名称的文章按 author_id 批量回填（昵称优先，回退用户名）。
// 历史数据创建时未写 author_name 冗余列，读时兜底可同时修复存量行与用户改名的展示。
func (r *PostRepo) fillAuthorNames(ctx context.Context, dtos []*contentV1.Post) {
	need := make(map[int64]struct{})
	ids := make([]int64, 0, len(dtos))
	for _, dto := range dtos {
		if dto.GetAuthorName() != "" || dto.GetAuthorId() == 0 {
			continue
		}
		if _, ok := need[dto.GetAuthorId()]; !ok {
			need[dto.GetAuthorId()] = struct{}{}
			ids = append(ids, dto.GetAuthorId())
		}
	}
	if len(ids) == 0 {
		return
	}

	users, err := r.entClient.Client().User.Query().
		Where(user.IDIn(ids...)).
		Select(user.FieldID, user.FieldNickname, user.FieldUsername).
		All(ctx)
	if err != nil {
		// 名称解析失败不阻塞列表/详情
		r.log.Errorf("query author names failed: %s", err.Error())
		return
	}

	names := make(map[int64]string, len(users))
	for _, u := range users {
		name := u.Nickname
		if name == nil || *name == "" {
			name = u.Username
		}
		if name != nil && *name != "" {
			names[u.ID] = *name
		}
	}
	for _, dto := range dtos {
		if dto.GetAuthorName() != "" {
			continue
		}
		if name, ok := names[dto.GetAuthorId()]; ok {
			dto.AuthorName = trans.Ptr(name)
		}
	}
}

// ListDueScheduledPostIDs 兜底扫描用：到期（publish_time 为空或已过）仍未转正的
// SCHEDULED 文章 ID。SystemViewer 上下文调用（跨租户扫描）。
func (r *PostRepo) ListDueScheduledPostIDs(ctx context.Context, now time.Time) ([]int64, error) {
	ids, err := r.entClient.Client().Post.Query().
		Where(
			post.StatusEQ(post.StatusPostStatusScheduled),
			post.Or(
				post.PublishTimeIsNil(),
				post.PublishTimeLTE(now),
			),
		).
		IDs(ctx)
	if err != nil {
		r.log.Errorf("list due scheduled posts failed: %s", err.Error())
		return nil, err
	}
	return ids, nil
}

func (r *PostRepo) Get(ctx context.Context, req *contentV1.GetPostRequest) (*contentV1.Post, error) {
	if req == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	build := r.entClient.Client().Post.Query()

	switch req.QueryBy.(type) {
	case *contentV1.GetPostRequest_Id:
		build.Where(post.IDEQ(req.GetId()))

	case *contentV1.GetPostRequest_Code:
		build.Where(post.CodeEQ(req.GetCode()))

	default:
		return nil, contentV1.ErrorBadRequest("invalid query field")
	}

	entity, err := build.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, contentV1.ErrorFileNotFound("post not found")
		}

		r.log.Errorf("query post failed: %s", err.Error())

		return nil, contentV1.ErrorInternalServerError("query post failed")
	}

	dto := r.mapper.ToDTO(entity)

	r.fillAuthorNames(ctx, []*contentV1.Post{dto})

	languages, err := r.postTranslationRepo.ListAvailedLanguages(ctx, dto.GetId())
	if err != nil {
		r.log.Errorf("query availed languages failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("query availed languages failed")
	}
	dto.AvailableLanguages = languages

	// 指定语言优先；缺译时回落全量译文，让前端按"匹配当前语言→回退第一条"
	// 兜底，否则详情页标题/正文将为空
	translations, err := r.postTranslationRepo.ListTranslationsWithFallback(ctx, dto.GetId(), req.GetLocale(), nil)
	if err != nil {
		r.log.Errorf("query translations failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("query translations failed")
	}
	dto.Translations = translations

	if tagIds, err := r.postTagRepo.ListTagIDs(ctx, dto.GetId()); err != nil {
		r.log.Errorf("query tag ids failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("query tag ids failed")
	} else {
		dto.TagIds = tagIds
	}

	if categoryIds, err := r.postCategoryRepo.ListCategoryIDs(ctx, dto.GetId()); err != nil {
		r.log.Errorf("query category ids failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("query category ids failed")
	} else {
		dto.CategoryIds = categoryIds
	}

	return dto, nil
}

func (r *PostRepo) Create(ctx context.Context, req *contentV1.CreatePostRequest) (dto *contentV1.Post, err error) {
	if req == nil || req.Data == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	if len(req.Data.Translations) == 0 {
		return nil, contentV1.ErrorBadRequest("at least one translation is required")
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

	builder := tx.Post.Create().
		SetNillableStatus(r.statusConverter.ToEntity(req.Data.Status)).
		SetNillableEditorType(r.editorTypeConverter.ToEntity(req.Data.EditorType)).
		SetNillableCode(req.Data.Code).
		SetNillableDisallowComment(req.Data.DisallowComment).
		SetNillableInProgress(req.Data.InProgress).
		SetNillableAutoSummary(req.Data.AutoSummary).
		SetNillableIsFeatured(req.Data.IsFeatured).
		SetNillableSortOrder(req.Data.SortOrder).
		// 计数列（visits/likes/comment_count）由 schema Default(0) 兜底，
		// 由 InteractionService 独占递增，Create 路径不再显式设置。
		SetNillableAuthorID(req.Data.AuthorId).
		SetNillableAuthorName(req.Data.AuthorName).
		SetNillableThumbnail(req.Data.Thumbnail).
		SetNillablePasswordHash(req.Data.PasswordHash).
		SetNillableCreatedBy(req.Data.CreatedBy).
		SetNillablePublishTime(timeutil.TimestamppbToTime(req.Data.PublishTime)).
		SetCreatedAt(time.Now())

	if req.Data.CustomFields != nil {
		builder.SetCustomFields(trans.Ptr(req.Data.GetCustomFields()))
	}

	var entity *ent.Post
	if entity, err = builder.Save(ctx); err != nil {
		r.log.Errorf("insert post failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("insert post failed")
	}

	if len(req.Data.Translations) > 0 {
		if err = r.postTranslationRepo.CleanTranslations(ctx, tx, entity.ID); err != nil {
			r.log.Errorf("clean translations failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("clean translations failed")
		}

		for i := range req.Data.Translations {
			req.Data.Translations[i].PostId = trans.Ptr(entity.ID)
		}

		if err = r.postTranslationRepo.BatchCreate(ctx, tx, req.Data.GetTranslations()); err != nil {
			r.log.Errorf("batch insert translations failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("batch insert translations failed")
		}
	}

	if len(req.Data.CategoryIds) > 0 {
		if err = r.postCategoryRepo.CleanCategories(ctx, tx, entity.ID); err != nil {
			r.log.Errorf("clean categories failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("clean categories failed")
		}

		if err = r.postCategoryRepo.BatchCreate(ctx, tx, entity.ID, req.Data.GetCategoryIds()); err != nil {
			r.log.Errorf("batch insert categories failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("batch insert categories failed")
		}
	}

	if len(req.Data.TagIds) > 0 {
		if err = r.postTagRepo.CleanTags(ctx, tx, entity.ID); err != nil {
			r.log.Errorf("clean tags failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("clean tags failed")
		}

		if err = r.postTagRepo.BatchCreate(ctx, tx, entity.ID, req.Data.GetTagIds()); err != nil {
			r.log.Errorf("batch insert tags failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("batch insert tags failed")
		}
	}

	return r.mapper.ToDTO(entity), nil
}

func (r *PostRepo) Update(ctx context.Context, req *contentV1.UpdatePostRequest) (dto *contentV1.Post, err error) {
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
			_, err = r.Create(ctx, &contentV1.CreatePostRequest{Data: req.Data})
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
		// 按语言 upsert：已存在的语言原行更新，新语言插入；不再整批直插
		// （旧实现同语言重复发布会累积重复行，进而令 GetTranslation 的
		// 单行查询报 500）
		if err = r.postTranslationRepo.UpsertTranslations(ctx, tx, req.GetId(), req.Data.GetTranslations()); err != nil {
			r.log.Errorf("upsert translations failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("upsert translations failed")
		}
	}

	if req.Data.CategoryIds != nil {
		if err = r.postCategoryRepo.CleanCategories(ctx, tx, req.GetId()); err != nil {
			r.log.Errorf("clean categories failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("clean categories failed")
		}

		if err = r.postCategoryRepo.BatchCreate(ctx, tx, req.GetId(), req.Data.GetCategoryIds()); err != nil {
			r.log.Errorf("batch insert categories failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("batch insert categories failed")
		}
	}

	if req.Data.TagIds != nil {
		if err = r.postTagRepo.CleanTags(ctx, tx, req.GetId()); err != nil {
			r.log.Errorf("clean tags failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("clean tags failed")
		}

		if err = r.postTagRepo.BatchCreate(ctx, tx, req.GetId(), req.Data.GetTagIds()); err != nil {
			r.log.Errorf("batch insert tags failed: %s", err.Error())
			return nil, contentV1.ErrorInternalServerError("batch insert tags failed")
		}
	}

	tid, hasTenant := maybeTenantFromViewer(ctx)
	callerUserID, hasUser := viewerUserIDFromContext(ctx)
	// 计数列已从 Post 表移除，统一存于 interaction_counter 表（由 InteractionService 独占写入），
	// 故此处不再需要 FilterBlacklist 保护计数列。
	builder := tx.Post.UpdateOneID(req.GetId())
	builder.Where(post.IDEQ(req.GetId()))
	if hasTenant {
		builder.Where(post.TenantIDEQ(tid))
	}
	result, err := r.repository.UpdateOne(ctx, builder, req.Data, req.GetUpdateMask(),
		func(dto *contentV1.Post) {
			// author_id / password_hash 在 Update 时不再接受客户端值（创建时设置），
			// updated_by 强制取调用者身份，保证审计归属真实。
			// 显式状态变更自动退出审核态：直接发布/下架均视为离开审核流
			//（审批 approve/reject 走显式 in_progress 字段，不受影响）
			inProgressDTO := req.Data.InProgress
			if req.Data.Status != nil {
				inProgressDTO = trans.Ptr(false)
			}
			builder.
				SetNillableStatus(r.statusConverter.ToEntity(req.Data.Status)).
				SetNillableEditorType(r.editorTypeConverter.ToEntity(req.Data.EditorType)).
				SetNillableCode(req.Data.Code).
				SetNillableDisallowComment(req.Data.DisallowComment).
				SetNillableInProgress(inProgressDTO).
				SetNillableAutoSummary(req.Data.AutoSummary).
				SetNillableIsFeatured(req.Data.IsFeatured).
				SetNillableSortOrder(req.Data.SortOrder).
				SetNillableAuthorName(req.Data.AuthorName).
				SetNillableThumbnail(req.Data.Thumbnail).
				SetNillablePublishTime(timeutil.TimestamppbToTime(req.Data.PublishTime)).
				SetUpdatedAt(time.Now())

			// updated_by 强制由服务端 viewer context 推导，忽略客户端传入值
			if hasUser {
				builder.SetUpdatedBy(callerUserID)
			}

			if req.Data.CustomFields != nil {
				builder.SetCustomFields(trans.Ptr(req.Data.GetCustomFields()))
			}
		},
		func(s *sql.Selector) {
			s.Where(sql.EQ(post.FieldID, req.GetId()))
		},
	)

	return result, err
}

func (r *PostRepo) Delete(ctx context.Context, req *contentV1.DeletePostRequest) (err error) {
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

	// 删除帖子数据
	tid, hasTenant := maybeTenantFromViewer(ctx)
	delBuilder := tx.Post.Delete()
	delBuilder.Where(post.IDEQ(req.GetId()))
	if hasTenant {
		delBuilder.Where(post.TenantIDEQ(tid))
	}
	if _, err = delBuilder.Exec(ctx); err != nil {
		r.log.Errorf("delete one data failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("delete one data failed")
	}

	// 删除关联数据
	if err = r.postTranslationRepo.CleanTranslations(ctx, tx, req.GetId()); err != nil {
		r.log.Errorf("clean translations failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("clean translations failed")
	}

	// 删除关联数据
	if err = r.postCategoryRepo.CleanCategories(ctx, tx, req.GetId()); err != nil {
		r.log.Errorf("clean categories failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("clean categories failed")
	}

	// 删除关联数据
	if err = r.postTagRepo.CleanTags(ctx, tx, req.GetId()); err != nil {
		r.log.Errorf("clean tags failed: %s", err.Error())
		return contentV1.ErrorInternalServerError("clean tags failed")
	}

	return nil
}

func (r *PostRepo) TranslationExists(ctx context.Context, postId int64, languageCode string) (bool, error) {
	return r.postTranslationRepo.TranslationExists(ctx, postId, languageCode)
}

func (r *PostRepo) CreateTranslation(ctx context.Context, req *contentV1.CreatePostTranslationRequest) (*contentV1.PostTranslation, error) {
	if req == nil || req.Data == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	if len(req.Data.GetLanguageCode()) == 0 {
		return nil, contentV1.ErrorBadRequest("language code is required")
	}

	if req.GetPostId() == 0 {
		return nil, contentV1.ErrorBadRequest("post id is required")
	}

	req.Data.PostId = trans.Ptr(req.GetPostId())

	return r.postTranslationRepo.CreateTranslation(ctx, req.Data)
}

func (r *PostRepo) UpdateTranslation(ctx context.Context, req *contentV1.UpdatePostTranslationRequest) (*contentV1.PostTranslation, error) {
	if req == nil || req.Data == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	if len(req.Data.GetLanguageCode()) == 0 {
		return nil, contentV1.ErrorBadRequest("language code is required")
	}

	if req.Data.GetPostId() == 0 {
		return nil, contentV1.ErrorBadRequest("post id is required")
	}

	if exist, err := r.TranslationExists(ctx, req.Data.GetPostId(), req.Data.GetLanguageCode()); err != nil {
		return nil, err
	} else if !exist {
		if req.GetAllowMissing() {
			return r.CreateTranslation(ctx, &contentV1.CreatePostTranslationRequest{
				Data:   req.Data,
				PostId: req.Data.GetPostId(),
			})
		}

		return nil, contentV1.ErrorFileNotFound("translation not found")
	}

	return r.postTranslationRepo.UpdateTranslation(ctx, req.GetId(), req.Data, req.GetUpdateMask())
}

func (r *PostRepo) GetTranslation(ctx context.Context, req *contentV1.GetPostRequest) (*contentV1.PostTranslation, error) {
	if req == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}

	return r.postTranslationRepo.GetTranslation(ctx, req.GetId(), req.GetLocale())
}

func (r *PostRepo) ListTranslations(ctx context.Context, postId int64) ([]*contentV1.PostTranslation, error) {
	return r.postTranslationRepo.ListTranslations(ctx, postId, "", nil)
}

func (r *PostRepo) DeleteTranslation(ctx context.Context, req *contentV1.DeletePostTranslationRequest) error {
	return r.postTranslationRepo.DeleteTranslation(ctx, req)
}

func (r *PostRepo) CleanTranslations(ctx context.Context, tx *ent.Tx, postID int64) error {
	return r.postTranslationRepo.CleanTranslations(ctx, tx, postID)
}

func (r *PostRepo) CleanCategories(ctx context.Context, tx *ent.Tx, postID int64) error {
	return r.postCategoryRepo.CleanCategories(ctx, tx, postID)
}

// ============================================================================
// OpenSearch 重索引辅助方法
//
// 仅供 SearchService.ReindexPost / ReindexAll 调用。这两个方法的 ctx 由
// SearchService 注入 SystemViewer（跨租户读 DB 的特权上下文），但写入 ES 的
// tenant_id 取自 ent.Post.TenantID（DB 记录真实值），不取自 viewer。
// 参考 search_repo.go 的安全模型注释。
// ============================================================================

// PostReindexDocument 是 PostRepo 返回给 SearchService 的单条 ES 文档数据。
// TenantID 取自 ent.Post.TenantID（DB 真实值）。
type PostReindexDocument struct {
	TenantID int64
	PostID   int64
	Language string
	Status   string
	Title    string
	Summary  string
	Content  string
}

// GetReindexDocuments 取指定帖子及其所有翻译，组装成 ES 文档数据。
//
// 安全：
//   - tenant_id 取自 ent.Post.TenantID（DB 记录），非 viewer
//   - 跳过非 PUBLISHED 状态的帖子（不入索引）
//   - 跳过 title/content 均空的翻译（避免索引无意义文档）
//   - 调用方须以 SystemViewer ctx 调用，方能跨租户读取
func (r *PostRepo) GetReindexDocuments(ctx context.Context, postID int64) ([]PostReindexDocument, error) {
	if postID == 0 {
		return nil, contentV1.ErrorBadRequest("invalid post id")
	}

	entity, err := r.entClient.Client().Post.Query().
		Where(post.IDEQ(postID)).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, contentV1.ErrorFileNotFound("post not found")
		}
		r.log.Errorf("query post for reindex failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("query post for reindex failed")
	}

	// tenant_id 取自 DB 记录，非 viewer
	var tenantID int64
	if entity.TenantID != nil {
		tenantID = *entity.TenantID
	}
	if tenantID == 0 {
		// tenant_id 为 0 的记录不应进入搜索索引
		return nil, nil
	}

	// 仅索引 PUBLISHED 状态
	if entity.Status == nil || string(*entity.Status) != "POST_STATUS_PUBLISHED" {
		return nil, nil
	}

	// 取所有翻译（ent privacy 自动过滤软删）
	translations, err := r.postTranslationRepo.ListTranslations(ctx, postID, "", nil)
	if err != nil {
		r.log.Errorf("query translations for reindex failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("query translations for reindex failed")
	}

	docs := make([]PostReindexDocument, 0, len(translations))
	for _, tr := range translations {
		if tr == nil {
			continue
		}
		// 跳过 title 和 content 均空的翻译
		if tr.GetTitle() == "" && tr.GetContent() == "" {
			continue
		}
		docs = append(docs, PostReindexDocument{
			TenantID: tenantID,
			PostID:   postID,
			Language: tr.GetLanguageCode(),
			Status:   "POST_STATUS_PUBLISHED",
			Title:    tr.GetTitle(),
			Summary:  tr.GetSummary(),
			Content:  tr.GetContent(),
		})
	}

	return docs, nil
}

// ListPublishedPostIDs 列出所有 PUBLISHED 状态帖子的 ID。
// 供 SearchService.ReindexAll 周期全量重索引使用。
func (r *PostRepo) ListPublishedPostIDs(ctx context.Context) ([]int64, error) {
	entities, err := r.entClient.Client().Post.Query().
		Select(post.FieldID).
		All(ctx)
	if err != nil {
		r.log.Errorf("list post ids for reindex failed: %s", err.Error())
		return nil, contentV1.ErrorInternalServerError("list post ids for reindex failed")
	}

	ids := make([]int64, 0, len(entities))
	for _, e := range entities {
		if e == nil || e.Status == nil {
			continue
		}
		if string(*e.Status) == "POST_STATUS_PUBLISHED" {
			ids = append(ids, e.ID)
		}
	}
	return ids, nil
}
