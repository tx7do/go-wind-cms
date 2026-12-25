package service

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	kratosMetadata "github.com/go-kratos/kratos/v2/metadata"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/tx7do/go-utils/trans"

	appV1 "go-wind-cms/api/gen/go/app/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	entmiddleware "go-wind-cms/pkg/middleware/ent"
	"go-wind-cms/pkg/preview"
)

type PageService struct {
	appV1.PageServiceHTTPServer

	pageServiceClient contentV1.PageServiceClient
	experimentClient  contentV1.ExperimentServiceClient
	tenantResolve     entmiddleware.TenantResolver
	log               *log.Helper
}

func NewPageService(ctx *bootstrap.Context, pageServiceClient contentV1.PageServiceClient, experimentClient contentV1.ExperimentServiceClient, tenantResolve entmiddleware.TenantResolver) *PageService {
	return &PageService{
		log:               ctx.NewLoggerHelper("page/service/app-service"),
		pageServiceClient: pageServiceClient,
		experimentClient:  experimentClient,
		tenantResolve:     tenantResolve,
	}
}

// withTenantMetadata 匿名链路的 BFF→core gRPC 需要 host 解析的租户元数据
// （SearchPosts/RecordView 同款：x-md-global-tenant-id 仅内网可信注入）。
func (s *PageService) withTenantMetadata(ctx context.Context) context.Context {
	if s.tenantResolve != nil {
		if hr, ok := khttp.RequestFromServerContext(ctx); ok && hr != nil && hr.Host != "" {
			if tid, err := s.tenantResolve.ResolveTenantIDByDomain(ctx, hr.Host); err == nil && tid > 0 {
				return kratosMetadata.AppendToClientContext(ctx, "x-md-global-tenant-id", strconv.FormatInt(int64(tid), 10))
			}
		}
	}
	return ctx
}

func (s *PageService) List(ctx context.Context, req *paginationV1.PagingRequest) (*contentV1.ListPageResponse, error) {
	if req == nil {
		req = &paginationV1.PagingRequest{}
	}
	// 下推 status=PAGE_STATUS_PUBLISHED 过滤到服务端，避免内存过滤导致分页与 total 失真
	query := map[string]any{}
	if raw := req.GetQuery(); raw != "" {
		if err := json.Unmarshal([]byte(raw), &query); err != nil {
			query = map[string]any{}
		}
	}
	query["status"] = contentV1.Page_PAGE_STATUS_PUBLISHED.String()
	if b, err := json.Marshal(query); err == nil {
		req.FilteringType = &paginationV1.PagingRequest_Query{Query: string(b)}
	}

	resp, err := s.pageServiceClient.List(ctx, req)
	if err != nil {
		return nil, err
	}
	// 防御性兜底：仅当服务端仍返回非已发布页面时剔除并同步扣减 total
	if resp != nil {
		origLen := len(resp.GetItems())
		filtered := make([]*contentV1.Page, 0, origLen)
		for _, p := range resp.GetItems() {
			if p != nil && p.GetStatus() == contentV1.Page_PAGE_STATUS_PUBLISHED {
				filtered = append(filtered, p)
			}
		}
		if removed := origLen - len(filtered); removed > 0 {
			resp.Items = filtered
			if resp.Total >= int64(removed) {
				resp.Total -= int64(removed)
			} else {
				resp.Total = int64(len(filtered))
			}
		}
	}
	return resp, nil
}

func (s *PageService) Get(ctx context.Context, req *contentV1.GetPageRequest) (*contentV1.Page, error) {
	// HTTP 路径变量 id 恒被绑定（生成客户端以 /pages/{id} 发请求），0 表示"未提供"。
	// 此时若带 slug 查询串，则改按 slug 解析，支撑 /page/detail?slug=about 这类前台路由。
	if req.GetId() == 0 && req.GetSlug() != "" {
		req.QueryBy = &contentV1.GetPageRequest_Slug{Slug: req.GetSlug()}
	}
	resp, err := s.pageServiceClient.Get(ctx, req)
	if err != nil {
		return nil, err
	}
	// 公开端点仅返回已发布页面，草稿/归档/私有等状态按未找到处理；
	// 持有效预览令牌（admin 签发的短时效 HMAC）时放行草稿供后台预览
	if resp == nil || resp.GetStatus() != contentV1.Page_PAGE_STATUS_PUBLISHED {
		if !s.hasValidPreviewToken(ctx, preview.KindPage, resp.GetId()) {
			return nil, contentV1.ErrorNotFound("page not found")
		}
	}
	// 运行中的内容实验：命中变体时以变体 sections 整页替换（best-effort）
	s.applyExperiment(s.withTenantMetadata(ctx), resp, req.GetLocale())
	return resp, nil
}

