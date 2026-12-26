package service

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
)

type auditSeoPostClient struct {
	contentV1.PostServiceClient
	lastQuery string
	items     []*contentV1.Post
}

func (f *auditSeoPostClient) List(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListPostResponse, error) {
	f.lastQuery = req.GetQuery()
	return &contentV1.ListPostResponse{Items: f.items}, nil
}

type auditSeoPageClient struct {
	contentV1.PageServiceClient
	lastQuery string
	items     []*contentV1.Page
}

func (f *auditSeoPageClient) List(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListPageResponse, error) {
	f.lastQuery = req.GetQuery()
	return &contentV1.ListPageResponse{Items: f.items}, nil
}

func TestSeoSitemapFiltersDraftsAndEscapesXML(t *testing.T) {
	t.Setenv("SITE_BASE_URL", "https://example.com/")
	now := timestamppb.New(time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC))

	postCli := &auditSeoPostClient{
		items: []*contentV1.Post{
			{
				Id:        trans.Ptr(int64(1)),
				Status:    trans.Ptr(contentV1.Post_POST_STATUS_PUBLISHED),
				UpdatedAt: now,
				Translations: []*contentV1.PostTranslation{
					{LanguageCode: trans.Ptr("en-US"), Slug: trans.Ptr("pub-post")},
				},
			},
			{
				Id:        trans.Ptr(int64(2)),
				Status:    trans.Ptr(contentV1.Post_POST_STATUS_DRAFT),
				UpdatedAt: now,
				Translations: []*contentV1.PostTranslation{
					{LanguageCode: trans.Ptr("en-US"), Slug: trans.Ptr("secret-draft-post")},
				},
			},
		},
	}
	pageCli := &auditSeoPageClient{
		items: []*contentV1.Page{
			{
				Id:        trans.Ptr(int64(10)),
				Status:    trans.Ptr(contentV1.Page_PAGE_STATUS_PUBLISHED),
				Slug:      trans.Ptr("about&team"),
				UpdatedAt: now,
				Translations: []*contentV1.PageTranslation{
					{LanguageCode: trans.Ptr("en-US")},
				},
			},
			{
				Id:        trans.Ptr(int64(11)),
				Status:    trans.Ptr(contentV1.Page_PAGE_STATUS_DRAFT),
				Slug:      trans.Ptr("secret-draft-page"),
				UpdatedAt: now,
				Translations: []*contentV1.PageTranslation{
					{LanguageCode: trans.Ptr("en-US")},
				},
			},
		},
	}

	svc := &SeoService{
		postClient: postCli,
		pageClient: pageCli,
		log:        log.NewHelper(log.NewStdLogger(io.Discard)),
	}

	xml, err := svc.Sitemap(context.Background())
	if err != nil {
		t.Fatalf("Sitemap unexpected error: %v", err)
	}
	if !strings.Contains(postCli.lastQuery, "POST_STATUS_PUBLISHED") {
		t.Fatalf("expected POST_STATUS_PUBLISHED filter pushed to core, got %q", postCli.lastQuery)
	}
	if !strings.Contains(pageCli.lastQuery, "PAGE_STATUS_PUBLISHED") {
		t.Fatalf("expected PAGE_STATUS_PUBLISHED filter pushed to core, got %q", pageCli.lastQuery)
	}
	if strings.Contains(xml, "id=2") || strings.Contains(xml, "secret-draft") {
		t.Fatalf("draft post/page leaked into sitemap.xml:\n%s", xml)
	}
	if !strings.Contains(xml, "id=1") || !strings.Contains(xml, "about&amp;team") {
		t.Fatalf("expected published post/page with XML escaping in sitemap.xml:\n%s", xml)
	}

	robots, err := svc.Robots(context.Background())
	if err != nil || !strings.Contains(robots, "Sitemap: https://example.com/sitemap.xml") {
		t.Fatalf("unexpected robots.txt: %q err=%v", robots, err)
	}
}
