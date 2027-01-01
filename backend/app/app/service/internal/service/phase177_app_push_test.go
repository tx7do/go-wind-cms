package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
)

type stubPostClient177 struct {
	contentV1.PostServiceClient
}

func (stubPostClient177) SearchPosts(context.Context, *contentV1.SearchPostsRequest, ...grpc.CallOption) (*contentV1.SearchPostsResponse, error) {
	return &contentV1.SearchPostsResponse{}, nil
}
func (stubPostClient177) SearchPostsSuggest(context.Context, *contentV1.SearchPostsSuggestRequest, ...grpc.CallOption) (*contentV1.SearchPostsSuggestResponse, error) {
	return &contentV1.SearchPostsSuggestResponse{}, nil
}

func TestAppPostServiceGuards_Phase177(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	svc := &PostService{
		log:        bctx.NewLoggerHelper("post/test"),
		postClient: stubPostClient177{},
	}
	ctx := context.Background()

	require.False(t, svc.hasValidPreviewToken(ctx, 1))
	_, err := svc.Create(ctx, &contentV1.CreatePostRequest{})
	require.Error(t, err)
	_, err = svc.Update(ctx, &contentV1.UpdatePostRequest{})
	require.Error(t, err)
	_, err = svc.Delete(ctx, &contentV1.DeletePostRequest{})
	require.Error(t, err)
	_, err = svc.GetTranslation(ctx, nil)
	require.Error(t, err)

	_, err = svc.SearchPosts(ctx, &contentV1.SearchPostsRequest{})
	require.NoError(t, err)
	_, err = svc.SearchPostsSuggest(ctx, &contentV1.SearchPostsSuggestRequest{})
	require.NoError(t, err)
}
