package service

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"

	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
	"go-wind-cms/pkg/oss"
)

type stubMediaClient183 struct {
	mediaV1.MediaAssetServiceClient
	asset *mediaV1.MediaAsset
	err   error
}

func (s stubMediaClient183) Get(context.Context, *mediaV1.GetMediaAssetRequest, ...grpc.CallOption) (*mediaV1.MediaAsset, error) {
	return s.asset, s.err
}

func TestMediaAssetServeContentS3_Phase183(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 200, 200))
	img.Set(10, 10, color.RGBA{20, 120, 220, 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	pngBytes := buf.Bytes()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("location") {
			w.Header().Set("Content-Type", "application/xml")
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>us-east-1</LocationConstraint>`))
			return
		}
		if strings.Contains(r.URL.Path, "derived-miss") || (r.Method == http.MethodGet && strings.Contains(r.URL.Path, "__w100")) {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		switch r.Method {
		case http.MethodHead, http.MethodGet:
			w.Header().Set("Content-Type", "image/png")
			w.Header().Set("Content-Length", strconv.Itoa(len(pngBytes)))
			w.Header().Set("ETag", `"png183"`)
			w.Header().Set("Last-Modified", "Fri, 02 Jan 2026 00:00:00 GMT")
			w.Header().Set("Accept-Ranges", "bytes")
			w.WriteHeader(http.StatusOK)
			if r.Method == http.MethodGet {
				_, _ = w.Write(pngBytes)
			}
		default:
			w.Header().Set("ETag", `"up183"`)
			w.WriteHeader(http.StatusOK)
		}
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

	// Non-transformable MIME rejected
	svcPdf := NewMediaAssetService(bctx, stubMediaClient183{asset: &mediaV1.MediaAsset{
		Id: trans.Ptr(int64(1)), MimeType: trans.Ptr("application/pdf"),
	}}, mc)
	require.Error(t, svcPdf.ServeContent(context.Background(), httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/c", nil), 1))

	// Invalid bucket rejected
	svcBadBucket := NewMediaAssetService(bctx, stubMediaClient183{asset: &mediaV1.MediaAsset{
		Id: trans.Ptr(int64(2)), MimeType: trans.Ptr("image/png"), StoragePath: trans.Ptr("/backups/secret.png"),
	}}, mc)
	require.Error(t, svcBadBucket.ServeContent(context.Background(), httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/c", nil), 2))

	// Valid image raw & resized
	svcOk := NewMediaAssetService(bctx, stubMediaClient183{asset: &mediaV1.MediaAsset{
		Id: trans.Ptr(int64(3)), MimeType: trans.Ptr("image/png"), StoragePath: trans.Ptr("/images/pic.png"),
	}}, mc)
	recRaw := httptest.NewRecorder()
	require.NoError(t, svcOk.ServeContent(context.Background(), recRaw, httptest.NewRequest(http.MethodGet, "/c", nil), 3))
	require.Equal(t, http.StatusOK, recRaw.Code)

	recResize := httptest.NewRecorder()
	require.NoError(t, svcOk.ServeContent(context.Background(), recResize, httptest.NewRequest(http.MethodGet, "/c?w=100", nil), 3))
	require.Equal(t, http.StatusOK, recResize.Code)
}
