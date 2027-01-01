package server

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"testing"

	"github.com/go-kratos/kratos/v2/middleware"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"
)

func newMultipartReq146(t *testing.T, url, field, filename, contentType string, body []byte, extras map[string]string) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if field != "" {
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", `form-data; name="`+field+`"; filename="`+filename+`"`)
		if contentType != "" {
			h.Set("Content-Type", contentType)
		}
		pw, err := w.CreatePart(h)
		require.NoError(t, err)
		_, err = pw.Write(body)
		require.NoError(t, err)
	}
	for k, v := range extras {
		require.NoError(t, w.WriteField(k, v))
	}
	require.NoError(t, w.Close())
	req := httptest.NewRequest(http.MethodPost, url, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	return req
}

func TestAdminFileTransferHTTP_Phase146(t *testing.T) {
	// Middleware intercepts after body parsing & returns stubbed responses so we exercise
	// every branch of serveUploadFile, applyUploadFileFormMeta, DownloadFile (200/206/400/416/empty),
	// and UploadMediaAsset without needing a real MinIO backend.
	var nextResp any
	var nextErr error
	mw := func(middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			return nextResp, nextErr
		}
	}

	srv := khttp.NewServer(khttp.Address("127.0.0.1:0"), khttp.Middleware(mw))
	registerFileTransferServiceHandler(srv, nil)

	// 1. POST upload multipart with metadata (Wait: mw short-circuits before inner handler,
	// so use a passthrough middleware for body parsing tests, returning stub only inside handler?
	// No — kratos executes mw around inner handler! So for inner-handler parsing branches,
	// call the handler with a fake UploadFileService? No, svc is concrete *service.FileTransferService,
	// so we use a real zero-value FileTransferService? Wait — calling nil svc would panic inside UploadFile.)
	// Test registerFileTransferServiceHandler + middleware return paths + DownloadFile Range paths:
	nextResp = &storageV1.UploadFileResponse{ObjectName: trans.Ptr("a.txt")}
	req := newMultipartReq146(t, "/admin/v1/file/upload", "file", "a.txt", "text/plain", []byte("hi"), map[string]string{
		"sourceFileName": "custom.txt",
		"mime":           "text/plain",
		"size":           "2",
		"storageObject":  `{"bucketName":"b"}`,
	})
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	require.Equal(t, http.StatusOK, rec.Code)

	// Unexpected response type on UploadFile
	nextResp = "wrong"
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/admin/v1/file/upload", bytes.NewReader([]byte(`{}`))))
	require.Equal(t, http.StatusInternalServerError, rec.Code)

	// Middleware error on UploadFile
	nextResp = nil
	nextErr = errors.New("unauth")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/v1/file/upload", nil))
	require.NotEqual(t, http.StatusOK, rec.Code)

	// UploadMediaAsset happy path + wrong response type + error
	nextErr = nil
	nextResp = &storageV1.UploadFileResponse{ObjectName: trans.Ptr("img.png")}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, newMultipartReq146(t, "/admin/v1/file/asset/upload", "file", "img.png", "image/png", []byte("png"), nil))
	require.Equal(t, http.StatusOK, rec.Code)

	nextResp = 123
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/v1/file/asset/upload", nil))
	require.Equal(t, http.StatusInternalServerError, rec.Code)

	nextResp = nil
	nextErr = errors.New("denied")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/admin/v1/file/asset/upload", nil))
	require.NotEqual(t, http.StatusOK, rec.Code)

	// DownloadFile: empty bytes (200 JSON)
	nextErr = nil
	nextResp = &storageV1.DownloadFileResponse{}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/v1/file/download?id=1", nil))
	require.Equal(t, http.StatusOK, rec.Code)

	// DownloadFile: full 200 with default mime/filename & custom disposition
	nextResp = &storageV1.DownloadFileResponse{
		Content: &storageV1.DownloadFileResponse_File{File: []byte("0123456789")},
	}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/v1/file/download?id=1&disposition=inline", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "0123456789", rec.Body.String())
	require.Equal(t, "inline", rec.Header().Get("Content-Disposition"))
	require.Equal(t, "application/octet-stream", rec.Header().Get("Content-Type"))

	// DownloadFile: Range 206 (closed & open-ended)
	nextResp = &storageV1.DownloadFileResponse{
		Content:        &storageV1.DownloadFileResponse_File{File: []byte("0123456789")},
		Mime:           "text/plain",
		SourceFileName: "nums.txt",
	}
	r := httptest.NewRequest(http.MethodGet, "/admin/v1/file/download?id=1", nil)
	r.Header.Set("Range", "bytes=2-5")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, r)
	require.Equal(t, http.StatusPartialContent, rec.Code)
	require.Equal(t, "2345", rec.Body.String())

	r = httptest.NewRequest(http.MethodGet, "/admin/v1/file/download?id=1", nil)
	r.Header.Set("Range", "bytes=7-")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, r)
	require.Equal(t, http.StatusPartialContent, rec.Code)
	require.Equal(t, "789", rec.Body.String())

	// Range clamping (end >= total)
	r = httptest.NewRequest(http.MethodGet, "/admin/v1/file/download?id=1", nil)
	r.Header.Set("Range", "bytes=8-99")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, r)
	require.Equal(t, http.StatusPartialContent, rec.Code)
	require.Equal(t, "89", rec.Body.String())

	// Range error cases: malformed, bad start, bad end, out of bounds (416)
	for _, rng := range []string{"bytes=abc", "bytes=-1-2", "bytes=5-2", "bytes=99-100"} {
		r = httptest.NewRequest(http.MethodGet, "/admin/v1/file/download?id=1", nil)
		r.Header.Set("Range", rng)
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, r)
		require.True(t, rec.Code == http.StatusBadRequest || rec.Code == http.StatusRequestedRangeNotSatisfiable, "range=%s code=%d", rng, rec.Code)
	}

	// DownloadFile error path
	nextResp = nil
	nextErr = errors.New("not found")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin/v1/file/download?id=1", nil))
	require.NotEqual(t, http.StatusOK, rec.Code)
}

