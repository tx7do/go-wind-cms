package oss

import (
	"testing"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"
)

func TestUtilsUncoveredBranches_Phase188(t *testing.T) {
	// ContentTypeToBucketName edge cases
	require.Equal(t, BucketFiles, ContentTypeToBucketName(""))
	require.Equal(t, BucketFiles, ContentTypeToBucketName("invalid-no-slash"))
	require.Equal(t, BucketImages, ContentTypeToBucketName("image/png; charset=utf-8"))
	require.Equal(t, BucketVideos, ContentTypeToBucketName("video/mp4"))
	require.Equal(t, BucketAudios, ContentTypeToBucketName("audio/mpeg"))
	require.Equal(t, BucketDocs, ContentTypeToBucketName("text/plain"))
	require.Equal(t, BucketDocs, ContentTypeToBucketName("application/pdf"))
	require.Equal(t, BucketDocs, ContentTypeToBucketName("application/json"))
	require.Equal(t, BucketDocs, ContentTypeToBucketName("application/vnd.ms-excel"))
	require.Equal(t, BucketDocs, ContentTypeToBucketName("application/vnd.openxmlformats-officedocument.wordprocessingml.document"))
	require.Equal(t, BucketFiles, ContentTypeToBucketName("application/zip"))
	require.Equal(t, BucketFiles, ContentTypeToBucketName("font/woff2"))

	// ContentTypeToFileExtension full switch coverage
	cases := map[string]string{
		"":                                    "",
		"image/jpeg":                          ".jpg",
		"image/png":                           ".png",
		"image/gif":                           ".gif",
		"image/webp":                          ".webp",
		"image/bmp":                           ".bmp",
		"image/x-icon":                        ".ico",
		"image/svg+xml":                       ".svg",
		"video/mp4":                           ".mp4",
		"video/webm":                          ".webm",
		"video/quicktime":                     ".mov",
		"video/x-matroska":                    ".mkv",
		"audio/mpeg":                          ".mp3",
		"audio/wav":                           ".wav",
		"audio/ogg":                           ".ogg",
		"audio/mp4":                           ".m4a",
		"text/plain":                          ".txt",
		"text/html":                           ".html",
		"text/css":                            ".css",
		"text/csv":                            ".csv",
		"text/xml":                            ".xml",
		"text/javascript":                     ".js",
		"text/x-lua":                          ".lua",
		"text/x-python":                       ".py",
		"text/x-shellscript":                  ".sh",
		"application/pdf":                     ".pdf",
		"application/json":                    ".json",
		"application/zip":                     ".zip",
		"application/x-tar":                   ".tar",
		"application/gzip":                    ".gz",
		"application/x-7z-compressed":         ".7z",
		"application/msword":                  ".doc",
		"application/vnd.ms-excel":            ".xls",
		"application/vnd.ms-powerpoint":       ".ppt",
		"application/octet-stream":            ".bin",
		"application/vnd.openxmlformats-officedocument.wordprocessingml.document":   ".docx",
		"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":         ".xlsx",
		"application/vnd.openxmlformats-officedocument.presentationml.presentation": ".pptx",
	}
	for ct, want := range cases {
		require.Equal(t, want, ContentTypeToFileExtension(ct), "contentType=%s", ct)
	}
	// Unknown custom media type falls through to mime.ExtensionsByType / empty
	_ = ContentTypeToFileExtension("application/x-totally-unknown-phase188")

	// GenerateFileName time-based & default
	tb := GenerateFileName(".png", GenerateFileNameTypeTimeBase)
	require.Contains(t, tb, ".png")
	require.NotEmpty(t, GenerateFileName("", GenerateFileNameTypeTimeBase))

	// EnsureObjectName empty type defaults to UUID
	obj := EnsureObjectName("/dir/", "photo.png", "image/png", "")
	require.Contains(t, obj, "dir/")
	require.Contains(t, obj, ".png")

	// EnsureFileExtension fallbacks
	require.Equal(t, "txt", EnsureFileExtension("a.TXT", "image/png"))
	require.Equal(t, ".png", EnsureFileExtension("noext", "image/png"))
	require.Equal(t, "bin", EnsureFileExtension("noext", "application/x-totally-unknown-phase188"))

	// SetDownloadRange branches
	SetDownloadRange(nil, nil, nil)
	start, end := int64(0), int64(10)
	opts := &minio.GetObjectOptions{}
	SetDownloadRange(opts, &start, &end)
	SetDownloadRange(&minio.GetObjectOptions{}, &start, nil)
	SetDownloadRange(&minio.GetObjectOptions{}, nil, &end)
}
