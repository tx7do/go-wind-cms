package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
	"go-wind-cms/pkg/oss"
)

func newMockS3BackupServer182(t *testing.T) (*httptest.Server, *oss.MinIOClient) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			if r.URL.Query().Get("list-type") == "2" {
				w.Header().Set("Content-Type", "application/xml")
				_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
  <Name>backups</Name>
  <Prefix>gowind-cms/</Prefix>
  <IsTruncated>false</IsTruncated>
  <Contents>
    <Key>gowind-cms/2026/01/01/a.json.gz</Key>
    <LastModified>2026-01-01T00:00:00.000Z</LastModified>
    <ETag>"aaa"</ETag>
    <Size>123</Size>
  </Contents>
  <Contents>
    <Key>gowind-cms/2026/01/02/b.json.gz</Key>
    <LastModified>2026-01-02T00:00:00.000Z</LastModified>
    <ETag>"bbb"</ETag>
    <Size>456</Size>
  </Contents>
</ListBucketResult>`))
				return
			}
			if r.URL.Query().Get("location") == "" && strings.Contains(r.URL.Path, "empty.json.gz") {
				w.Header().Set("Content-Length", "0")
				w.Header().Set("ETag", `"empty"`)
				w.WriteHeader(http.StatusOK)
				return
			}
			if strings.Contains(r.URL.Path, "location") || r.URL.Query().Has("location") {
				w.Header().Set("Content-Type", "application/xml")
				_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>us-east-1</LocationConstraint>`))
				return
			}
			w.Header().Set("Content-Type", "application/gzip")
			w.Header().Set("Content-Length", "15")
			w.Header().Set("ETag", `"bbb"`)
			w.Header().Set("Last-Modified", "Fri, 02 Jan 2026 00:00:00 GMT")
			w.Header().Set("Accept-Ranges", "bytes")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("fake-gzip-bytes"))
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		case http.MethodHead:
			if strings.Contains(r.URL.Path, "empty.json.gz") {
				w.Header().Set("Content-Length", "0")
				w.Header().Set("ETag", `"empty"`)
			} else {
				w.Header().Set("Content-Length", "15")
				w.Header().Set("ETag", `"bbb"`)
			}
			w.Header().Set("Last-Modified", "Fri, 02 Jan 2026 00:00:00 GMT")
			w.Header().Set("Accept-Ranges", "bytes")
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	t.Cleanup(srv.Close)

	endpoint := strings.TrimPrefix(srv.URL, "http://")
	cfg := &conf.Bootstrap{
		Oss: &conf.OSS{
			Minio: &conf.OSS_MinIO{
				Endpoint:  endpoint,
				AccessKey: "minioadmin",
				SecretKey: "minioadmin",
				UseSsl:    false,
			},
		},
	}
	return srv, oss.NewMinIoClient(cfg, log.DefaultLogger)
}

func TestBackupArchiveAndCleanerS3_Phase182(t *testing.T) {
	_, mc := newMockS3BackupServer182(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ctx := context.Background()

	// BackupArchiveService.ListBackups
	baSvc := NewBackupArchiveService(bctx, mc)
	listResp, err := baSvc.ListBackups(ctx, &taskV1.ListBackupsRequest{})
	require.NoError(t, err)
	require.Len(t, listResp.GetItems(), 2)
	// Sorted descending by LastModified
	require.Equal(t, "gowind-cms/2026/01/02/b.json.gz", listResp.GetItems()[0].GetObjectKey())

	// BackupArchiveService.DownloadBackup happy path
	dlResp, err := baSvc.DownloadBackup(ctx, &taskV1.DownloadBackupRequest{
		ObjectKey: "gowind-cms/2026/01/02/b.json.gz",
	})
	require.NoError(t, err)
	require.Equal(t, "application/gzip", dlResp.GetContentType())
	require.Equal(t, []byte("fake-gzip-bytes"), dlResp.GetFile())

	// BackupArchiveService.DownloadBackup empty object -> error
	_, err = baSvc.DownloadBackup(ctx, &taskV1.DownloadBackupRequest{
		ObjectKey: "gowind-cms/2026/01/02/empty.json.gz",
	})
	require.Error(t, err)

	// minioBackupCleaner
	cleaner := newMinioBackupCleaner(mc)
	require.NotNil(t, cleaner)
	metas, err := cleaner.listObjects(ctx, backupBucket, backupObjectPrefix)
	require.NoError(t, err)
	require.Len(t, metas, 2)
	require.NoError(t, cleaner.removeObject(ctx, backupBucket, metas[0].Key))
	// nil client guard
	emptyCleaner := &minioBackupCleaner{}
	got, err := emptyCleaner.listObjects(ctx, backupBucket, backupObjectPrefix)
	require.NoError(t, err)
	require.Nil(t, got)
}
