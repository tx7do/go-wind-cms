package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	khttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-transport/transport/sse"
	"google.golang.org/grpc"

	accesskeyV1 "go-wind-cms/api/gen/go/access_key/service/v1"
	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
)

type fakeAccessKeyClient struct {
	accesskeyV1.AccessKeyServiceClient
	lastReq *accesskeyV1.IssueTokenRequest
}

func (f *fakeAccessKeyClient) IssueToken(_ context.Context, req *accesskeyV1.IssueTokenRequest, _ ...grpc.CallOption) (*accesskeyV1.IssueTokenResponse, error) {
	f.lastReq = req
	return &accesskeyV1.IssueTokenResponse{AccessToken: "tok"}, nil
}

type fakeAdminAuthLoginClient struct {
	authenticationV1.AuthenticationServiceClient
	lastLoginReq *authenticationV1.LoginRequest
}

func (f *fakeAdminAuthLoginClient) Login(_ context.Context, req *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	f.lastLoginReq = req
	return &authenticationV1.LoginResponse{AccessToken: "jwt"}, nil
}

func TestAdminLoginOverwritesSpoofedClientIP(t *testing.T) {
	cli := &fakeAdminAuthLoginClient{}
	svc := &AuthenticationService{
		log:                         log.NewHelper(log.NewStdLogger(io.Discard)),
		authenticationServiceClient: cli,
	}

	srv := khttp.NewServer()
	var capturedIP string
	srv.Route("/").POST("/login", func(c khttp.Context) error {
		req := &authenticationV1.LoginRequest{
			GrantType: authenticationV1.GrantType_password,
			ClientIp:  trans.Ptr("10.0.0.1"), // attacker-supplied spoofed IP
		}
		if _, err := svc.Login(c, req); err != nil {
			return err
		}
		capturedIP = cli.lastLoginReq.GetClientIp()
		return c.String(http.StatusOK, "ok")
	})
	httpReq := httptest.NewRequest(http.MethodPost, "/login", nil)
	httpReq.RemoteAddr = "198.51.100.23:54321"
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httpReq)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	if capturedIP != "198.51.100.23" {
		t.Fatalf("spoofed clientIp must be overwritten by real remote IP 198.51.100.23, got %q", capturedIP)
	}
}

type fakeAiChatPublisher struct {
	events []sse.StreamID
}

func (f *fakeAiChatPublisher) Publish(_ context.Context, streamId sse.StreamID, _ *sse.Event) {
	f.events = append(f.events, streamId)
}

func TestAdminAccessKeyIssueTokenOverwritesSpoofedClientIP(t *testing.T) {
	cli := &fakeAccessKeyClient{}
	svc := &AccessKeyService{
		log:          log.NewHelper(log.NewStdLogger(io.Discard)),
		accessKeyCli: cli,
	}

	srv := khttp.NewServer()
	var capturedIP string
	srv.Route("/").POST("/tok", func(c khttp.Context) error {
		req := &accesskeyV1.IssueTokenRequest{
			AccessKey: "ak_test",
			Secret:    "sk_test",
			ClientIp:  trans.Ptr("9.9.9.9"), // attacker-supplied spoofed IP
		}
		if _, err := svc.IssueToken(c, req); err != nil {
			return err
		}
		capturedIP = cli.lastReq.GetClientIp()
		return c.String(http.StatusOK, "ok")
	})
	httpReq := httptest.NewRequest(http.MethodPost, "/tok", nil)
	httpReq.RemoteAddr = "203.0.113.9:12345"
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httpReq)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", rec.Code, rec.Body.String())
	}
	if capturedIP != "203.0.113.9" {
		t.Fatalf("spoofed clientIp must be overwritten by real remote IP 203.0.113.9, got %q", capturedIP)
	}
}

func TestAdminPortalFillRouteItemFiltersDisabledAndButtons(t *testing.T) {
	svc := &AdminPortalService{}
	on := permissionV1.Menu_ON
	off := permissionV1.Menu_OFF
	btn := permissionV1.Menu_BUTTON
	menu := permissionV1.Menu_MENU

	routes := svc.fillRouteItem([]*permissionV1.Menu{
		{
			Name:   trans.Ptr("visible"),
			Path:   trans.Ptr("/v"),
			Status: &on,
			Type:   &menu,
			Children: []*permissionV1.Menu{
				{Name: trans.Ptr("btn"), Status: &on, Type: &btn},
				{Name: trans.Ptr("off"), Status: &off, Type: &menu},
				{Name: trans.Ptr("child"), Path: trans.Ptr("/v/c"), Status: &on, Type: &menu},
			},
		},
		{Name: trans.Ptr("disabled"), Path: trans.Ptr("/d"), Status: &off, Type: &menu},
	})

	if len(routes) != 1 || routes[0].GetName() != "visible" {
		t.Fatalf("expected 1 visible root route, got %+v", routes)
	}
	if len(routes[0].Children) != 1 || routes[0].Children[0].GetName() != "child" {
		t.Fatalf("expected 1 visible child route, got %+v", routes[0].Children)
	}
}

func TestAdminAiChatNilGuardAndPublishToUserStreams(t *testing.T) {
	svc := &AiChatService{
		log:             log.NewHelper(log.NewStdLogger(io.Discard)),
		aiChatPublisher: noopAiChatPublisher{},
	}
	if _, err := svc.Chat(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil ChatRequest")
	}

	pub := &fakeAiChatPublisher{}
	svc.RegisterAiChatPublisher(nil) // nil must not replace existing publisher
	svc.RegisterAiChatPublisher(pub)

	svc.publishToUserStreams(context.Background(), pub, nil, sseEventAIChatChunk, &aiV1.ChatStreamFrame{})
	if len(pub.events) != 0 {
		t.Fatalf("nil streamIds should publish 0 events, got %d", len(pub.events))
	}

	svc.publishToUserStreams(
		context.Background(),
		pub,
		&authenticationV1.GetAccessTokensResponse{AccessTokens: []string{"t1", "t2"}},
		sseEventAIChatChunk,
		&aiV1.ChatStreamFrame{},
	)
	if len(pub.events) != 2 || pub.events[0] != "t1" || pub.events[1] != "t2" {
		t.Fatalf("expected events sent to t1 and t2, got %v", pub.events)
	}
}
