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

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"
	"go-wind-cms/pkg/middleware/auth"
	"go-wind-cms/pkg/oss"
)

type stubAppFileClient186 struct {
	storageV1.FileServiceClient
}

func (stubAppFileClient186) Create(context.Context, *storageV1.CreateFileRequest, ...grpc.CallOption) (*storageV1.File, error) {
	return &storageV1.File{Id: trans.Ptr(int64(186))}, nil
}

func TestAppDirectUploadFileFull_Phase186(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("location") {
			w.Header().Set("Content-Type", "application/xml")
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>us-east-1</LocationConstraint>`))
			return
		}
		w.Header().Set("ETag", `"up186"`)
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
		log:               bctx.NewLoggerHelper("ft/test"),
		mc:                mc,
		fileServiceClient: stubAppFileClient186{},
	}

	// Guards
	_, err := svc.directUploadFile(context.Background(), nil)
	require.Error(t, err)
	_, err = svc.directUploadFile(context.Background(), &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}})
	require.Error(t, err)

	data := []byte("app-upload-186")
	ctxNoAuth := oss.WithUploadReader(context.Background(), bytes.NewReader(data), int64(len(data)))
	_, err = svc.directUploadFile(ctxNoAuth, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}})
	require.Error(t, err)
	_, err = svc.directUploadFile(ctxNoAuth, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{}, Mime: trans.Ptr("text/plain"),
	})
	require.Error(t, err)
	_, err = svc.directUploadFile(ctxNoAuth, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{}, Mime: trans.Ptr("text/plain"), SourceFileName: trans.Ptr("a.txt"),
	})
	require.Error(t, err)

	// Happy path
	ctxAuth := auth.NewContext(oss.WithUploadReader(context.Background(), bytes.NewReader(data), int64(len(data))), &authenticationV1.UserTokenPayload{
		UserId:    1,
		TenantId:  trans.Ptr(int64(1)),
		DataScope: identityV1.DataScope_ALL.Enum(),
	})
	resp, err := svc.directUploadFile(ctxAuth, &storageV1.UploadFileRequest{
		StorageObject:  &storageV1.StorageObject{FileDirectory: trans.Ptr("docs/")},
		Mime:           trans.Ptr("text/plain"),
		SourceFileName: trans.Ptr("a.txt"),
	})
	require.NoError(t, err)
	require.NotNil(t, resp)
}
