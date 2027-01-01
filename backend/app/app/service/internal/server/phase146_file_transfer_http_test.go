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

func newAppMultipartReq146(t *testing.T, url, field, filename, contentType string, body []byte, extras map[string]string) *http.Request {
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

func TestAppFileTransferHTTP_Phase146(t *testing.T) {
	var nextResp any
	var nextErr error
	mw := func(middleware.Handler) middleware.Handler {
		return func(ctx context.Context, req any) (any, error) {
			return nextResp, nextErr
		}
	}

	srv := khttp.NewServer(khttp.Address("127.0.0.1:0"), khttp.Middleware(mw))
	registerFileTransferServiceHandler(srv, nil)

	// UploadFile POST/PUT: ok, wrong type, err
	nextResp = &storageV1.UploadFileResponse{ObjectName: trans.Ptr("a.txt")}
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, newAppMultipartReq146(t, "/app/v1/file/upload", "file", "a.txt", "text/plain", []byte("hi"), nil))
	require.Equal(t, http.StatusOK, rec.Code)

	nextResp = "wrong"
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/app/v1/file/upload", bytes.NewReader([]byte(`{}`))))
	require.Equal(t, http.StatusInternalServerError, rec.Code)

	nextResp = nil
	nextErr = errors.New("unauth")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/app/v1/file/upload", nil))
	require.NotEqual(t, http.StatusOK, rec.Code)

	// DownloadFile: empty, full 200, Range 206, open Range, clamped Range, invalid Range, err
	nextErr = nil
	nextResp = &storageV1.DownloadFileResponse{}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/app/v1/file/download?id=1", nil))
	require.Equal(t, http.StatusOK, rec.Code)

	nextResp = &storageV1.DownloadFileResponse{
		Content: &storageV1.DownloadFileResponse_File{File: []byte("0123456789")},
	}
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/app/v1/file/download?id=1&disposition=inline", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "0123456789", rec.Body.String())

	nextResp = &storageV1.DownloadFileResponse{
		Content:        &storageV1.DownloadFileResponse_File{File: []byte("0123456789")},
		Mime:           "text/plain",
		SourceFileName: "nums.txt",
	}
	for _, tc := range []struct {
		rng  string
		code int
		body string
	}{
		{"bytes=2-5", http.StatusPartialContent, "2345"},
		{"bytes=7-", http.StatusPartialContent, "789"},
		{"bytes=8-99", http.StatusPartialContent, "89"},
		{"bytes=abc", http.StatusBadRequest, ""},
		{"bytes=-1-2", http.StatusBadRequest, ""},
		{"bytes=5-2", http.StatusBadRequest, ""},
		{"bytes=99-100", http.StatusRequestedRangeNotSatisfiable, ""},
	} {
		r := httptest.NewRequest(http.MethodGet, "/app/v1/file/download?id=1", nil)
		r.Header.Set("Range", tc.rng)
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, r)
		require.Equal(t, tc.code, rec.Code, "range=%s", tc.rng)
		if tc.body != "" {
			require.Equal(t, tc.body, rec.Body.String())
		}
	}

	nextResp = nil
	nextErr = errors.New("not found")
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/app/v1/file/download?id=1", nil))
	require.NotEqual(t, http.StatusOK, rec.Code)
}

func TestAppApplyUploadFileFormMeta_Phase146(t *testing.T) {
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

	req := newAppMultipartReq146(t, "/meta", "file", "orig.txt", "text/plain", []byte("hello"), map[string]string{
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

	req = newAppMultipartReq146(t, "/meta", "file", "fallback.png", "image/png", []byte("png"), nil)
	srv.ServeHTTP(httptest.NewRecorder(), req)
	require.NoError(t, metaErr)
	require.Equal(t, "fallback.png", outReq.GetSourceFileName())

	req = newAppMultipartReq146(t, "/meta", "file", "bad.txt", "text/plain", []byte("x"), map[string]string{
		"storageObject": `{invalid`,
	})
	srv.ServeHTTP(httptest.NewRecorder(), req)
	require.Error(t, metaErr)
}