// hasValidPreviewToken 校验请求 query 里的 preview_token：令牌有效且指向该资源
// （kind/Id 匹配）时放行；令牌存在但无效按"不存在"处理，不暴露令牌有效性细节。
func (s *PageService) hasValidPreviewToken(ctx context.Context, kind string, targetID int64) bool {
	token := rawQueryValue(ctx, "preview_token")
	if token == "" {
		return false
	}
	id, err := preview.Verify(token, kind, time.Now())
	if err != nil {
		s.log.Warnf("preview token rejected (kind=%s): %v", kind, err)
		return false
	}
	return id != 0 && id == targetID
}

// GetBySlug 按 slug 获取已发布页面（SEO 路由 /page/{slug} 的数据源）。
func (s *PageService) GetBySlug(ctx context.Context, req *appV1.GetPageBySlugRequest) (*contentV1.Page, error) {
	if req == nil || req.GetSlug() == "" {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}
	coreReq := &contentV1.GetPageRequest{
		QueryBy: &contentV1.GetPageRequest_Slug{Slug: req.GetSlug()},
	}
	if req.GetLocale() != "" {
		coreReq.Locale = trans.Ptr(req.GetLocale())
	}
	resp, err := s.pageServiceClient.Get(ctx, coreReq)
	if err != nil {
		return nil, err
	}
	// 公开 SEO 路由仅返回已发布页面
	if resp == nil || resp.GetStatus() != contentV1.Page_PAGE_STATUS_PUBLISHED {
		return nil, contentV1.ErrorNotFound("page not found")
	}
	// 运行中的内容实验：命中变体时以变体 sections 整页替换（best-effort）
	s.applyExperiment(s.withTenantMetadata(ctx), resp, req.GetLocale())
	return resp, nil
}

// rawQueryValue 从 kratos transport 读原始 HTTP 请求的 query 参数
// （生成代码按 proto 字段装配 query，preview_token 不在消息内，须旁路读取）。
func rawQueryValue(ctx context.Context, key string) string {
	if hr, ok := khttp.RequestFromServerContext(ctx); ok && hr != nil {
		return hr.URL.Query().Get(key)
	}
	return ""
}

// Create/Update/Delete 在 app（公开站点）服务上禁用：CMS 内容的写操作应经由 admin 服务。
func (s *PageService) Create(_ context.Context, _ *contentV1.CreatePageRequest) (*contentV1.Page, error) {
	return nil, contentV1.ErrorForbidden("content mutation is not allowed on the public app service")
}

func (s *PageService) Update(_ context.Context, _ *contentV1.UpdatePageRequest) (*contentV1.Page, error) {
	return nil, contentV1.ErrorForbidden("content mutation is not allowed on the public app service")
}

func (s *PageService) Delete(_ context.Context, _ *contentV1.DeletePageRequest) (*emptypb.Empty, error) {
	return nil, contentV1.ErrorForbidden("content mutation is not allowed on the public app service")
}

func (s *PageService) GetTranslation(ctx context.Context, req *contentV1.GetPageRequest) (*contentV1.PageTranslation, error) {
	if req == nil {
		return nil, contentV1.ErrorBadRequest("invalid parameter")
	}
	// 公开翻译端点必须校验所属页面已发布（或持有效 preview_token），防止越权读取草稿/私有内容
	checkReq := &contentV1.GetPageRequest{
		QueryBy: req.GetQueryBy(),
		Locale:  req.Locale,
	}
	if req.GetId() == 0 && req.GetSlug() != "" {
		checkReq.QueryBy = &contentV1.GetPageRequest_Slug{Slug: req.GetSlug()}
	}
	if _, err := s.Get(ctx, checkReq); err != nil {
		return nil, err
	}
	return s.pageServiceClient.GetTranslation(ctx, req)
}
