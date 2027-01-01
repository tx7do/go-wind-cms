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
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"

	"go-wind-cms/pkg/oss"
)

func TestImageVariantsFullS3_Phase183(t *testing.T) {
	// Create a 400x400 PNG (> thumbnail 320px threshold)
	img := image.NewRGBA(image.Rect(0, 0, 400, 400))
	for y := 0; y < 400; y++ {
		for x := 0; x < 400; x++ {
			img.Set(x, y, color.RGBA{uint8(x % 256), uint8(y % 256), 120, 255})
		}
	}
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	pngBytes := buf.Bytes()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has("location") {
			w.Header().Set("Content-Type", "application/xml")
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint>us-east-1</LocationConstraint>`))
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

	res := generateImageVariants(context.Background(), mc, "media", "dir/hero.png", "image/png", pngBytes)
	require.Len(t, res, 3)
	require.Contains(t, res, "thumbnail")
	require.Contains(t, res, "medium")
	require.Contains(t, res, "large")

	// Also exercise generateImageVariantsAsync end-to-end
	generateImageVariantsAsync(context.Background(), mc, "media", "/media/dir/hero.png", "image/png")
}
