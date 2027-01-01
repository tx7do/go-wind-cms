package service

import (
	"bytes"
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"
	"go-wind-cms/pkg/middleware/auth"
	"go-wind-cms/pkg/oss"
)

type fAppFileCli struct{ storageV1.FileServiceClient }

func (f *fAppFileCli) Get(_ context.Context, _ *storageV1.GetFileRequest, _ ...grpc.CallOption) (*storageV1.File, error) {
	return &storageV1.File{TenantId: trans.Ptr(int64(99))}, nil
}

type fAppMediaCli struct{ mediaV1.MediaAssetServiceClient }

func (f *fAppMediaCli) Get(_ context.Context, _ *mediaV1.GetMediaAssetRequest, _ ...grpc.CallOption) (*mediaV1.MediaAsset, error) {
	return &mediaV1.MediaAsset{Id: trans.Ptr(int64(1))}, nil
}

type fAppRedirectCli struct{ contentV1.RedirectServiceClient }

func (f *fAppRedirectCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListRedirectsResponse, error) {
	return &contentV1.ListRedirectsResponse{Total: 1}, nil
}

type fAppPostCli struct{ contentV1.PostServiceClient }

func (f *fAppPostCli) SearchPosts(_ context.Context, _ *contentV1.SearchPostsRequest, _ ...grpc.CallOption) (*contentV1.SearchPostsResponse, error) {
	return &contentV1.SearchPostsResponse{Total: 1}, nil
}
func (f *fAppPostCli) SearchPostsSuggest(_ context.Context, _ *contentV1.SearchPostsSuggestRequest, _ ...grpc.CallOption) (*contentV1.SearchPostsSuggestResponse, error) {
	return &contentV1.SearchPostsSuggestResponse{}, nil
}
func (f *fAppPostCli) Create(_ context.Context, _ *contentV1.CreatePostRequest, _ ...grpc.CallOption) (*contentV1.Post, error) {
	return &contentV1.Post{Id: trans.Ptr(int64(1))}, nil
}
func (f *fAppPostCli) Update(_ context.Context, _ *contentV1.UpdatePostRequest, _ ...grpc.CallOption) (*contentV1.Post, error) {
	return &contentV1.Post{Id: trans.Ptr(int64(1))}, nil
}
func (f *fAppPostCli) Delete(_ context.Context, _ *contentV1.DeletePostRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fAppPageCli struct{ contentV1.PageServiceClient }

func (f *fAppPageCli) Create(_ context.Context, _ *contentV1.CreatePageRequest, _ ...grpc.CallOption) (*contentV1.Page, error) {
	return &contentV1.Page{Id: trans.Ptr(int64(1))}, nil
}
func (f *fAppPageCli) Update(_ context.Context, _ *contentV1.UpdatePageRequest, _ ...grpc.CallOption) (*contentV1.Page, error) {
	return &contentV1.Page{Id: trans.Ptr(int64(1))}, nil
}
func (f *fAppPageCli) Delete(_ context.Context, _ *contentV1.DeletePageRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestAppBFFServices_Phase51(t *testing.T) {
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   1,
		TenantId: trans.Ptr(int64(10)),
	})

	// FileTransferService helpers & guards
	fSvc := &FileTransferService{log: log.NewHelper(log.DefaultLogger), fileServiceClient: &fAppFileCli{}}
	d, n, e := parseKey("")
	require.Equal(t, "", d+n+e)
	d, _, _ = parseKey("/dir/")
	require.Equal(t, "dir", d)
	_, n, _ = parseKey("/dir/.env")
	require.Equal(t, ".env", n)
	_, _, e = parseKey("a/b/c.JPG")
	require.Equal(t, "jpg", e)
	_, n, _ = parseKey("README")
	require.Equal(t, "README", n)

	_, err := fSvc.UploadFile(ctx, &storageV1.UploadFileRequest{Source: &storageV1.UploadFileRequest_Presign{Presign: &storageV1.PresignOption{}}})
	require.Error(t, err)
	_, err = fSvc.UploadFile(ctx, &storageV1.UploadFileRequest{})
	require.Error(t, err)
	_, err = fSvc.directUploadFile(ctx, nil)
	require.Error(t, err)
	_, err = fSvc.directUploadFile(ctx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}})
	require.Error(t, err)
	rCtx := oss.WithUploadReader(ctx, bytes.NewReader([]byte("x")), 1)
	_, err = fSvc.directUploadFile(rCtx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}})
	require.Error(t, err)
	_, err = fSvc.directUploadFile(rCtx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}, Mime: trans.Ptr("text/plain")})
	require.Error(t, err)
	_, err = fSvc.DownloadFile(context.Background(), &storageV1.DownloadFileRequest{})
	require.Error(t, err)
	_, err = fSvc.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_StorageObject{StorageObject: &storageV1.StorageObject{}}})
	require.Error(t, err)
	_, err = fSvc.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: "http://x"}})
	require.Error(t, err)
	_, err = fSvc.DownloadFile(ctx, &storageV1.DownloadFileRequest{Selector: &storageV1.DownloadFileRequest_FileId{FileId: 1}})
	require.Error(t, err)
	_, err = fSvc.downloadFileFromURL(ctx, "http://127.0.0.1/secret")
	require.Error(t, err)

	// MediaAssetService
	mSvc := &MediaAssetService{log: log.NewHelper(log.DefaultLogger), mediaClient: &fAppMediaCli{}}
	gotM, err := mSvc.Get(ctx, &mediaV1.GetMediaAssetRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), gotM.GetId())

	// RedirectService
	rSvc := &RedirectService{log: log.NewHelper(log.DefaultLogger), redirectServiceClient: &fAppRedirectCli{}}
	rd, err := rSvc.ListEnabled(ctx, &contentV1.ListRedirectsRequest{})
	require.NoError(t, err)
	require.NotNil(t, rd)

	// PostService
	pSvc := &PostService{log: log.NewHelper(log.DefaultLogger), postClient: &fAppPostCli{}}
	_, err = pSvc.SearchPosts(ctx, &contentV1.SearchPostsRequest{})
	require.NoError(t, err)
	_, err = pSvc.SearchPostsSuggest(ctx, &contentV1.SearchPostsSuggestRequest{})
	require.NoError(t, err)
	_, err = pSvc.Create(ctx, &contentV1.CreatePostRequest{})
	require.Error(t, err)
	_, err = pSvc.Update(ctx, &contentV1.UpdatePostRequest{})
	require.Error(t, err)
	_, err = pSvc.Delete(ctx, &contentV1.DeletePostRequest{})
	require.Error(t, err)

	// PageService
	pgSvc := &PageService{log: log.NewHelper(log.DefaultLogger), pageServiceClient: &fAppPageCli{}}
	_, err = pgSvc.Create(ctx, &contentV1.CreatePageRequest{})
	require.Error(t, err)
	_, err = pgSvc.Update(ctx, &contentV1.UpdatePageRequest{})
	require.Error(t, err)
	_, err = pgSvc.Delete(ctx, &contentV1.DeletePageRequest{})
	require.Error(t, err)

	// image_transform IsIdentity
	var spec TransformParams
	require.True(t, spec.IsIdentity())
}
