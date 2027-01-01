package server

import (
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
)

func TestMcpServerHelpers_WaveP(t *testing.T) {
	// clampLimit
	var req mcp.CallToolRequest
	require.Equal(t, 10, clampLimit(req, 10))
	req.Params.Arguments = map[string]any{"limit": float64(25)}
	require.Equal(t, 25, clampLimit(req, 10))
	req.Params.Arguments = map[string]any{"limit": float64(999)}
	require.Equal(t, 50, clampLimit(req, 10))

	// firstPostTitleMcp
	require.Equal(t, "", firstPostTitleMcp(nil))
	require.Equal(t, "", firstPostTitleMcp(&contentV1.Post{}))
	require.Equal(t, "Hello MCP", firstPostTitleMcp(&contentV1.Post{
		Translations: []*contentV1.PostTranslation{{Title: trans.Ptr("Hello MCP")}},
	}))

	// formatDateMcp
	require.Equal(t, "-", formatDateMcp(nil))
	require.Equal(t, "2026-10-01 12:00", formatDateMcp(timestamppb.New(time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC))))

	// truncateRunesMcp
	require.Equal(t, "short", truncateRunesMcp("short", 10))
	require.Contains(t, truncateRunesMcp("你好世界欢迎使用", 4), "你好世界")
}
