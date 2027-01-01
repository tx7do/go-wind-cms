package service

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	onlineSessionV1 "go-wind-cms/api/gen/go/online_session/service/v1"
	translatorV1 "go-wind-cms/api/gen/go/translator/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

type fakeTranslator115 struct {
	err error
}

func (f *fakeTranslator115) Translate(content, _, _ string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return "TR:" + content, nil
}

type fakeAiUsageCli115 struct {
	aiV1.AiUsageLogServiceClient
}

func (fakeAiUsageCli115) GetUsageSummary(context.Context, *emptypb.Empty, ...grpc.CallOption) (*aiV1.UsageSummaryResponse, error) {
	return &aiV1.UsageSummaryResponse{}, nil
}

type fakeNotifChannelCli115 struct {
	notifyV1.NotificationChannelServiceClient
}

func (fakeNotifChannelCli115) ListChannelSchemas(context.Context, *emptypb.Empty, ...grpc.CallOption) (*notifyV1.ListChannelSchemasResponse, error) {
	return &notifyV1.ListChannelSchemasResponse{}, nil
}

type fakeNotifCli115 struct {
	notifyV1.NotificationServiceClient
}

func (fakeNotifCli115) ListDelivery(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*notifyV1.ListNotificationDeliveryResponse, error) {
	return &notifyV1.ListNotificationDeliveryResponse{}, nil
}
func (fakeNotifCli115) GetDelivery(context.Context, *notifyV1.GetNotificationDeliveryRequest, ...grpc.CallOption) (*notifyV1.NotificationDelivery, error) {
	return &notifyV1.NotificationDelivery{}, nil
}

type fakeOnlineSessionCli115 struct {
	onlineSessionV1.OnlineSessionServiceClient
}

func (fakeOnlineSessionCli115) List(context.Context, *onlineSessionV1.ListOnlineSessionRequest, ...grpc.CallOption) (*onlineSessionV1.ListOnlineSessionResponse, error) {
	return &onlineSessionV1.ListOnlineSessionResponse{}, nil
}
func (fakeOnlineSessionCli115) ForceLogout(context.Context, *onlineSessionV1.ForceLogoutSessionRequest, ...grpc.CallOption) (*onlineSessionV1.ForceLogoutSessionResponse, error) {
	return &onlineSessionV1.ForceLogoutSessionResponse{}, nil
}

type fakeReviewLogCli115 struct {
	contentV1.ReviewLogServiceClient
}

func (fakeReviewLogCli115) List(context.Context, *contentV1.ListReviewLogsRequest, ...grpc.CallOption) (*contentV1.ListReviewLogsResponse, error) {
	return &contentV1.ListReviewLogsResponse{}, nil
}

func TestAdminZeroServices_Phase115(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ctx := context.Background()

	// TranslatorService
	trText := "See `code` and https://example.com"
	trSvc := NewTranslatorService(bctx, &fakeTranslator115{})
	trResp, err := trSvc.Translate(ctx, &translatorV1.TranslateRequest{Content: &trText})
	require.NoError(t, err)
	require.Contains(t, trResp.GetTranslatedContent(), "https://example.com")

	trErrSvc := NewTranslatorService(bctx, &fakeTranslator115{err: errors.New("boom")})
	_, err = trErrSvc.Translate(ctx, &translatorV1.TranslateRequest{Content: &trText})
	require.Error(t, err)

	// AiUsageLogService
	usageSvc := NewAiUsageLogService(bctx, fakeAiUsageCli115{})
	_, err = usageSvc.GetUsageSummary(ctx, &emptypb.Empty{})
	require.Error(t, err)
	authCtx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{UserId: 1})
	_, err = usageSvc.GetUsageSummary(authCtx, &emptypb.Empty{})
	require.NoError(t, err)

	// NotificationChannelService
	chSvc := NewNotificationChannelService(bctx, fakeNotifChannelCli115{})
	_, err = chSvc.ListChannelSchemas(ctx, &emptypb.Empty{})
	require.NoError(t, err)

	// NotificationService
	nSvc := NewNotificationService(bctx, fakeNotifCli115{})
	_, err = nSvc.ListDelivery(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = nSvc.GetDelivery(ctx, &notifyV1.GetNotificationDeliveryRequest{})
	require.NoError(t, err)

	// OnlineSessionService
	osSvc := NewOnlineSessionService(bctx, fakeOnlineSessionCli115{})
	_, err = osSvc.ListOnlineSession(ctx, &onlineSessionV1.ListOnlineSessionRequest{})
	require.NoError(t, err)
	_, err = osSvc.ForceLogoutSession(ctx, &onlineSessionV1.ForceLogoutSessionRequest{})
	require.NoError(t, err)

	// ReviewLogService
	rlSvc := NewReviewLogService(bctx, fakeReviewLogCli115{})
	_, err = rlSvc.List(ctx, &contentV1.ListReviewLogsRequest{})
	require.NoError(t, err)
}
