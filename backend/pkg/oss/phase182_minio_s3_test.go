package oss

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"

	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"
)

func TestMinIOClientMockS3_Phase182(t *testing.T) {
	bucketExists := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodHead:
			if bucketExists {
				w.WriteHeader(http.StatusOK)
			} else {
				w.WriteHeader(http.StatusNotFound)
			}
		case http.MethodPut:
			bucketExists = true
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			if r.URL.Query().Has("location") {
				w.Header().Set("Content-Type", "application/xml")
				_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>us-east-1</LocationConstraint>`))
				return
			}
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	endpoint := strings.TrimPrefix(srv.URL, "http://")
	mc := NewMinIoClient(&conf.Bootstrap{
		Oss: &conf.OSS{
			Minio: &conf.OSS_MinIO{
				Endpoint:  endpoint,
				AccessKey: "minioadmin",
				SecretKey: "minioadmin",
				UseSsl:    false,
			},
		},
	}, log.DefaultLogger)
	require.NotNil(t, mc)
	require.NotNil(t, mc.GetClient())

	ctx := context.Background()
	exists, err := mc.BucketExists(ctx, "files")
	require.NoError(t, err)
	require.False(t, exists)

	require.NoError(t, mc.EnsureBucketExists(ctx, "files"))
	exists, err = mc.BucketExists(ctx, "files")
	require.NoError(t, err)
	require.True(t, exists)

	// Presigned PUT
	ct := "image/png"
	fn := "pic.png"
	dir := "img/"
	putResp, err := mc.GetUploadPresignedUrl(ctx, &storageV1.GetUploadPresignedUrlRequest{
		ContentType:   &ct,
		FileName:      &fn,
		FileDirectory: &dir,
		Method:        storageV1.GetUploadPresignedUrlRequest_Put,
	})
	require.NoError(t, err)
	require.NotEmpty(t, putResp.GetUploadUrl())
	require.NotEmpty(t, putResp.GetDownloadUrl())
}
