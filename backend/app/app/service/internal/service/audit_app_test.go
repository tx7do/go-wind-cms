package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	commentV1 "go-wind-cms/api/gen/go/comment/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

func appTestLogger() *log.Helper {
	return log.NewHelper(log.NewStdLogger(io.Discard))
}

// ─── CommentService fakes & bug regression tests ───

type fakeCommentClient struct {
	commentV1.CommentServiceClient
	listReq    *paginationV1.PagingRequest
	listResp   *commentV1.ListCommentResponse
	getResp    *commentV1.Comment
	createReq  *commentV1.CreateCommentRequest
	updateReq  *commentV1.UpdateCommentRequest
	deletedID  int64
}

func (f *fakeCommentClient) List(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*commentV1.ListCommentResponse, error) {
	f.listReq = req
	return f.listResp, nil
}
func (f *fakeCommentClient) Get(context.Context, *commentV1.GetCommentRequest, ...grpc.CallOption) (*commentV1.Comment, error) {
	return f.getResp, nil
}
func (f *fakeCommentClient) Create(_ context.Context, req *commentV1.CreateCommentRequest, _ ...grpc.CallOption) (*commentV1.Comment, error) {
	f.createReq = req
	return req.GetData(), nil
}
func (f *fakeCommentClient) Update(_ context.Context, req *commentV1.UpdateCommentRequest, _ ...grpc.CallOption) (*commentV1.Comment, error) {
	f.updateReq = req
	return req.GetData(), nil
}
func (f *fakeCommentClient) Delete(_ context.Context, req *commentV1.DeleteCommentRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	f.deletedID = req.GetId()
	return &emptypb.Empty{}, nil
}

func TestAppCommentUpdatePreventsNilPanicAndSelfApproval(t *testing.T) {
	fc := &fakeCommentClient{
		getResp: &commentV1.Comment{
			Id:        trans.Ptr(int64(10)),
			CreatedBy: trans.Ptr(int64(99)),
		},
	}
	svc := &CommentService{log: appTestLogger(), commentClient: fc}
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 99, Username: trans.Ptr("alice")})

	// Nil request / nil Data / zero ID must return 400 instead of panicking
	if _, err := svc.Update(ctx, nil); err == nil {
		t.Fatal("nil request should return error")
	}
	if _, err := svc.Update(ctx, &commentV1.UpdateCommentRequest{Id: 10, Data: nil}); err == nil {
		t.Fatal("nil Data should return error")
	}
	if _, err := svc.Update(ctx, &commentV1.UpdateCommentRequest{Id: 0, Data: &commentV1.Comment{}}); err == nil {
		t.Fatal("zero Id should return error")
	}

	// Owner tries to self-approve and spoof ownership via Update + UpdateMask
	req := &commentV1.UpdateCommentRequest{
		Id: 10,
		Data: &commentV1.Comment{
			Content:    trans.Ptr("edited text"),
			Status:     trans.Ptr(commentV1.Comment_STATUS_APPROVED),
			AuthorId:   trans.Ptr(int64(1)),
			AuthorType: trans.Ptr(commentV1.Comment_AUTHOR_TYPE_ADMIN),
			CreatedBy:  trans.Ptr(int64(1)),
			ObjectId:   trans.Ptr(int64(777)),
		},
		UpdateMask: &fieldmaskpb.FieldMask{
			Paths: []string{"content", "status", "author_id", "authorType", "created_by", "objectId"},
		},
	}
	if _, err := svc.Update(ctx, req); err != nil {
		t.Fatalf("owner update failed: %v", err)
	}
	sent := fc.updateReq
	if sent.Data.Status != nil || sent.Data.AuthorId != nil || sent.Data.AuthorType != nil ||
		sent.Data.CreatedBy != nil || sent.Data.ObjectId != nil {
		t.Fatalf("sensitive fields must be cleared: %+v", sent.Data)
	}
	if sent.Data.GetUpdatedBy() != 99 {
		t.Fatalf("UpdatedBy should be forced to operator 99, got %d", sent.Data.GetUpdatedBy())
	}
	if len(sent.UpdateMask.Paths) != 1 || sent.UpdateMask.Paths[0] != "content" {
		t.Fatalf("UpdateMask should only keep content, got %v", sent.UpdateMask.Paths)
	}
}

