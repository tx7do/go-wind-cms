package collab

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	kerrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/pkg/metadata"
)

type fakeCollabAuthClient struct {
	authenticationV1.AuthenticationServiceClient
	valid   bool
	blocked bool
	payload *authenticationV1.UserTokenPayload
}

func (f *fakeCollabAuthClient) ValidateToken(_ context.Context, _ *authenticationV1.ValidateTokenRequest, _ ...grpc.CallOption) (*authenticationV1.ValidateTokenResponse, error) {
	return &authenticationV1.ValidateTokenResponse{
		IsValid:   f.valid,
		IsBlocked: f.blocked,
		Payload:   f.payload,
	}, nil
}

type fakeCollabPostClient struct {
	contentV1.PostServiceClient
	allowedID      int64
	lastTenantID   int64
	sawOperatorCtx bool
}

func (f *fakeCollabPostClient) Get(ctx context.Context, req *contentV1.GetPostRequest, _ ...grpc.CallOption) (*contentV1.Post, error) {
	if op, err := metadata.FromServerContext(ctx); err == nil && op != nil {
		f.sawOperatorCtx = true
		f.lastTenantID = op.GetTenantId()
	}
	if req.GetId() != f.allowedID {
		return nil, kerrors.NotFound("POST", "post not found")
	}
	return &contentV1.Post{Id: trans.Ptr(req.GetId())}, nil
}

type fakeCollabPageClient struct {
	contentV1.PageServiceClient
	allowedID      int64
	lastTenantID   int64
	sawOperatorCtx bool
}

func (f *fakeCollabPageClient) Get(ctx context.Context, req *contentV1.GetPageRequest, _ ...grpc.CallOption) (*contentV1.Page, error) {
	if op, err := metadata.FromServerContext(ctx); err == nil && op != nil {
		f.sawOperatorCtx = true
		f.lastTenantID = op.GetTenantId()
	}
	if req.GetId() != f.allowedID {
		return nil, kerrors.NotFound("PAGE", "page not found")
	}
	return &contentV1.Page{Id: trans.Ptr(req.GetId())}, nil
}

func TestCollabAuthenticateEnforcesTenantRoomAccess(t *testing.T) {
	postCli := &fakeCollabPostClient{allowedID: 101}
	authCli := &fakeCollabAuthClient{
		valid: true,
		payload: &authenticationV1.UserTokenPayload{
			UserId:   42,
			TenantId: trans.Ptr(int64(7)),
		},
	}
	svc := &Service{
		authClient: authCli,
		postClient: postCli,
		log:        log.NewHelper(log.NewStdLogger(io.Discard)),
	}

	// Missing token rejected.
	reqNoTok := httptest.NewRequest(http.MethodGet, "/post:101:zh-CN", nil)
	if svc.authenticate(reqNoTok) {
		t.Fatal("expected missing token to be rejected")
	}

	// Malformed room rejected.
	reqBadRoom := httptest.NewRequest(http.MethodGet, "/invalid-room?token=ok", nil)
	if svc.authenticate(reqBadRoom) {
		t.Fatal("expected invalid room name to be rejected")
	}

	// Cross-tenant / inaccessible post room rejected.
	reqOther := httptest.NewRequest(http.MethodGet, "/post:999:zh-CN?token=ok", nil)
	if svc.authenticate(reqOther) {
		t.Fatal("expected inaccessible post room to be rejected")
	}
	if !postCli.sawOperatorCtx || postCli.lastTenantID != 7 {
		t.Fatalf("expected operator metadata tenantId=7, got saw=%v tid=%d", postCli.sawOperatorCtx, postCli.lastTenantID)
	}

	// Accessible post room allowed.
	reqOwn := httptest.NewRequest(http.MethodGet, "/post:101:zh-CN?token=ok", nil)
	if !svc.authenticate(reqOwn) {
		t.Fatal("expected owned post room to be allowed")
	}
}

func TestCollabAuthenticateEnforcesTenantPageRoomAccess(t *testing.T) {
	pageCli := &fakeCollabPageClient{allowedID: 201}
	authCli := &fakeCollabAuthClient{
		valid: true,
		payload: &authenticationV1.UserTokenPayload{
			UserId:   42,
			TenantId: trans.Ptr(int64(7)),
		},
	}
	svc := &Service{
		authClient: authCli,
		pageClient: pageCli,
		log:        log.NewHelper(log.NewStdLogger(io.Discard)),
	}

	// Cross-tenant / inaccessible page room rejected.
	reqOther := httptest.NewRequest(http.MethodGet, "/page:999:zh-CN?token=ok", nil)
	if svc.authenticate(reqOther) {
		t.Fatal("expected inaccessible page room to be rejected")
	}
	if !pageCli.sawOperatorCtx || pageCli.lastTenantID != 7 {
		t.Fatalf("expected operator metadata tenantId=7, got saw=%v tid=%d", pageCli.sawOperatorCtx, pageCli.lastTenantID)
	}

	// Accessible page room allowed.
	reqOwn := httptest.NewRequest(http.MethodGet, "/page:201:zh-CN?token=ok", nil)
	if !svc.authenticate(reqOwn) {
		t.Fatal("expected owned page room to be allowed")
	}
}

func TestCollabAuthenticateRejectsUnknownRoomTypesAndMissingPayload(t *testing.T) {
	authCli := &fakeCollabAuthClient{
		valid: true,
		payload: &authenticationV1.UserTokenPayload{
			UserId:   42,
			TenantId: trans.Ptr(int64(7)),
		},
	}
	svc := &Service{
		authClient: authCli,
		log:        log.NewHelper(log.NewStdLogger(io.Discard)),
	}

	// Unknown room type rejected even though the token is valid.
	for _, room := range []string{"/foo:1:zh-CN", "/template:3:zh-CN", "/postx:5:zh-CN"} {
		req := httptest.NewRequest(http.MethodGet, room+"?token=ok", nil)
		if svc.authenticate(req) {
			t.Fatalf("expected unknown room %q to be rejected", room)
		}
	}

	// Valid token without payload: fail-closed (no tenant view can be derived).
	svcNilPayload := &Service{
		authClient: &fakeCollabAuthClient{valid: true},
		postClient: &fakeCollabPostClient{allowedID: 101},
		pageClient: &fakeCollabPageClient{allowedID: 201},
		log:        log.NewHelper(log.NewStdLogger(io.Discard)),
	}
	for _, room := range []string{"/post:101:zh-CN", "/page:201:zh-CN"} {
		req := httptest.NewRequest(http.MethodGet, room+"?token=ok", nil)
		if svcNilPayload.authenticate(req) {
			t.Fatalf("expected %q with nil payload to be rejected", room)
		}
	}
}
