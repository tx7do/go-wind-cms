package data

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestCoreDataErrorSweep_Phase172(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	errClient := newErrEntClient152(t, "phase172")
	ctx := enttest.NewSystemContext(context.Background())

	// ContentModelRepo error paths
	cmRepo := NewContentModelRepo(bctx, errClient)
	_, err := cmRepo.Get(ctx, &contentV1.GetContentModelRequest{QueryBy: &contentV1.GetContentModelRequest_Id{Id: 1}})
	require.Error(t, err)
	require.Error(t, cmRepo.Delete(ctx, &contentV1.DeleteContentModelRequest{QueryBy: &contentV1.DeleteContentModelRequest_Id{Id: 1}}))
	require.Equal(t, int64(0), cmRepo.ResolveModelIDByCategories(ctx, []int64{1, 2}))
	_, err = cmRepo.List(ctx, &paginationV1.PagingRequest{})
	require.Error(t, err)
	require.Error(t, cmRepo.ValidateValues(ctx, 1, map[string]string{"a": "1"}, 1))

	// PostRepo error paths
	postRepo := NewPostRepo(bctx, errClient, NewPostTranslationRepo(bctx, errClient), NewPostCategoryRepo(bctx, errClient), NewPostTagRepo(bctx, errClient))
	_, err = postRepo.List(ctx, &paginationV1.PagingRequest{})
	require.Error(t, err)
	_, err = postRepo.Get(ctx, &contentV1.GetPostRequest{QueryBy: &contentV1.GetPostRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = postRepo.Create(ctx, &contentV1.CreatePostRequest{Data: &contentV1.Post{}})
	require.Error(t, err)
	_, err = postRepo.Update(ctx, &contentV1.UpdatePostRequest{Id: 1, Data: &contentV1.Post{}})
	require.Error(t, err)
	require.Error(t, postRepo.Delete(ctx, &contentV1.DeletePostRequest{QueryBy: &contentV1.DeletePostRequest_Id{Id: 1}}))

	// PageRepo error paths
	pageRepo := NewPageRepo(bctx, errClient, NewPageTranslationRepo(bctx, errClient), NewSectionRepo(bctx, errClient, NewSectionTranslationRepo(bctx, errClient)))
	_, err = pageRepo.List(ctx, &paginationV1.PagingRequest{})
	require.Error(t, err)
	_, err = pageRepo.Get(ctx, &contentV1.GetPageRequest{QueryBy: &contentV1.GetPageRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = pageRepo.Create(ctx, &contentV1.CreatePageRequest{Data: &contentV1.Page{}})
	require.Error(t, err)
	_, err = pageRepo.Update(ctx, &contentV1.UpdatePageRequest{Id: 1, Data: &contentV1.Page{}})
	require.Error(t, err)
	require.Error(t, pageRepo.Delete(ctx, &contentV1.DeletePageRequest{QueryBy: &contentV1.DeletePageRequest_Id{Id: 1}}))
}