func TestAppCommentOwnershipAndModerationVisibility(t *testing.T) {
	fc := &fakeCommentClient{
		getResp: &commentV1.Comment{
			Id:        trans.Ptr(int64(10)),
			CreatedBy: trans.Ptr(int64(42)),
			Status:    trans.Ptr(commentV1.Comment_STATUS_PENDING),
		},
		listResp: &commentV1.ListCommentResponse{
			Items: []*commentV1.Comment{
				{Id: trans.Ptr(int64(1)), Status: trans.Ptr(commentV1.Comment_STATUS_APPROVED)},
				{Id: trans.Ptr(int64(2)), Status: trans.Ptr(commentV1.Comment_STATUS_PENDING)},
				{Id: trans.Ptr(int64(3)), Status: trans.Ptr(commentV1.Comment_STATUS_SPAM)},
			},
			Total: 3,
		},
	}
	svc := &CommentService{log: appTestLogger(), commentClient: fc}

	// Public Get hides pending comment
	if _, err := svc.Get(context.Background(), &commentV1.GetCommentRequest{Id: 10}); err == nil {
		t.Fatal("pending comment should not be publicly visible")
	}

	// Public List pushes down STATUS_APPROVED and keeps pagination total accurate
	listReq := &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{Query: `{"object_id":5}`},
	}
	list, err := svc.List(context.Background(), listReq)
	if err != nil || len(list.Items) != 1 || list.Total != 1 {
		t.Fatalf("unexpected filtered list: %+v err=%v", list, err)
	}
	if !strings.Contains(fc.listReq.GetQuery(), `"status":"STATUS_APPROVED"`) ||
		!strings.Contains(fc.listReq.GetQuery(), `"object_id":5`) {
		t.Fatalf("expected pushed-down status filter preserving object_id, got %s", fc.listReq.GetQuery())
	}

	// When server already filtered and reports total=25 across pages, Total must stay 25
	fc.listResp = &commentV1.ListCommentResponse{
		Items: []*commentV1.Comment{
			{Id: trans.Ptr(int64(1)), Status: trans.Ptr(commentV1.Comment_STATUS_APPROVED)},
		},
		Total: 25,
	}
	paged, err := svc.List(context.Background(), &paginationV1.PagingRequest{})
	if err != nil || paged.Total != 25 || len(paged.Items) != 1 {
		t.Fatalf("expected total=25 preserved, got total=%d len=%d err=%v", paged.Total, len(paged.Items), err)
	}

	// Non-owner cannot Delete or Update
	otherCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 99})
	if _, err := svc.Delete(otherCtx, &commentV1.DeleteCommentRequest{QueryBy: &commentV1.DeleteCommentRequest_Id{Id: 10}}); err == nil {
		t.Fatal("non-owner delete must be forbidden")
	}

	// Owner can Delete
	ownerCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 42})
	if _, err := svc.Delete(ownerCtx, &commentV1.DeleteCommentRequest{QueryBy: &commentV1.DeleteCommentRequest_Id{Id: 10}}); err != nil || fc.deletedID != 10 {
		t.Fatalf("owner delete failed: deletedID=%d err=%v", fc.deletedID, err)
	}

	// Guest Create requires name & email
	if _, err := svc.Create(context.Background(), &commentV1.CreateCommentRequest{Data: &commentV1.Comment{}}); err == nil {
		t.Fatal("guest comment without name/email must fail")
	}
	if _, err := svc.Create(context.Background(), &commentV1.CreateCommentRequest{
		Data: &commentV1.Comment{
			AuthorName:  trans.Ptr("Guest"),
			AuthorEmail: trans.Ptr("g@example.com"),
			Status:      trans.Ptr(commentV1.Comment_STATUS_APPROVED),
		},
	}); err != nil {
		t.Fatalf("valid guest comment failed: %v", err)
	}
	if fc.createReq.Data.GetAuthorType() != commentV1.Comment_AUTHOR_TYPE_GUEST ||
		fc.createReq.Data.GetStatus() != commentV1.Comment_STATUS_PENDING {
		t.Fatalf("guest comment must be forced GUEST + PENDING: %+v", fc.createReq.Data)
	}
}

// ─── SeoService ───

type fakeSeoPostClient struct {
	contentV1.PostServiceClient
	lastReq          *paginationV1.PagingRequest
	items            []*contentV1.Post
	total            int64
	post             *contentV1.Post
	translation      *contentV1.PostTranslation
	translationCalls int
}

func (f *fakeSeoPostClient) List(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListPostResponse, error) {
	f.lastReq = req
	return &contentV1.ListPostResponse{Items: f.items, Total: f.total}, nil
}

