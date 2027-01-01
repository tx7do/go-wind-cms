package oss

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"

	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"
)

func TestMinIODownloadAndGetInfoAllBranches_Phase187(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("location") {
			w.Header().Set("Content-Type", "application/xml")
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>us-east-1</LocationConstraint>`))
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		w.Header().Set("Content-Length", "9")
		w.Header().Set("ETag", `"dl187"`)
		w.Header().Set("Last-Modified", "Fri, 02 Jan 2026 00:00:00 GMT")
		w.Header().Set("Accept-Ranges", "bytes")
		w.WriteHeader(http.StatusOK)
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte("hello-187"))
		}
	}))
	defer srv.Close()

	mc := NewMinIoClient(&conf.Bootstrap{
		Oss: &conf.OSS{
			Minio: &conf.OSS_MinIO{
				Endpoint:  strings.TrimPrefix(srv.URL, "http://"),
				AccessKey: "minioadmin",
				SecretKey: "minioadmin",
				UseSsl:    false,
			},
		},
	}, log.DefaultLogger)
	ctx := context.Background()

	// DownloadFile: direct, presigned, FileId, invalid
	dlDirect, err := mc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{BucketName: trans.Ptr("files"), ObjectName: trans.Ptr("a.txt")},
		},
		AcceptMime: trans.Ptr("text/plain"),
	})
	require.NoError(t, err)
	require.Equal(t, []byte("hello-187"), dlDirect.GetFile())

	dlPre, err := mc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{BucketName: trans.Ptr("files"), ObjectName: trans.Ptr("a.txt")},
		},
		PreferPresignedUrl:   trans.Ptr(true),
		PresignExpireSeconds: trans.Ptr(int32(60)),
	})
	require.NoError(t, err)
	require.NotEmpty(t, dlPre.GetDownloadUrl())

	_, err = mc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 1},
	})
	require.Error(t, err)
	_, err = mc.DownloadFile(ctx, &storageV1.DownloadFileRequest{})
	require.Error(t, err)
}
