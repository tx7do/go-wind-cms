package oss

import (
	"bytes"
	"context"
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
)

func TestOSSHelpers_Phase56(t *testing.T) {
	// UploadReader context
	r, sz := UploadReaderFromContext(context.Background())
	require.Nil(t, r)
	require.Equal(t, int64(0), sz)

	ctx := WithUploadReader(context.Background(), bytes.NewReader([]byte("hello")), 5)
	r, sz = UploadReaderFromContext(ctx)
	require.NotNil(t, r)
	require.Equal(t, int64(5), sz)

	// File extension helpers
	require.Equal(t, "png", ExtractFileExtension("photo.PNG"))
	require.Equal(t, "", ExtractFileExtension("README"))
	require.Equal(t, ".png", EnsureFileExtension("", "image/png"))
	require.Equal(t, ".png", EnsureFileExtension(".jpg", "image/png"))

	// EnsureObjectName
	obj := EnsureObjectName("uploads", "photo.png", "image/png", GenerateFileNameTypeUUID)
	require.Contains(t, obj, "uploads/")
	require.Contains(t, obj, ".png")
	obj2 := EnsureObjectName("", "photo", "image/jpeg", GenerateFileNameTypeUUID)
	require.Contains(t, obj2, ".jpg")

	// SetDownloadRange
	opts := &minio.GetObjectOptions{}
	SetDownloadRange(opts, trans.Ptr(int64(10)), trans.Ptr(int64(99)))
}
