package service

import (
	"context"
	"io"
	"testing"

	kerrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"

	adminV1 "go-wind-cms/api/gen/go/admin/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	onlineSessionV1 "go-wind-cms/api/gen/go/online_session/service/v1"
)

type fakePostPreviewClient struct {
	contentV1.PostServiceClient
	allowedID int64
	called    bool
}

func (f *fakePostPreviewClient) Get(_ context.Context, req *contentV1.GetPostRequest, _ ...grpc.CallOption) (*contentV1.Post, error) {
	f.called = true
	if req.GetId() != f.allowedID {
		return nil, kerrors.NotFound("POST", "post not found")
	}
	return &contentV1.Post{Id: trans.Ptr(req.GetId())}, nil
}

type fakePagePreviewClient struct {
	contentV1.PageServiceClient
	allowedID int64
	called    bool
}

func (f *fakePagePreviewClient) Get(_ context.Context, req *contentV1.GetPageRequest, _ ...grpc.CallOption) (*contentV1.Page, error) {
	f.called = true
	if req.GetId() != f.allowedID {
		return nil, kerrors.NotFound("PAGE", "page not found")
	}
	return &contentV1.Page{Id: trans.Ptr(req.GetId())}, nil
}

type fakeOnlineSessionClient struct {
	onlineSessionV1.OnlineSessionServiceClient
	lastListMyUserID int64
	lastListMyJti    string
}

func (f *fakeOnlineSessionClient) ListMy(_ context.Context, req *onlineSessionV1.ListMyOnlineSessionRequest, _ ...grpc.CallOption) (*onlineSessionV1.ListOnlineSessionResponse, error) {
	f.lastListMyUserID = req.GetUserId()
	f.lastListMyJti = req.GetCurrentJti()
	return &onlineSessionV1.ListOnlineSessionResponse{}, nil
}

func TestPreviewServiceEnforcesTenantOwnershipBeforeMint(t *testing.T) {
	t.Setenv("ENCRYPTION_KEY", "test-preview-signing-key-32bytes")
	discardLog := log.NewHelper(log.NewStdLogger(io.Discard))

	postCli := &fakePostPreviewClient{allowedID: 101}
	pageCli := &fakePagePreviewClient{allowedID: 202}
	svc := &PreviewService{
		log:               discardLog,
		postServiceClient: postCli,
		pageServiceClient: pageCli,
	}

	// Cross-tenant / inaccessible draft post must fail before minting token.
	if _, err := svc.CreatePostPreviewToken(context.Background(), &adminV1.CreatePostPreviewTokenRequest{Id: 999}); !kerrors.IsNotFound(err) {
		t.Fatalf("expected 404 for inaccessible post, got %v", err)
	}
	if !postCli.called {
		t.Fatal("expected postServiceClient.Get to be called")
	}

	// Owned post succeeds and returns non-empty token.
	tok, err := svc.CreatePostPreviewToken(context.Background(), &adminV1.CreatePostPreviewTokenRequest{Id: 101})
	if err != nil || tok.GetToken() == "" {
		t.Fatalf("expected valid post preview token, got tok=%v err=%v", tok, err)
	}

	// Cross-tenant / inaccessible draft page must fail before minting token.
	if _, err := svc.CreatePagePreviewToken(context.Background(), &adminV1.CreatePagePreviewTokenRequest{Id: 888}); !kerrors.IsNotFound(err) {
		t.Fatalf("expected 404 for inaccessible page, got %v", err)
	}
	if !pageCli.called {
		t.Fatal("expected pageServiceClient.Get to be called")
	}

	// Owned page succeeds and returns non-empty token.
	ptok, err := svc.CreatePagePreviewToken(context.Background(), &adminV1.CreatePagePreviewTokenRequest{Id: 202})
	if err != nil || ptok.GetToken() == "" {
		t.Fatalf("expected valid page preview token, got tok=%v err=%v", ptok, err)
	}
}

func TestOnlineSessionServiceNilRequestGuards(t *testing.T) {
	cli := &fakeOnlineSessionClient{}
	svc := &OnlineSessionService{
		log:              log.NewHelper(log.NewStdLogger(io.Discard)),
		onlineSessionCli: cli,
	}
	ctx := tenantOperatorCtx(55, 7)

	if _, err := svc.ListMyOnlineSession(ctx, nil); err != nil {
		t.Fatalf("ListMyOnlineSession(nil) unexpected error: %v", err)
	}
	if cli.lastListMyUserID != 55 {
		t.Fatalf("expected injected userId=55, got %d", cli.lastListMyUserID)
	}

	if _, err := svc.RevokeMyOnlineSession(ctx, nil); err == nil {
		t.Fatal("RevokeMyOnlineSession(nil) expected 400 error, got nil")
	}
}
