package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

type stubIMSender105 struct {
	sent int
}

func (s *stubIMSender105) SendSystemNotification(ctx context.Context, title, content string, recipientIDs []int64) (int64, error) {
	s.sent += len(recipientIDs)
	return 1, nil
}

func TestContentHealthService_Phase105(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.WriteHeader(http.StatusOK)
		case "/no-head":
			if r.Method == http.MethodHead {
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	ptRepo := data.NewPostTranslationRepo(bctx, entClient)
	pcRepo := data.NewPostCategoryRepo(bctx, entClient)
	ptgRepo := data.NewPostTagRepo(bctx, entClient)
	postRepo := data.NewPostRepo(bctx, entClient, ptRepo, pcRepo, ptgRepo)

	// Create published post missing summary + containing links
	_, err := postRepo.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Status:   contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
			AuthorId: trans.Ptr(int64(7)),
			Translations: []*contentV1.PostTranslation{
				{
					LanguageCode: trans.Ptr("en"),
					Title:        trans.Ptr("Health Post"),
					Content: trans.Ptr(
						`<a href="` + srv.URL + `/ok">ok</a> ` +
							`<a href="` + srv.URL + `/no-head">nh</a> ` +
							`<a href="` + srv.URL + `/404">dead</a>`,
					),
				},
			},
		},
	})
	require.NoError(t, err)

	svc := NewContentHealthService(bctx, postRepo)
	// Bypass safe-client loopback guard for local httptest server
	svc.httpClient = srv.Client()
	im := &stubIMSender105{}
	svc.RegisterInternalMessages(im)

	require.NoError(t, svc.AsyncContentHealthSweep("content.health.sweep", nil))
	require.Equal(t, 1, im.sent)

	// Helper coverage
	require.Nil(t, extractExternalLinks(""))
	links := extractExternalLinks(`[a](https://example.com/a) href='https://example.com/b' [dup](https://example.com/a)`)
	require.Len(t, links, 2)
	require.Equal(t, 2, countDistinctPosts([]string{"《A》(#1) x", "《A》(#1) y", "《B》(#2) z"}))
	require.Equal(t, "a", firstNonEmptyMcp("a", "b"))
	require.Equal(t, "b", firstNonEmptyMcp("", "b"))
	_, err = svc.probeLink("://invalid")
	require.Error(t, err)
}

func TestContentModelService_Phase105(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	cmRepo := data.NewContentModelRepo(bctx, entClient)
	catTrRepo := data.NewCategoryTranslationRepo(bctx, entClient)
	catRepo := data.NewCategoryRepo(bctx, entClient, catTrRepo)
	ptRepo := data.NewPostTranslationRepo(bctx, entClient)
	pcRepo := data.NewPostCategoryRepo(bctx, entClient)
	ptgRepo := data.NewPostTagRepo(bctx, entClient)
	postRepo := data.NewPostRepo(bctx, entClient, ptRepo, pcRepo, ptgRepo)
	pgTrRepo := data.NewPageTranslationRepo(bctx, entClient)
	secTrRepo := data.NewSectionTranslationRepo(bctx, entClient)
	secRepo := data.NewSectionRepo(bctx, entClient, secTrRepo)
	pageRepo := data.NewPageRepo(bctx, entClient, pgTrRepo, secRepo)

	svc := NewContentModelService(bctx, cmRepo, postRepo, pageRepo)

	// Guards
	_, err := svc.GetModelByPost(ctx, nil)
	require.Error(t, err)
	respEmpty, err := svc.ResolveContentReferences(ctx, nil)
	require.NoError(t, err)
	require.Empty(t, respEmpty.GetItems())

	_, err = svc.GetComponentDefinition(ctx, nil)
	require.Error(t, err)
	_, err = svc.CreateComponentDefinition(ctx, nil)
	require.Error(t, err)
	_, err = svc.UpdateComponentDefinition(ctx, nil)
	require.Error(t, err)
	_, err = svc.SaveComponentFieldDefinitions(ctx, nil)
	require.Error(t, err)
	_, err = svc.DeleteComponentDefinition(ctx, nil)
	require.Error(t, err)

	// Model + category + post
	model, err := svc.Create(ctx, &contentV1.CreateContentModelRequest{
		Data: &contentV1.ContentModel{
			Code: trans.Ptr("article-105"),
			Translations: []*contentV1.ContentModelTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Article 105")},
			},
			Fields: []*contentV1.FieldDefinition{
				{Name: trans.Ptr("subtitle"), Type: contentV1.FieldDefinition_FIELD_TYPE_TEXT.Enum()},
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, model)

	cat, err := catRepo.Create(ctx, &contentV1.CreateCategoryRequest{
		Data: &contentV1.Category{
			Code:           trans.Ptr("cat-105"),
			Status:         contentV1.Category_CATEGORY_STATUS_ACTIVE.Enum(),
			ContentModelId: trans.Ptr(model.GetId()),
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Cat 105")},
			},
		},
	})
	require.NoError(t, err)

	post, err := postRepo.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Status:      contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
			CategoryIds: []int64{cat.GetId()},
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Ref Post"), Slug: trans.Ptr("ref-post")},
			},
		},
	})
	require.NoError(t, err)

	page, err := pageRepo.Create(ctx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Status: contentV1.Page_PAGE_STATUS_PUBLISHED.Enum(),
			Slug:   trans.Ptr("ref-page"),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Ref Page")},
			},
		},
	})
	require.NoError(t, err)

	// GetModelByPost
	gotModel, err := svc.GetModelByPost(ctx, &contentV1.GetModelByPostRequest{PostId: post.GetId()})
	require.NoError(t, err)
	require.Equal(t, model.GetId(), gotModel.GetId())

	// ResolveContentReferences (valid post + page + dup + invalid)
	refs, err := svc.ResolveContentReferences(ctx, &contentV1.ResolveContentReferencesRequest{
		LanguageCode: trans.Ptr("en"),
		Refs: []string{
			"post:" + formatInt64(post.GetId()),
			"post:" + formatInt64(post.GetId()),
			"page:" + formatInt64(page.GetId()),
			"invalid:1",
			"post:999999",
		},
	})
	require.NoError(t, err)
	require.Len(t, refs.GetItems(), 2)

	// List / Count / ListFieldDefinitions / Update / Delete
	cnt, err := svc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt.GetCount(), int64(1))
	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.NotEmpty(t, listResp.GetItems())
	fields, err := svc.ListFieldDefinitions(ctx, &contentV1.ListFieldDefinitionsRequest{ContentModelId: model.GetId()})
	require.NoError(t, err)
	require.Len(t, fields.GetItems(), 1)
	_, err = svc.Delete(ctx, &contentV1.DeleteContentModelRequest{QueryBy: &contentV1.DeleteContentModelRequest_Id{Id: model.GetId()}})
	require.NoError(t, err)
}

func formatInt64(v int64) string {
	return string(appendInt64(nil, v))
}

func appendInt64(dst []byte, v int64) []byte {
	if v == 0 {
		return append(dst, '0')
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return append(dst, buf[i:]...)
}
