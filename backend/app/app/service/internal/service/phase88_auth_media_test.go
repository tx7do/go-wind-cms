package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"

	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
)

type fakeAppMediaCli88 struct{ mediaV1.MediaAssetServiceClient }

func (f *fakeAppMediaCli88) Get(context.Context, *mediaV1.GetMediaAssetRequest, ...grpc.CallOption) (*mediaV1.MediaAsset, error) {
	return &mediaV1.MediaAsset{
		Id:       trans.Ptr(int64(1)),
		MimeType: trans.Ptr("image/png"),
	}, nil
}

func TestAppMediaAndServe_Phase88(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)
	maSvc := NewMediaAssetService(bctx, &fakeAppMediaCli88{}, nil)

	// etagMatches & serveImageBytes
	require.True(t, etagMatches(`"abc"`, `"abc"`))
	require.False(t, etagMatches(`"xyz"`, `"abc"`))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/media/1", nil)
	serveImageBytes(rec, req, `"etag88"`, "image/png", []byte("pngbytes"))
	require.Equal(t, http.StatusOK, rec.Code)

	rec304 := httptest.NewRecorder()
	req304 := httptest.NewRequest(http.MethodGet, "/media/1", nil)
	req304.Header.Set("If-None-Match", `"etag88"`)
	serveImageBytes(rec304, req304, `"etag88"`, "image/png", []byte("pngbytes"))
	require.Equal(t, http.StatusNotModified, rec304.Code)

	// ServeContent (mc == nil -> graceful error)
	recSC := httptest.NewRecorder()
	_ = maSvc.ServeContent(context.Background(), recSC, req, 1)
}
