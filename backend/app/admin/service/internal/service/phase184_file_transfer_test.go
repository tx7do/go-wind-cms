package service

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"
	"go-wind-cms/pkg/middleware/auth"
	"go-wind-cms/pkg/oss"
)

type stubFileClient184 struct {
	storageV1.FileServiceClient
}

func (stubFileClient184) Create(context.Context, *storageV1.CreateFileRequest, ...grpc.CallOption) (*storageV1.File, error) {
	return &storageV1.File{Id: trans.Ptr(int64(77))}, nil
}
func (stubFileClient184) Delete(context.Context, *storageV1.DeleteFileRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type stubMediaAssetClient184 struct {
	mediaV1.MediaAssetServiceClient
	dup *mediaV1.MediaAsset
}

func (s stubMediaAssetClient184) FindByHash(context.Context, *mediaV1.FindMediaAssetByHashRequest, ...grpc.CallOption) (*mediaV1.FindMediaAssetByHashResponse, error) {
	return &mediaV1.FindMediaAssetByHashResponse{Asset: s.dup}, nil
}
func (stubMediaAssetClient184) Create(context.Context, *mediaV1.CreateMediaAssetRequest, ...grpc.CallOption) (*mediaV1.MediaAsset, error) {
	return &mediaV1.MediaAsset{Id: trans.Ptr(int64(88))}, nil
}

func TestUploadMediaAssetDeep_Phase184(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("location") {
			w.Header().Set("Content-Type", "application/xml")
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>us-east-1</LocationConstraint>`))
			return
		}
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("ETag", `"up184"`)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	mc := oss.NewMinIoClient(&conf.Bootstrap{
		Oss: &conf.OSS{
			Minio: &conf.OSS_MinIO{
				Endpoint:  strings.TrimPrefix(srv.URL, "http://"),
				AccessKey: "minioadmin",
				SecretKey: "minioadmin",
				UseSsl:    false,
			},
		},
	}, log.DefaultLogger)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)

	svc := &FileTransferService{
		log:                     bctx.NewLoggerHelper("ft/test"),
		mc:                      mc,
		fileServiceClient:       stubFileClient184{},
		mediaAssetServiceClient: stubMediaAssetClient184{},
	}

	// Nil req & missing reader & missing operator guards
	_, err := svc.UploadMediaAsset(context.Background(), nil)
	require.Error(t, err)
	_, err = svc.UploadMediaAsset(context.Background(), &storageV1.UploadMediaAssetRequest{})
	require.Error(t, err)
	data := []byte("hello-media-184")
	ctxNoAuth := oss.WithUploadReader(context.Background(), bytes.NewReader(data), int64(len(data)))
	_, err = svc.UploadMediaAsset(ctxNoAuth, &storageV1.UploadMediaAssetRequest{})
	require.Error(t, err)

	// Happy path
	ctxAuth := auth.NewContext(ctxNoAuth, &authenticationV1.UserTokenPayload{
		UserId:    1,
		TenantId:  trans.Ptr(int64(1)),
		DataScope: identityV1.DataScope_ALL.Enum(),
	})
	resp, err := svc.UploadMediaAsset(ctxAuth, &storageV1.UploadMediaAssetRequest{
		MimeType:       trans.Ptr("text/plain"),
		SourceFileName: trans.Ptr("note.txt"),
	})
	require.NoError(t, err)
	require.NotNil(t, resp)

	// Duplicate hash branch -> 409 Conflict
	svc.mediaAssetServiceClient = stubMediaAssetClient184{dup: &mediaV1.MediaAsset{Id: trans.Ptr(int64(99))}}
	ctxDup := auth.NewContext(oss.WithUploadReader(context.Background(), bytes.NewReader(data), int64(len(data))), &authenticationV1.UserTokenPayload{
		UserId:    1,
		TenantId:  trans.Ptr(int64(1)),
		DataScope: identityV1.DataScope_ALL.Enum(),
	})
	_, err = svc.UploadMediaAsset(ctxDup, &storageV1.UploadMediaAssetRequest{
		MimeType:       trans.Ptr("text/plain"),
		SourceFileName: trans.Ptr("note.txt"),
	})
	require.Error(t, err)
}
