package service

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"
	"go-wind-cms/pkg/middleware/auth"
	"go-wind-cms/pkg/oss"
)

type fakeFileCli struct {
	storageV1.FileServiceClient
	getResp *storageV1.File
	getErr  error
}

func (f *fakeFileCli) Get(_ context.Context, _ *storageV1.GetFileRequest, _ ...grpc.CallOption) (*storageV1.File, error) {
	return f.getResp, f.getErr
}

type fakeQuotaCli struct {
	identityV1.TenantQuotaServiceClient
	err error
}

func (f *fakeQuotaCli) CheckQuota(_ context.Context, _ *identityV1.CheckQuotaRequest, _ ...grpc.CallOption) (*identityV1.CheckQuotaResponse, error) {
	return &identityV1.CheckQuotaResponse{}, f.err
}

func TestFileTransferHelpers_Phase38(t *testing.T) {
	svc := &FileTransferService{log: log.NewHelper(log.DefaultLogger)}

	require.Equal(t, "a.png", joinStorageObjectKey("", "a.png"))
	require.Equal(t, "dir/sub/a.png", joinStorageObjectKey("/dir/sub/", "/a.png"))

	require.Equal(t, "a/b", sanitizeUploadDir(" /a/.././b\\ "))
	require.Equal(t, "", sanitizeUploadDir("../../"))

	f, n, ext := parseKey("")
	require.Equal(t, "", f)
	require.Equal(t, "", n)
	require.Equal(t, "", ext)

	f, n, ext = parseKey("/dir/sub/")
	require.Equal(t, "dir/sub", f)
	require.Equal(t, "", n)
	require.Equal(t, "", ext)

	f, n, ext = parseKey("/dir/.env")
	require.Equal(t, "dir", f)
	require.Equal(t, ".env", n)
	require.Equal(t, "", ext)

	f, n, ext = parseKey("README")
	require.Equal(t, "", f)
	require.Equal(t, "README", n)
	require.Equal(t, "", ext)

	f, n, ext = parseKey("a/b/photo.JPEG")
	require.Equal(t, "a/b", f)
	require.Equal(t, "photo", n)
	require.Equal(t, "jpeg", ext)

	require.Equal(t, "files", svc.mimeTypeToBucketName(""))
	require.Equal(t, "images", svc.mimeTypeToBucketName("image/png"))
	require.Equal(t, "videos", svc.mimeTypeToBucketName("video/mp4"))
	require.Equal(t, "audios", svc.mimeTypeToBucketName("audio/mpeg"))
	require.Equal(t, "files", svc.mimeTypeToBucketName("application/pdf"))

	require.Equal(t, mediaV1.MediaAsset_ASSET_TYPE_UNSPECIFIED, *svc.mimeTypeToAssetType(""))
	require.Equal(t, mediaV1.MediaAsset_ASSET_TYPE_IMAGE, *svc.mimeTypeToAssetType("image/png; charset=utf-8"))
	require.Equal(t, mediaV1.MediaAsset_ASSET_TYPE_VIDEO, *svc.mimeTypeToAssetType("video/mp4"))
	require.Equal(t, mediaV1.MediaAsset_ASSET_TYPE_AUDIO, *svc.mimeTypeToAssetType("audio/ogg"))
	require.Equal(t, mediaV1.MediaAsset_ASSET_TYPE_ARCHIVE, *svc.mimeTypeToAssetType("application/zip"))
	require.Equal(t, mediaV1.MediaAsset_ASSET_TYPE_DOCUMENT, *svc.mimeTypeToAssetType("application/pdf"))
	require.Equal(t, mediaV1.MediaAsset_ASSET_TYPE_DOCUMENT, *svc.mimeTypeToAssetType("application/msword"))
	require.Equal(t, mediaV1.MediaAsset_ASSET_TYPE_DOCUMENT, *svc.mimeTypeToAssetType("application/vnd.ms-excel"))
	require.Equal(t, mediaV1.MediaAsset_ASSET_TYPE_DOCUMENT, *svc.mimeTypeToAssetType("application/vnd.ms-powerpoint"))
	require.Equal(t, mediaV1.MediaAsset_ASSET_TYPE_OTHER, *svc.mimeTypeToAssetType("text/plain"))
	require.False(t, svc.isDocumentMimeType("text/plain"))
	require.False(t, svc.isArchiveMimeType("text/plain"))
}

