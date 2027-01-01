package service

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestImageVariantsAndDimensions_Phase173(t *testing.T) {
	ctx := context.Background()

	// Non-image, SVG, GIF skipped
	require.Nil(t, generateImageVariants(ctx, nil, "b", "o.txt", "text/plain", []byte("hi")))
	require.Nil(t, generateImageVariants(ctx, nil, "b", "o.svg", "image/svg+xml", []byte("<svg/>")))
	require.Nil(t, generateImageVariants(ctx, nil, "b", "o.gif", "image/gif", []byte("GIF89a")))

	// Invalid image bytes
	require.Nil(t, generateImageVariants(ctx, nil, "b", "o.png", "image/png", []byte("not-an-image")))

	// Small PNG (< 320px) skipped
	img := image.NewRGBA(image.Rect(0, 0, 100, 80))
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, img))
	require.Nil(t, generateImageVariants(ctx, nil, "b", "small.png", "image/png", buf.Bytes()))

	// imageDimensionsUnused
	w, h := imageDimensionsUnused([]byte("not-an-image"))
	require.Equal(t, uint32(0), w)
	require.Equal(t, uint32(0), h)
	w, h = imageDimensionsUnused(buf.Bytes())
	require.Equal(t, uint32(100), w)
	require.Equal(t, uint32(80), h)

	// generateImageVariantsAsync bad storagePath returns early without touching MinIO
	generateImageVariantsAsync(ctx, nil, "b", "no-slash", "image/png")
	generateImageVariantsAsync(ctx, nil, "b", "/only-leading-slash", "image/png")
}