func (f *fakeSeoPostClient) Get(_ context.Context, _ *contentV1.GetPostRequest, _ ...grpc.CallOption) (*contentV1.Post, error) {
	return f.post, nil
}

func (f *fakeSeoPostClient) GetTranslation(_ context.Context, _ *contentV1.GetPostRequest, _ ...grpc.CallOption) (*contentV1.PostTranslation, error) {
	f.translationCalls++
	return f.translation, nil
}

type fakeSeoPageClient struct {
	contentV1.PageServiceClient
	lastReq          *paginationV1.PagingRequest
	items            []*contentV1.Page
	total            int64
	page             *contentV1.Page
	translation      *contentV1.PageTranslation
	translationCalls int
}

func (f *fakeSeoPageClient) List(_ context.Context, req *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListPageResponse, error) {
	f.lastReq = req
	return &contentV1.ListPageResponse{Items: f.items, Total: f.total}, nil
}

func (f *fakeSeoPageClient) Get(_ context.Context, _ *contentV1.GetPageRequest, _ ...grpc.CallOption) (*contentV1.Page, error) {
	return f.page, nil
}

func (f *fakeSeoPageClient) GetTranslation(_ context.Context, _ *contentV1.GetPageRequest, _ ...grpc.CallOption) (*contentV1.PageTranslation, error) {
	f.translationCalls++
	return f.translation, nil
}

func TestSeoServiceSitemapAndRobots(t *testing.T) {
	svc := &SeoService{
		log:        appTestLogger(),
		postClient: &fakeSeoPostClient{items: []*contentV1.Post{{Id: trans.Ptr(int64(1)), Status: trans.Ptr(contentV1.Post_POST_STATUS_PUBLISHED), UpdatedAt: timestamppb.New(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)), Translations: []*contentV1.PostTranslation{{LanguageCode: trans.Ptr("zh-CN"), Slug: trans.Ptr("hello")}}}}},
		pageClient: &fakeSeoPageClient{items: []*contentV1.Page{{Id: trans.Ptr(int64(2)), Status: trans.Ptr(contentV1.Page_PAGE_STATUS_PUBLISHED), Slug: trans.Ptr("about"), Translations: []*contentV1.PageTranslation{{LanguageCode: trans.Ptr("en-US")}}}}},
	}

	t.Setenv("SITE_BASE_URL", "")
	emptyXML, err := svc.Sitemap(context.Background())
	if err != nil || !strings.Contains(emptyXML, "SITE_BASE_URL not configured") {
		t.Fatalf("expected empty sitemap comment, got %q err=%v", emptyXML, err)
	}
	robots, _ := svc.Robots(context.Background())
	if strings.Contains(robots, "Sitemap:") {
		t.Fatalf("robots should omit Sitemap when base unset: %q", robots)
	}

	t.Setenv("SITE_BASE_URL", "https://example.com/")
	t.Setenv("SEO_POST_PATH", `/{locale}/post/detail?id={id}&slug={slug}`)
	xml, err := svc.Sitemap(context.Background())
	if err != nil {
		t.Fatalf("Sitemap failed: %v", err)
	}
	if !strings.Contains(xml, "https://example.com/zh-CN/post/detail?id=1&amp;slug=hello") {
		t.Fatalf("post URL missing or not XML-escaped:\n%s", xml)
	}
	if !strings.Contains(xml, "<lastmod>2026-12-01</lastmod>") {
		t.Fatalf("lastmod missing:\n%s", xml)
	}
	if !strings.Contains(xml, "https://example.com/en-US/page/detail?slug=about") {
		t.Fatalf("page URL fallback to parent slug missing:\n%s", xml)
	}
	robots, _ = svc.Robots(context.Background())
	if !strings.Contains(robots, "Sitemap: https://example.com/sitemap.xml") {
		t.Fatalf("robots missing Sitemap: %q", robots)
	}
}

// ─── Experiment helpers ───

