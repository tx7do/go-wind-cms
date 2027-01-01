package service

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	"go-wind-cms/pkg/sseevent"
)

type fakeAuthErrCli137 struct {
	authenticationV1.AuthenticationServiceClient
}

func (fakeAuthErrCli137) GetAccessTokens(context.Context, *authenticationV1.GetAccessTokensRequest, ...grpc.CallOption) (*authenticationV1.GetAccessTokensResponse, error) {
	return nil, errors.New("rpc down")
}

type fakeUsageCli137 struct {
	aiV1.AiUsageLogServiceClient
	err error
}

func (f fakeUsageCli137) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*aiV1.ListAiUsageLogResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &aiV1.ListAiUsageLogResponse{
		Total: 1,
		Items: []*aiV1.AiUsageLog{
			{
				ModelName:        trans.Ptr("gpt-test"),
				PromptTokens:     trans.Ptr(uint32(10)),
				CompletionTokens: trans.Ptr(uint32(5)),
				TotalTokens:      trans.Ptr(uint32(15)),
				DurationMs:       trans.Ptr(uint32(120)),
				CreatedAt:        timestamppb.New(time.Unix(1700000000, 0)),
			},
		},
	}, nil
}

type fakeTokenChecker137 struct {
	valid   bool
	payload *authenticationV1.UserTokenPayload
}

func (f fakeTokenChecker137) IsValidAccessToken(context.Context, string, bool) (bool, *authenticationV1.UserTokenPayload) {
	return f.valid, f.payload
}

func (f fakeTokenChecker137) IsBlockedAccessToken(context.Context, string) bool {
	return false
}

func TestAdminAgentPushAndAiUsageExport_Phase137(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ctx := context.Background()

	// pushAgentRunFrames: nil publisher, happy path, RPC error
	svc := NewAiAgentService(bctx, nil)
	svc.pushAgentRunFrames(ctx, fakeAuthTokensCli133{tokens: []string{"t1"}}, sseevent.AgentRunEvent{UserID: 1, Frame: []byte(`{"ok":true}`)})

	pub := &recordingPub133{}
	svc.RegisterAiAgentRunPublisher(pub)
	svc.pushAgentRunFrames(ctx, fakeAuthTokensCli133{tokens: []string{"t1", "t2"}}, sseevent.AgentRunEvent{UserID: 1, Frame: []byte(`{"ok":true}`)})
	require.Len(t, pub.events, 2)

	svc.pushAgentRunFrames(ctx, fakeAuthErrCli137{}, sseevent.AgentRunEvent{UserID: 1, Frame: []byte(`{}`)})

	// ServeAiUsageExport: unauthorized, success, client error
	expSvc := &AuditExportService{
		log:          bctx.NewLoggerHelper("audit-export/test"),
		tokenChecker: fakeTokenChecker137{valid: true, payload: &authenticationV1.UserTokenPayload{UserId: 1, IsPlatformAdmin: trans.Ptr(true)}},
		usageClient:  fakeUsageCli137{},
	}

	req := httptest.NewRequest(http.MethodGet, "/admin/v1/ai/usage-logs:export?format=csv", nil)
	rec := httptest.NewRecorder()
	require.NoError(t, expSvc.ServeAiUsageExport(rec, req))
	require.Equal(t, http.StatusUnauthorized, rec.Code)

	req = httptest.NewRequest(http.MethodGet, "/admin/v1/ai/usage-logs:export?format=csv", nil)
	req.Header.Set("Authorization", "Bearer tok")
	rec = httptest.NewRecorder()
	require.NoError(t, expSvc.ServeAiUsageExport(rec, req))
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), "gpt-test")
}
