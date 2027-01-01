package graphql

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/app/service/internal/service"
)

type fakePostCli72 struct{ contentV1.PostServiceClient }

func (f *fakePostCli72) Get(context.Context, *contentV1.GetPostRequest, ...grpc.CallOption) (*contentV1.Post, error) {
	return &contentV1.Post{
		Id:     trans.Ptr(int64(1)),
		Status: contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
		Translations: []*contentV1.PostTranslation{
			{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Hello"), Slug: trans.Ptr("hello")},
		},
	}, nil
}
func (f *fakePostCli72) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*contentV1.ListPostResponse, error) {
	return &contentV1.ListPostResponse{
		Total: 1,
		Items: []*contentV1.Post{{
			Id:     trans.Ptr(int64(1)),
			Status: contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Hello"), Slug: trans.Ptr("hello")},
			},
		}},
	}, nil
}

type fakePageCli72 struct{ contentV1.PageServiceClient }

func (f *fakePageCli72) Get(context.Context, *contentV1.GetPageRequest, ...grpc.CallOption) (*contentV1.Page, error) {
	return &contentV1.Page{
		Id:     trans.Ptr(int64(2)),
		Status: contentV1.Page_PAGE_STATUS_PUBLISHED.Enum(),
		Translations: []*contentV1.PageTranslation{
			{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("About")},
		},
	}, nil
}
func (f *fakePageCli72) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*contentV1.ListPageResponse, error) {
	return &contentV1.ListPageResponse{
		Total: 1,
		Items: []*contentV1.Page{{
			Id:     trans.Ptr(int64(2)),
			Status: contentV1.Page_PAGE_STATUS_PUBLISHED.Enum(),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("About")},
			},
		}},
	}, nil
}

type fakeCatCli72 struct{ contentV1.CategoryServiceClient }

func (f *fakeCatCli72) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*contentV1.ListCategoryResponse, error) {
	return &contentV1.ListCategoryResponse{
		Total: 1,
		Items: []*contentV1.Category{{
			Id:     trans.Ptr(int64(3)),
			Code:   trans.Ptr("news"),
			Status: contentV1.Category_CATEGORY_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("News")},
			},
		}},
	}, nil
}

type fakeTagCli72 struct{ contentV1.TagServiceClient }

func (f *fakeTagCli72) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*contentV1.ListTagResponse, error) {
	return &contentV1.ListTagResponse{
		Total: 1,
		Items: []*contentV1.Tag{{
			Id: trans.Ptr(int64(4)),
			Translations: []*contentV1.TagTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Go")},
			},
		}},
	}, nil
}

func TestGraphQLResolverDeep_Phase72(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)
	res := NewResolver(
		service.NewPostService(bctx, &fakePostCli72{}, nil, nil),
		service.NewPageService(bctx, &fakePageCli72{}, nil, nil),
		service.NewCategoryService(bctx, &fakeCatCli72{}),
		service.NewTagService(bctx, &fakeTagCli72{}),
	)
	q := res.Query()
	ctx := context.Background()
	en := "en"
	p1 := 1
	ps := 10
	id1 := "1"
	id2 := "2"
	slug := "hello"

	post, err := q.Post(ctx, &id1, nil, &en)
	require.NoError(t, err)
	require.NotNil(t, post)
	postSlug, err := q.Post(ctx, nil, &slug, &en)
	require.NoError(t, err)
	require.NotNil(t, postSlug)
	posts, err := q.Posts(ctx, &p1, &ps, &en)
	require.NoError(t, err)
	require.Len(t, posts.Items, 1)

	pg, err := q.Page(ctx, &id2, nil, &en)
	require.NoError(t, err)
	require.NotNil(t, pg)
	pgSlug, err := q.Page(ctx, nil, &slug, &en)
	require.NoError(t, err)
	require.NotNil(t, pgSlug)
	pages, err := q.Pages(ctx, &p1, &ps, &en)
	require.NoError(t, err)
	require.Len(t, pages.Items, 1)

	cats, err := q.Categories(ctx, &p1, &ps, &en)
	require.NoError(t, err)
	require.Len(t, cats.Items, 1)

	tags, err := q.Tags(ctx, &p1, &ps, &en)
	require.NoError(t, err)
	require.Len(t, tags.Items, 1)
}