func TestExperimentBucketingAndAssignment(t *testing.T) {
	b1 := visitorBucket("1:abc")
	b2 := visitorBucket("1:abc")
	if b1 != b2 || b1 < 0 || b1 >= 100 {
		t.Fatalf("visitorBucket unstable or out of range: %d, %d", b1, b2)
	}

	vA := &contentV1.ExperimentVariant{Name: trans.Ptr("A"), Weight: trans.Ptr(int32(30)), Conditions: trans.Ptr(`[{"field":"locale","op":"eq","value":"en-US"}]`)}
	vB := &contentV1.ExperimentVariant{Name: trans.Ptr("B"), Weight: trans.Ptr(int32(50))}
	exp := &contentV1.Experiment{
		AssignmentType: contentV1.Experiment_ASSIGNMENT_TYPE_RULE.Enum(),
		Variants:       []*contentV1.ExperimentVariant{vA, vB},
	}

	// Rule hit overrides bucket
	if got := assignVariant(exp, 95, context.Background(), "en-US"); got.GetName() != "A" {
		t.Fatalf("expected rule match A, got %v", got)
	}
	// Rule miss falls back to weight bucket
	if got := assignVariant(exp, 10, context.Background(), "zh-CN"); got.GetName() != "A" {
		t.Fatalf("expected bucket 10 -> A, got %v", got)
	}
	if got := assignVariant(exp, 50, context.Background(), "zh-CN"); got.GetName() != "B" {
		t.Fatalf("expected bucket 50 -> B, got %v", got)
	}
	if got := assignVariant(exp, 90, context.Background(), "zh-CN"); got != nil {
		t.Fatalf("expected bucket 90 -> nil (default), got %v", got)
	}

	if matchConditions("bad json", context.Background(), "en-US") {
		t.Fatal("bad JSON should not match")
	}
	if matchConditions("[]", context.Background(), "en-US") {
		t.Fatal("empty array should not match")
	}
	if !matchConditions(`[{"field":"locale","op":"contains","value":"EN"}]`, context.Background(), "en-US") {
		t.Fatal("case-insensitive contains should match")
	}
	if !matchConditions(`[{"field":"locale","op":"exists"}]`, context.Background(), "en-US") {
		t.Fatal("exists should match")
	}
	if !matchConditions(`[{"field":"locale","op":"ne","value":"zh-CN"}]`, context.Background(), "en-US") {
		t.Fatal("ne should match")
	}
	if !isMobileUA("Mozilla/5.0 (iPhone; CPU iPhone OS 17_0)") || isMobileUA("Mozilla/5.0 (X11; Linux x86_64)") {
		t.Fatal("isMobileUA failed")
	}
	if !containsFold("Hello World", "WORLD") || containsFold("Hello", "xyz") || !containsFold("abc", "") {
		t.Fatal("containsFold failed")
	}
	_ = httptest.NewRequest(http.MethodGet, "/", nil)
}

func TestAppPostAndPageListPushDownPublishedFilter(t *testing.T) {
	postCli := &fakeSeoPostClient{
		items: []*contentV1.Post{
			{Id: trans.Ptr(int64(1)), Status: contentV1.Post_POST_STATUS_PUBLISHED.Enum()},
		},
		total: 42,
	}
	postSvc := &PostService{log: appTestLogger(), postClient: postCli}
	postResp, err := postSvc.List(context.Background(), &paginationV1.PagingRequest{
		FilteringType: &paginationV1.PagingRequest_Query{Query: `{"category_id":3}`},
	})
	if err != nil || postResp.Total != 42 || len(postResp.Items) != 1 {
		t.Fatalf("expected post total=42 preserved, got %+v err=%v", postResp, err)
	}
	if !strings.Contains(postCli.lastReq.GetQuery(), `"status":"POST_STATUS_PUBLISHED"`) ||
		!strings.Contains(postCli.lastReq.GetQuery(), `"category_id":3`) {
		t.Fatalf("post status filter not pushed down: %s", postCli.lastReq.GetQuery())
	}

	pageCli := &fakeSeoPageClient{
		items: []*contentV1.Page{
			{Id: trans.Ptr(int64(2)), Status: contentV1.Page_PAGE_STATUS_PUBLISHED.Enum()},
			{Id: trans.Ptr(int64(3)), Status: contentV1.Page_PAGE_STATUS_DRAFT.Enum()},
		},
		total: 10,
	}
	pageSvc := &PageService{log: appTestLogger(), pageServiceClient: pageCli}
	pageResp, err := pageSvc.List(context.Background(), &paginationV1.PagingRequest{})
	if err != nil || pageResp.Total != 9 || len(pageResp.Items) != 1 {
		t.Fatalf("expected draft stripped and total decremented to 9, got total=%d len=%d err=%v", pageResp.Total, len(pageResp.Items), err)
	}
	if !strings.Contains(pageCli.lastReq.GetQuery(), `"status":"PAGE_STATUS_PUBLISHED"`) {
		t.Fatalf("page status filter not pushed down: %s", pageCli.lastReq.GetQuery())
	}
}

