package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"

	commentV1 "go-wind-cms/api/gen/go/comment/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/admin/service/internal/service"
)

type fakePostCli124 struct {
	contentV1.PostServiceClient
}

func (fakePostCli124) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*contentV1.ListPostResponse, error) {
	return &contentV1.ListPostResponse{
		Total: 1,
		Items: []*contentV1.Post{{
			Id:        trans.Ptr(int64(1)),
			Status:    contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
			CreatedAt: timestamppb.Now(),
			Translations: []*contentV1.PostTranslation{{
				Title: trans.Ptr("Post 124"),
			}},
		}},
	}, nil
}

func (fakePostCli124) Get(context.Context, *contentV1.GetPostRequest, ...grpc.CallOption) (*contentV1.Post, error) {
	return &contentV1.Post{
		Id:          trans.Ptr(int64(1)),
		Status:      contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
		PublishTime: timestamppb.Now(),
		Translations: []*contentV1.PostTranslation{{
			Title:   trans.Ptr("Post 124"),
			Content: trans.Ptr("Hello MCP body"),
		}},
	}, nil
}

func (fakePostCli124) Create(context.Context, *contentV1.CreatePostRequest, ...grpc.CallOption) (*contentV1.Post, error) {
	return &contentV1.Post{Id: trans.Ptr(int64(2))}, nil
}

type fakeSocialCli124 struct {
	socialV1.SocialServiceClient
}

func (fakeSocialCli124) GetSocialDistributionSummary(context.Context, *emptypb.Empty, ...grpc.CallOption) (*socialV1.SocialDistributionSummary, error) {
	return &socialV1.SocialDistributionSummary{TotalPublished: trans.Ptr(int64(3))}, nil
}

func (fakeSocialCli124) ListSocialDistributions(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*socialV1.ListSocialDistributionsResponse, error) {
	return &socialV1.ListSocialDistributionsResponse{
		Total: 1,
		Items: []*socialV1.SocialDistribution{{
			Id:           trans.Ptr(int64(10)),
			Platform:     socialV1.Platform_PLATFORM_BLUESKY.Enum(),
			Status:       socialV1.SocialDistribution_STATUS_FAILED.Enum(),
			OverrideText: trans.Ptr("dist body"),
			AccountName:  trans.Ptr("@me"),
			ExternalUri:  trans.Ptr("https://bsky.app/x"),
			ErrorMessage: trans.Ptr("timeout"),
		}},
	}, nil
}

func (fakeSocialCli124) PublishSocialDistribution(context.Context, *socialV1.PublishSocialDistributionRequest, ...grpc.CallOption) (*socialV1.SocialDistribution, error) {
	return &socialV1.SocialDistribution{
		Id:          trans.Ptr(int64(10)),
		Status:      socialV1.SocialDistribution_STATUS_PUBLISHING.Enum(),
		ExternalUri: trans.Ptr("https://bsky.app/y"),
	}, nil
}

type fakeCommentCli124 struct {
	commentV1.CommentServiceClient
}

func (fakeCommentCli124) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*commentV1.ListCommentResponse, error) {
	return &commentV1.ListCommentResponse{
		Total: 1,
		Items: []*commentV1.Comment{{
			Id:       trans.Ptr(int64(5)),
			AuthorId: trans.Ptr(int64(9)),
			ObjectId: trans.Ptr(int64(1)),
			Content:  trans.Ptr("Great article!"),
			Status:   commentV1.Comment_STATUS_APPROVED.Enum(),
		}},
	}, nil
}

func TestMcpToolsAndHelpers_Phase124(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()
	_ = ln.Close()

	t.Setenv("MCP_ADDR", addr)
	t.Setenv("MCP_TOKEN", "tok-124")

	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	postSvc := service.NewPostService(bctx, fakePostCli124{}, nil, nil)
	socialSvc := service.NewSocialService(bctx, fakeSocialCli124{})
	commentSvc := service.NewCommentService(bctx, fakeCommentCli124{})

	srv := NewMcpServer(bctx, postSvc, socialSvc, commentSvc)
	require.NotNil(t, srv)

	// Pure helpers
	require.Equal(t, 10, clampLimit(mcp.CallToolRequest{}, 10))
	require.Equal(t, 50, clampLimit(mcp.CallToolRequest{Params: mcp.CallToolParams{Arguments: map[string]any{"limit": float64(99)}}}, 10))
	require.Equal(t, "", firstPostTitleMcp(&contentV1.Post{}))
	require.Equal(t, "-", formatDateMcp(nil))
	require.Equal(t, "ab…", truncateRunesMcp("abcdef", 2))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = srv.Start(ctx) }()
	defer func() { _ = srv.Stop(context.Background()) }()
	time.Sleep(200 * time.Millisecond)

	callURL := "http://" + addr + "/mcp"
	postRPC := func(bearer, sessionID string, payload map[string]any) *http.Response {
		raw, mErr := json.Marshal(payload)
		require.NoError(t, mErr)
		req, rErr := http.NewRequest(http.MethodPost, callURL, bytes.NewReader(raw))
		require.NoError(t, rErr)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		if bearer != "" {
			req.Header.Set("Authorization", bearer)
		}
		if sessionID != "" {
			req.Header.Set("Mcp-Session-Id", sessionID)
		}
		resp, hErr := http.DefaultClient.Do(req)
		require.NoError(t, hErr)
		return resp
	}

	initResp := postRPC("Bearer tok-124", "", map[string]any{
		"jsonrpc": "2.0",
		"id":      0,
		"method":  "initialize",
		"params": map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "test", "version": "1.0"},
		},
	})
	sessionID := initResp.Header.Get("Mcp-Session-Id")
	_ = initResp.Body.Close()

	callTool := func(bearer, name string, args map[string]any) {
		resp := postRPC(bearer, sessionID, map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "tools/call",
			"params": map[string]any{
				"name":      name,
				"arguments": args,
			},
		})
		_ = resp.Body.Close()
	}

	// Unauthorized call
	callTool("", "list_recent_posts", map[string]any{})

	// Authorized calls across ALL 7 tools
	callTool("Bearer tok-124", "list_recent_posts", map[string]any{"limit": float64(5)})
	callTool("Bearer tok-124", "get_social_summary", map[string]any{})
	callTool("Bearer tok-124", "list_social_distributions", map[string]any{"status": "STATUS_FAILED", "limit": float64(5)})
	callTool("Bearer tok-124", "publish_distribution", map[string]any{"id": float64(10)})
	callTool("Bearer tok-124", "get_post", map[string]any{"id": float64(1)})
	callTool("Bearer tok-124", "create_draft_post", map[string]any{"title": "T", "content": "Body", "summary": "S"})
	callTool("Bearer tok-124", "list_comments", map[string]any{"status": "STATUS_APPROVED", "limit": float64(5)})
}
