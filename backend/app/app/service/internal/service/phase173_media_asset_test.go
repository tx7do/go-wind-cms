package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMediaAssetHelpers_Phase173(t *testing.T) {
	// etagMatches
	require.True(t, etagMatches("*", `"abc"`))
	require.True(t, etagMatches(`"x", "abc"`, `"abc"`))
	require.False(t, etagMatches(`"x", "y"`, `"abc"`))
	require.False(t, etagMatches("", `"abc"`))

	// serveImageBytes 200 OK
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/img", nil)
	serveImageBytes(rec, req, `"etag-1"`, "image/png", []byte("pngdata"))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, `"etag-1"`, rec.Header().Get("ETag"))
	require.Equal(t, "image/png", rec.Header().Get("Content-Type"))
	require.Equal(t, "pngdata", rec.Body.String())

	// serveImageBytes 304 Not Modified
	rec304 := httptest.NewRecorder()
	req304 := httptest.NewRequest(http.MethodGet, "/img", nil)
	req304.Header.Set("If-None-Match", `"etag-1"`)
	serveImageBytes(rec304, req304, `"etag-1"`, "image/png", []byte("pngdata"))
	require.Equal(t, http.StatusNotModified, rec304.Code)

	// ServeContent invalid transform params
	svc := &MediaAssetService{}
	recBad := httptest.NewRecorder()
	reqBad := httptest.NewRequest(http.MethodGet, "/img?w=notanumber", nil)
	require.Error(t, svc.ServeContent(context.Background(), recBad, reqBad, 1))
}