func TestMediaAssetEtagMatchesAndServeImageBytes(t *testing.T) {
	if !etagMatches("*", `"img-1"`) || !etagMatches(`"other", "img-1"`, `"img-1"`) || etagMatches(`"other"`, `"img-1"`) {
		t.Fatal("etagMatches failed")
	}

	// 200 OK path
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/app/v1/media-assets/1/content", nil)
	serveImageBytes(rec, req, `"img-1-raw"`, "image/png", []byte("png-bytes"))
	if rec.Code != http.StatusOK || rec.Body.String() != "png-bytes" || rec.Header().Get("ETag") != `"img-1-raw"` {
		t.Fatalf("expected 200 png-bytes, got code=%d body=%q etag=%q", rec.Code, rec.Body.String(), rec.Header().Get("ETag"))
	}

	// 304 Not Modified path
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/app/v1/media-assets/1/content", nil)
	req.Header.Set("If-None-Match", `"img-1-raw"`)
	serveImageBytes(rec, req, `"img-1-raw"`, "image/png", []byte("png-bytes"))
	if rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
		t.Fatalf("expected 304 empty body, got code=%d len=%d", rec.Code, rec.Body.Len())
	}
}

func TestAppGetTranslationEnforcesPublishedGate(t *testing.T) {
	// Post: nil req rejected
	postCli := &fakeSeoPostClient{
		post:        &contentV1.Post{Id: trans.Ptr(int64(10)), Status: contentV1.Post_POST_STATUS_DRAFT.Enum()},
		translation: &contentV1.PostTranslation{Title: trans.Ptr("secret draft")},
	}
	postSvc := &PostService{log: appTestLogger(), postClient: postCli}
	if _, err := postSvc.GetTranslation(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil post GetTranslation req")
	}
	// Post: draft must be blocked without invoking downstream GetTranslation
	if _, err := postSvc.GetTranslation(context.Background(), &contentV1.GetPostRequest{QueryBy: &contentV1.GetPostRequest_Id{Id: 10}}); err == nil {
		t.Fatal("expected not found for draft post GetTranslation")
	}
	if postCli.translationCalls != 0 {
		t.Fatalf("downstream post GetTranslation should not be called for draft, got %d", postCli.translationCalls)
	}
	// Post: published allowed
	postCli.post.Status = contentV1.Post_POST_STATUS_PUBLISHED.Enum()
	tr, err := postSvc.GetTranslation(context.Background(), &contentV1.GetPostRequest{QueryBy: &contentV1.GetPostRequest_Id{Id: 10}})
	if err != nil || tr.GetTitle() != "secret draft" || postCli.translationCalls != 1 {
		t.Fatalf("expected published post translation, got %+v err=%v calls=%d", tr, err, postCli.translationCalls)
	}

	// Page: nil req rejected
	pageCli := &fakeSeoPageClient{
		page:        &contentV1.Page{Id: trans.Ptr(int64(20)), Status: contentV1.Page_PAGE_STATUS_DRAFT.Enum()},
		translation: &contentV1.PageTranslation{Title: trans.Ptr("secret page")},
	}
	pageSvc := &PageService{log: appTestLogger(), pageServiceClient: pageCli}
	if _, err := pageSvc.GetTranslation(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil page GetTranslation req")
	}
	// Page: draft must be blocked without invoking downstream GetTranslation
	if _, err := pageSvc.GetTranslation(context.Background(), &contentV1.GetPageRequest{QueryBy: &contentV1.GetPageRequest_Id{Id: 20}}); err == nil {
		t.Fatal("expected not found for draft page GetTranslation")
	}
	if pageCli.translationCalls != 0 {
		t.Fatalf("downstream page GetTranslation should not be called for draft, got %d", pageCli.translationCalls)
	}
	// Page: published allowed
	pageCli.page.Status = contentV1.Page_PAGE_STATUS_PUBLISHED.Enum()
	ptr, err := pageSvc.GetTranslation(context.Background(), &contentV1.GetPageRequest{QueryBy: &contentV1.GetPageRequest_Id{Id: 20}})
	if err != nil || ptr.GetTitle() != "secret page" || pageCli.translationCalls != 1 {
		t.Fatalf("expected published page translation, got %+v err=%v calls=%d", ptr, err, pageCli.translationCalls)
	}
}