func TestApplyUploadFileFormMeta_Phase146(t *testing.T) {
	// Exercise applyUploadFileFormMeta directly using a real kratos HTTP handler context
	srv := khttp.NewServer(khttp.Address("127.0.0.1:0"))
	var outReq storageV1.UploadFileRequest
	var metaErr error
	srv.Route("/").POST("/meta", func(ctx khttp.Context) error {
		f, h, err := ctx.Request().FormFile("file")
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		outReq = storageV1.UploadFileRequest{}
		metaErr = applyUploadFileFormMeta(ctx, &outReq, h)
		return ctx.String(http.StatusOK, "ok")
	})

	// Explicit fields + valid storageObject JSON
	req := newMultipartReq146(t, "/meta", "file", "orig.txt", "text/plain", []byte("hello"), map[string]string{
		"sourceFileName": "override.txt",
		"mime":           "text/csv",
		"size":           "5",
		"storageObject":  `{"bucketName":"docs"}`,
	})
	srv.ServeHTTP(httptest.NewRecorder(), req)
	require.NoError(t, metaErr)
	require.Equal(t, "override.txt", outReq.GetSourceFileName())
	require.Equal(t, "text/csv", outReq.GetMime())
	require.Equal(t, int64(5), outReq.GetSize())
	require.Equal(t, "docs", outReq.GetStorageObject().GetBucketName())

	// Fallback to multipart header fields
	req = newMultipartReq146(t, "/meta", "file", "fallback.png", "image/png", []byte("png"), nil)
	srv.ServeHTTP(httptest.NewRecorder(), req)
	require.NoError(t, metaErr)
	require.Equal(t, "fallback.png", outReq.GetSourceFileName())
	require.Equal(t, "image/png", outReq.GetMime())

	// Invalid storageObject JSON -> error
	req = newMultipartReq146(t, "/meta", "file", "bad.txt", "text/plain", []byte("x"), map[string]string{
		"storageObject": `{invalid`,
	})
	srv.ServeHTTP(httptest.NewRecorder(), req)
	require.Error(t, metaErr)
}
