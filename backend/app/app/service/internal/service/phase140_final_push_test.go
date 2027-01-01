package service

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"

	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"
	"go-wind-cms/pkg/oss"
)

type fakeAppFileCli140 struct {
	storageV1.FileServiceClient
	err error
}

func (f fakeAppFileCli140) Create(_ context.Context, req *storageV1.CreateFileRequest, _ ...grpc.CallOption) (*storageV1.File, error) {
	if f.err != nil {
		return nil, f.err
	}
	return req.GetData(), nil
}

func TestAppFileTransferFinalPush_Phase140(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ctx := context.Background()

	ft := &FileTransferService{
		log:               bctx.NewLoggerHelper("ft/app/test"),
		fileServiceClient: fakeAppFileCli140{},
	}

	// recordFile success & error
	require.NoError(t, ft.recordFile(ctx, 1, 2, "a.png", minio.UploadInfo{Bucket: "images", Key: "2027/x.png", Size: 55}, "https://cdn/x.png"))
	ftErr := &FileTransferService{
		log:               bctx.NewLoggerHelper("ft/app/test"),
		fileServiceClient: fakeAppFileCli140{err: errors.New("db down")},
	}
	require.Error(t, ftErr.recordFile(ctx, 1, 2, "a.png", minio.UploadInfo{Bucket: "images", Key: "x.png", Size: 55}, ""))

	// directUploadFile guards
	_, err := ft.directUploadFile(ctx, nil)
	require.Error(t, err)
	_, err = ft.directUploadFile(ctx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}})
	require.Error(t, err)

	rCtx := oss.WithUploadReader(ctx, bytes.NewReader([]byte("hello")), 5)
	_, err = ft.directUploadFile(rCtx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}})
	require.Error(t, err)
	_, err = ft.directUploadFile(rCtx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Mime:          trans.Ptr("text/plain"),
	})
	require.Error(t, err)
	_, err = ft.directUploadFile(rCtx, &storageV1.UploadFileRequest{
		StorageObject:  &storageV1.StorageObject{},
		Mime:           trans.Ptr("text/plain"),
		SourceFileName: trans.Ptr("hello.txt"),
	})
	require.Error(t, err) // no auth operator
}
