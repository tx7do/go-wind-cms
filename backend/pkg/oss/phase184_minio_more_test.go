package oss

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

	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"
)

func TestMinIOMoreOpsMockS3_Phase184(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("location") {
			w.Header().Set("Content-Type", "application/xml")
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>us-east-1</LocationConstraint>`))
			return
		}
		switch r.Method {
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		case http.MethodPut:
			w.Header().Set("ETag", `"up184"`)
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusOK)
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

	// Presigned POST with explicit bucket & expire
	postResp, err := mc.GetUploadPresignedUrl(ctx, &storageV1.GetUploadPresignedUrlRequest{
		BucketName:    trans.Ptr("custom-bucket"),
		ContentType:   trans.Ptr("image/png"),
		FileName:      trans.Ptr("a.png"),
		ExpireSeconds: trans.Ptr(int32(300)),
		Method:        storageV1.GetUploadPresignedUrlRequest_Post,
	})
	require.NoError(t, err)
	require.NotEmpty(t, postResp.GetUploadUrl())
	require.NotEmpty(t, postResp.GetFormData())

	// DeleteFile validation & happy path
	require.Error(t, mc.DeleteFile(ctx, "", "obj"))
	require.Error(t, mc.DeleteFile(ctx, "files", ""))
	require.NoError(t, mc.DeleteFile(ctx, "files", "obj.txt"))

	// UploadFile guards & default bucket/mime/object generation
	_, _, _, err = mc.UploadFile(ctx, "files", "o", "text/plain", bytes.NewReader(nil), 0)
	require.Error(t, err)
	_, _, _, err = mc.UploadFile(ctx, "files", "o", "text/plain", bytes.NewReader([]byte("x")), MaxUploadObjectSize+1)
	require.Error(t, err)

	info, sp, dlURL, err := mc.UploadFile(ctx, "", "", "", bytes.NewReader([]byte("hello184")), 8)
	require.NoError(t, err)
	require.NotEmpty(t, info.Key)
	require.NotEmpty(t, sp)
	require.NotEmpty(t, dlURL)
}