func TestFileTransferGuards_Phase38(t *testing.T) {
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   1,
		TenantId: trans.Ptr(int64(10)),
	})
	svc := &FileTransferService{
		log:               log.NewHelper(log.DefaultLogger),
		fileServiceClient: &fakeFileCli{getErr: errors.New("not found")},
		tenantQuotaClient: &fakeQuotaCli{err: errors.New("quota exceeded")},
	}

	// UploadFile guards
	_, err := svc.UploadFile(ctx, &storageV1.UploadFileRequest{
		Source: &storageV1.UploadFileRequest_Presign{Presign: &storageV1.PresignOption{}},
	})
	require.Error(t, err)

	_, err = svc.UploadFile(ctx, &storageV1.UploadFileRequest{})
	require.Error(t, err)

	_, err = svc.directUploadFile(ctx, nil)
	require.Error(t, err)

	_, err = svc.directUploadFile(ctx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}})
	require.Error(t, err)

	rCtx := oss.WithUploadReader(ctx, bytes.NewReader([]byte("hi")), 2)
	_, err = svc.directUploadFile(rCtx, &storageV1.UploadFileRequest{StorageObject: &storageV1.StorageObject{}})
	require.Error(t, err)

	_, err = svc.directUploadFile(rCtx, &storageV1.UploadFileRequest{
		StorageObject: &storageV1.StorageObject{},
		Mime:          trans.Ptr("text/plain"),
	})
	require.Error(t, err)

	// No auth context
	_, err = svc.directUploadFile(oss.WithUploadReader(context.Background(), bytes.NewReader([]byte("hi")), 2), &storageV1.UploadFileRequest{
		StorageObject:  &storageV1.StorageObject{},
		Mime:           trans.Ptr("text/plain"),
		SourceFileName: trans.Ptr("a.txt"),
	})
	require.Error(t, err)

	// Quota exceeded
	_, err = svc.directUploadFile(rCtx, &storageV1.UploadFileRequest{
		StorageObject:  &storageV1.StorageObject{},
		Mime:           trans.Ptr("text/plain"),
		SourceFileName: trans.Ptr("a.txt"),
	})
	require.ErrorContains(t, err, "quota exceeded")

	// Streaming default branch in UploadFile hits directUploadFile
	_, err = svc.UploadFile(rCtx, &storageV1.UploadFileRequest{
		StorageObject:  &storageV1.StorageObject{},
		Mime:           trans.Ptr("text/plain"),
		SourceFileName: trans.Ptr("a.txt"),
	})
	require.ErrorContains(t, err, "quota exceeded")

	// DownloadFile guards
	_, err = svc.DownloadFile(context.Background(), &storageV1.DownloadFileRequest{})
	require.Error(t, err)

	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_StorageObject{StorageObject: &storageV1.StorageObject{}},
	})
	require.Error(t, err)

	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_DownloadUrl{DownloadUrl: "http://example.com/a"},
	})
	require.Error(t, err)

	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{})
	require.Error(t, err)

	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 1},
	})
	require.ErrorContains(t, err, "file not found")

	svc.fileServiceClient = &fakeFileCli{getResp: &storageV1.File{TenantId: trans.Ptr(int64(99))}}
	_, err = svc.DownloadFile(ctx, &storageV1.DownloadFileRequest{
		Selector: &storageV1.DownloadFileRequest_FileId{FileId: 1},
	})
	require.ErrorContains(t, err, "forbidden")

	// downloadFileFromURL SSRF guard
	_, err = svc.downloadFileFromURL(ctx, "http://127.0.0.1:8080/secret")
	require.Error(t, err)

	// UploadMediaAsset guards
	_, err = svc.UploadMediaAsset(ctx, nil)
	require.Error(t, err)
	_, err = svc.UploadMediaAsset(ctx, &storageV1.UploadMediaAssetRequest{})
	require.Error(t, err)
	_, err = svc.UploadMediaAsset(oss.WithUploadReader(context.Background(), bytes.NewReader([]byte("x")), 1), &storageV1.UploadMediaAssetRequest{})
	require.Error(t, err)
	_, err = svc.UploadMediaAsset(rCtx, &storageV1.UploadMediaAssetRequest{})
	require.ErrorContains(t, err, "quota exceeded")
}

func TestImageVariantsHelpers_Phase38(t *testing.T) {
	require.Nil(t, generateImageVariants(context.Background(), nil, "b", "a.svg", "image/svg+xml", []byte("<svg/>")))
	require.Nil(t, generateImageVariants(context.Background(), nil, "b", "a.gif", "image/gif", []byte("GIF89a")))
	require.Nil(t, generateImageVariants(context.Background(), nil, "b", "a.txt", "text/plain", []byte("hi")))
	require.Nil(t, generateImageVariants(context.Background(), nil, "b", "a.png", "image/png", []byte("not-a-png")))

	// Small image (< 320x320) skipped
	img := image.NewRGBA(image.Rect(0, 0, 100, 80))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	require.Nil(t, generateImageVariants(context.Background(), nil, "b", "a.png", "image/png", buf.Bytes()))

	w, h := imageDimensionsUnused(buf.Bytes())
	require.Equal(t, uint32(100), w)
	require.Equal(t, uint32(80), h)

	w, h = imageDimensionsUnused([]byte("invalid"))
	require.Equal(t, uint32(0), w)
	require.Equal(t, uint32(0), h)

	// Bad storagePath returns early without panicking on nil MinIOClient
	generateImageVariantsAsync(context.Background(), nil, "b", "no-slash", "image/png")
}
