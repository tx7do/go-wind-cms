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
