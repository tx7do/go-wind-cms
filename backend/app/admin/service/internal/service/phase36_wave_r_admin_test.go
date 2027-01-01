package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	flowV1 "go-wind-cms/api/gen/go/flow/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	statsV1 "go-wind-cms/api/gen/go/stats/service/v1"
	webhookV1 "go-wind-cms/api/gen/go/webhook/service/v1"
)

type fStatsCli struct{ statsV1.StatsServiceClient }

func (f *fStatsCli) GetDashboardOverview(_ context.Context, _ *statsV1.GetDashboardOverviewRequest, _ ...grpc.CallOption) (*statsV1.GetDashboardOverviewResponse, error) {
	return &statsV1.GetDashboardOverviewResponse{}, nil
}
func (f *fStatsCli) GetContentTrend(_ context.Context, _ *statsV1.GetContentTrendRequest, _ ...grpc.CallOption) (*statsV1.GetContentTrendResponse, error) {
	return &statsV1.GetContentTrendResponse{}, nil
}
func (f *fStatsCli) GetInteractionStats(_ context.Context, _ *statsV1.GetInteractionStatsRequest, _ ...grpc.CallOption) (*statsV1.GetInteractionStatsResponse, error) {
	return &statsV1.GetInteractionStatsResponse{}, nil
}
func (f *fStatsCli) GetLoginActivity(_ context.Context, _ *statsV1.GetLoginActivityRequest, _ ...grpc.CallOption) (*statsV1.GetLoginActivityResponse, error) {
	return &statsV1.GetLoginActivityResponse{}, nil
}
func (f *fStatsCli) GetAiUsageTrend(_ context.Context, _ *statsV1.TrendRequest, _ ...grpc.CallOption) (*statsV1.GetAiUsageTrendResponse, error) {
	return &statsV1.GetAiUsageTrendResponse{}, nil
}
func (f *fStatsCli) GetApiCallTrend(_ context.Context, _ *statsV1.TrendRequest, _ ...grpc.CallOption) (*statsV1.GetApiCallTrendResponse, error) {
	return &statsV1.GetApiCallTrendResponse{}, nil
}
func (f *fStatsCli) GetPostStatusDistribution(_ context.Context, _ *statsV1.GetPostStatusDistributionRequest, _ ...grpc.CallOption) (*statsV1.GetPostStatusDistributionResponse, error) {
	return &statsV1.GetPostStatusDistributionResponse{}, nil
}
func (f *fStatsCli) GetCommentStatusDistribution(_ context.Context, _ *statsV1.GetCommentStatusDistributionRequest, _ ...grpc.CallOption) (*statsV1.GetCommentStatusDistributionResponse, error) {
	return &statsV1.GetCommentStatusDistributionResponse{}, nil
}
func (f *fStatsCli) GetMediaAssetTypeDistribution(_ context.Context, _ *statsV1.GetMediaAssetTypeDistributionRequest, _ ...grpc.CallOption) (*statsV1.GetMediaAssetTypeDistributionResponse, error) {
	return &statsV1.GetMediaAssetTypeDistributionResponse{}, nil
}

type fWebhookCli struct{ webhookV1.WebhookServiceClient }

func (f *fWebhookCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*webhookV1.ListWebhookResponse, error) {
	return &webhookV1.ListWebhookResponse{Total: 1}, nil
}
func (f *fWebhookCli) Get(_ context.Context, _ *webhookV1.GetWebhookRequest, _ ...grpc.CallOption) (*webhookV1.Webhook, error) {
	return &webhookV1.Webhook{Id: trans.Ptr(int64(1))}, nil
}
func (f *fWebhookCli) Create(_ context.Context, _ *webhookV1.CreateWebhookRequest, _ ...grpc.CallOption) (*webhookV1.Webhook, error) {
	return &webhookV1.Webhook{Id: trans.Ptr(int64(1))}, nil
}
func (f *fWebhookCli) Update(_ context.Context, _ *webhookV1.UpdateWebhookRequest, _ ...grpc.CallOption) (*webhookV1.Webhook, error) {
	return &webhookV1.Webhook{Id: trans.Ptr(int64(1))}, nil
}
func (f *fWebhookCli) Delete(_ context.Context, _ *webhookV1.DeleteWebhookRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fWebhookCli) TestPing(_ context.Context, _ *webhookV1.TestWebhookPingRequest, _ ...grpc.CallOption) (*webhookV1.WebhookDelivery, error) {
	return &webhookV1.WebhookDelivery{}, nil
}
func (f *fWebhookCli) ListDeliveries(_ context.Context, _ *webhookV1.ListWebhookDeliveriesRequest, _ ...grpc.CallOption) (*webhookV1.ListWebhookDeliveriesResponse, error) {
	return &webhookV1.ListWebhookDeliveriesResponse{}, nil
}

type fExpCli struct{ contentV1.ExperimentServiceClient }

func (f *fExpCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListExperimentsResponse, error) {
	return &contentV1.ListExperimentsResponse{Total: 1}, nil
}
func (f *fExpCli) Get(_ context.Context, _ *contentV1.GetExperimentRequest, _ ...grpc.CallOption) (*contentV1.Experiment, error) {
	return &contentV1.Experiment{Id: trans.Ptr(int64(1))}, nil
}
func (f *fExpCli) Create(_ context.Context, _ *contentV1.CreateExperimentRequest, _ ...grpc.CallOption) (*contentV1.Experiment, error) {
	return &contentV1.Experiment{Id: trans.Ptr(int64(1))}, nil
}
func (f *fExpCli) Update(_ context.Context, _ *contentV1.UpdateExperimentRequest, _ ...grpc.CallOption) (*contentV1.Experiment, error) {
	return &contentV1.Experiment{Id: trans.Ptr(int64(1))}, nil
}
func (f *fExpCli) Delete(_ context.Context, _ *contentV1.DeleteExperimentRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fExpCli) SetStatus(_ context.Context, _ *contentV1.SetExperimentStatusRequest, _ ...grpc.CallOption) (*contentV1.Experiment, error) {
	return &contentV1.Experiment{Id: trans.Ptr(int64(1))}, nil
}
func (f *fExpCli) GetVariantStats(_ context.Context, _ *contentV1.GetExperimentVariantStatsRequest, _ ...grpc.CallOption) (*contentV1.ExperimentVariantStatsResponse, error) {
	return &contentV1.ExperimentVariantStatsResponse{}, nil
}

type fCompDefCli struct{ contentV1.ContentModelServiceClient }

func (f *fCompDefCli) ListComponentDefinitions(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListComponentDefinitionsResponse, error) {
	return &contentV1.ListComponentDefinitionsResponse{}, nil
}
func (f *fCompDefCli) GetComponentDefinition(_ context.Context, _ *contentV1.GetComponentDefinitionRequest, _ ...grpc.CallOption) (*contentV1.ComponentDefinition, error) {
	return &contentV1.ComponentDefinition{}, nil
}
func (f *fCompDefCli) CreateComponentDefinition(_ context.Context, _ *contentV1.CreateComponentDefinitionRequest, _ ...grpc.CallOption) (*contentV1.ComponentDefinition, error) {
	return &contentV1.ComponentDefinition{}, nil
}
func (f *fCompDefCli) UpdateComponentDefinition(_ context.Context, _ *contentV1.UpdateComponentDefinitionRequest, _ ...grpc.CallOption) (*contentV1.ComponentDefinition, error) {
	return &contentV1.ComponentDefinition{}, nil
}
func (f *fCompDefCli) DeleteComponentDefinition(_ context.Context, _ *contentV1.DeleteComponentDefinitionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fCompDefCli) SaveComponentFieldDefinitions(_ context.Context, _ *contentV1.SaveComponentFieldDefinitionsRequest, _ ...grpc.CallOption) (*contentV1.ListFieldDefinitionsResponse, error) {
	return &contentV1.ListFieldDefinitionsResponse{}, nil
}
func (f *fCompDefCli) ListFieldDefinitions(_ context.Context, _ *contentV1.ListFieldDefinitionsRequest, _ ...grpc.CallOption) (*contentV1.ListFieldDefinitionsResponse, error) {
	return &contentV1.ListFieldDefinitionsResponse{}, nil
}

type fRedirectCli struct{ contentV1.RedirectServiceClient }

func (f *fRedirectCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListRedirectsResponse, error) {
	return &contentV1.ListRedirectsResponse{}, nil
}
func (f *fRedirectCli) Get(_ context.Context, _ *contentV1.GetRedirectRequest, _ ...grpc.CallOption) (*contentV1.Redirect, error) {
	return &contentV1.Redirect{}, nil
}
func (f *fRedirectCli) Create(_ context.Context, _ *contentV1.CreateRedirectRequest, _ ...grpc.CallOption) (*contentV1.Redirect, error) {
	return &contentV1.Redirect{}, nil
}
func (f *fRedirectCli) Update(_ context.Context, _ *contentV1.UpdateRedirectRequest, _ ...grpc.CallOption) (*contentV1.Redirect, error) {
	return &contentV1.Redirect{}, nil
}
func (f *fRedirectCli) Delete(_ context.Context, _ *contentV1.DeleteRedirectRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fFlowCli struct{ flowV1.FlowRuleServiceClient }

func (f *fFlowCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*flowV1.ListFlowRuleResponse, error) {
	return &flowV1.ListFlowRuleResponse{}, nil
}
func (f *fFlowCli) Get(_ context.Context, _ *flowV1.GetFlowRuleRequest, _ ...grpc.CallOption) (*flowV1.FlowRule, error) {
	return &flowV1.FlowRule{}, nil
}
func (f *fFlowCli) Create(_ context.Context, _ *flowV1.CreateFlowRuleRequest, _ ...grpc.CallOption) (*flowV1.FlowRule, error) {
	return &flowV1.FlowRule{}, nil
}
func (f *fFlowCli) Update(_ context.Context, _ *flowV1.UpdateFlowRuleRequest, _ ...grpc.CallOption) (*flowV1.FlowRule, error) {
	return &flowV1.FlowRule{}, nil
}
func (f *fFlowCli) Delete(_ context.Context, _ *flowV1.DeleteFlowRuleRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fNotifyChCli struct{ notifyV1.NotificationChannelServiceClient }

func (f *fNotifyChCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*notifyV1.ListNotificationChannelResponse, error) {
	return &notifyV1.ListNotificationChannelResponse{}, nil
}
func (f *fNotifyChCli) Get(_ context.Context, _ *notifyV1.GetNotificationChannelRequest, _ ...grpc.CallOption) (*notifyV1.NotificationChannel, error) {
	return &notifyV1.NotificationChannel{}, nil
}
func (f *fNotifyChCli) Create(_ context.Context, _ *notifyV1.CreateNotificationChannelRequest, _ ...grpc.CallOption) (*notifyV1.NotificationChannel, error) {
	return &notifyV1.NotificationChannel{}, nil
}
func (f *fNotifyChCli) Update(_ context.Context, _ *notifyV1.UpdateNotificationChannelRequest, _ ...grpc.CallOption) (*notifyV1.NotificationChannel, error) {
	return &notifyV1.NotificationChannel{}, nil
}
func (f *fNotifyChCli) Delete(_ context.Context, _ *notifyV1.DeleteNotificationChannelRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fNotifyChCli) SendTestEmail(_ context.Context, _ *notifyV1.SendTestEmailRequest, _ ...grpc.CallOption) (*notifyV1.SendTestEmailResponse, error) {
	return &notifyV1.SendTestEmailResponse{}, nil
}

type fNotifyRuleCli struct{ notifyV1.NotificationRuleServiceClient }

func (f *fNotifyRuleCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*notifyV1.ListNotificationRuleResponse, error) {
	return &notifyV1.ListNotificationRuleResponse{}, nil
}
func (f *fNotifyRuleCli) Get(_ context.Context, _ *notifyV1.GetNotificationRuleRequest, _ ...grpc.CallOption) (*notifyV1.NotificationRule, error) {
	return &notifyV1.NotificationRule{}, nil
}
func (f *fNotifyRuleCli) Create(_ context.Context, _ *notifyV1.CreateNotificationRuleRequest, _ ...grpc.CallOption) (*notifyV1.NotificationRule, error) {
	return &notifyV1.NotificationRule{}, nil
}
func (f *fNotifyRuleCli) Update(_ context.Context, _ *notifyV1.UpdateNotificationRuleRequest, _ ...grpc.CallOption) (*notifyV1.NotificationRule, error) {
	return &notifyV1.NotificationRule{}, nil
}
func (f *fNotifyRuleCli) Delete(_ context.Context, _ *notifyV1.DeleteNotificationRuleRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fNotifyRuleCli) TestDispatch(_ context.Context, _ *notifyV1.TestDispatchNotificationRequest, _ ...grpc.CallOption) (*notifyV1.TestDispatchNotificationResponse, error) {
	return &notifyV1.TestDispatchNotificationResponse{}, nil
}

func TestAdminWaveR_AllRemainingWrappers(t *testing.T) {
	pCtx := platformAdminCtx(1)
	l := adminTestLogger()

	stSvc := &StatsService{log: l, statsServiceClient: &fStatsCli{}}
	_, err := stSvc.GetDashboardOverview(pCtx, &statsV1.GetDashboardOverviewRequest{})
	require.NoError(t, err)
	_, err = stSvc.GetContentTrend(pCtx, &statsV1.GetContentTrendRequest{})
	require.NoError(t, err)
	_, err = stSvc.GetInteractionStats(pCtx, &statsV1.GetInteractionStatsRequest{})
	require.NoError(t, err)
	_, err = stSvc.GetLoginActivity(pCtx, &statsV1.GetLoginActivityRequest{})
	require.NoError(t, err)
	_, err = stSvc.GetAiUsageTrend(pCtx, &statsV1.TrendRequest{})
	require.NoError(t, err)
	_, err = stSvc.GetApiCallTrend(pCtx, &statsV1.TrendRequest{})
	require.NoError(t, err)
	_, err = stSvc.GetPostStatusDistribution(pCtx, &statsV1.GetPostStatusDistributionRequest{})
	require.NoError(t, err)
	_, err = stSvc.GetCommentStatusDistribution(pCtx, &statsV1.GetCommentStatusDistributionRequest{})
	require.NoError(t, err)
	_, err = stSvc.GetMediaAssetTypeDistribution(pCtx, &statsV1.GetMediaAssetTypeDistributionRequest{})
	require.NoError(t, err)

	whSvc := &WebhookService{log: l, webhookServiceClient: &fWebhookCli{}}
	_, _ = whSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = whSvc.Get(pCtx, &webhookV1.GetWebhookRequest{})
	_, _ = whSvc.Create(pCtx, &webhookV1.CreateWebhookRequest{})
	_, _ = whSvc.Update(pCtx, &webhookV1.UpdateWebhookRequest{})
	_, _ = whSvc.Delete(pCtx, &webhookV1.DeleteWebhookRequest{})
	_, _ = whSvc.TestPing(pCtx, &webhookV1.TestWebhookPingRequest{})
	_, _ = whSvc.ListDeliveries(pCtx, &webhookV1.ListWebhookDeliveriesRequest{})

	expSvc := &ExperimentService{log: l, experimentServiceClient: &fExpCli{}}
	_, _ = expSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = expSvc.Get(pCtx, &contentV1.GetExperimentRequest{})
	_, _ = expSvc.Create(pCtx, &contentV1.CreateExperimentRequest{})
	_, _ = expSvc.Update(pCtx, &contentV1.UpdateExperimentRequest{})
	_, _ = expSvc.Delete(pCtx, &contentV1.DeleteExperimentRequest{})
	_, _ = expSvc.SetStatus(pCtx, &contentV1.SetExperimentStatusRequest{})
	_, _ = expSvc.GetVariantStats(pCtx, &contentV1.GetExperimentVariantStatsRequest{})

	cdSvc := &ComponentDefinitionService{contentModelClient: &fCompDefCli{}}
	_, _ = cdSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = cdSvc.Get(pCtx, &contentV1.GetComponentDefinitionRequest{})
	_, _ = cdSvc.Create(pCtx, &contentV1.CreateComponentDefinitionRequest{})
	_, _ = cdSvc.Update(pCtx, &contentV1.UpdateComponentDefinitionRequest{})
	_, _ = cdSvc.Delete(pCtx, &contentV1.DeleteComponentDefinitionRequest{})
	_, _ = cdSvc.SaveFieldDefinitions(pCtx, &contentV1.SaveComponentFieldDefinitionsRequest{})
	_, _ = cdSvc.ListFieldDefinitions(pCtx, &contentV1.ListFieldDefinitionsRequest{})

	rdSvc := &RedirectService{log: l, redirectServiceClient: &fRedirectCli{}}
	_, _ = rdSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = rdSvc.Get(pCtx, &contentV1.GetRedirectRequest{})
	_, _ = rdSvc.Create(pCtx, &contentV1.CreateRedirectRequest{})
	_, _ = rdSvc.Update(pCtx, &contentV1.UpdateRedirectRequest{})
	_, _ = rdSvc.Delete(pCtx, &contentV1.DeleteRedirectRequest{})

	flSvc := &FlowRuleService{log: l, flowClient: &fFlowCli{}}
	_, _ = flSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = flSvc.Get(pCtx, &flowV1.GetFlowRuleRequest{})
	_, _ = flSvc.Create(pCtx, &flowV1.CreateFlowRuleRequest{})
	_, _ = flSvc.Update(pCtx, &flowV1.UpdateFlowRuleRequest{})
	_, _ = flSvc.Delete(pCtx, &flowV1.DeleteFlowRuleRequest{})

	ncSvc := &NotificationChannelService{log: l, channelCli: &fNotifyChCli{}}
	_, _ = ncSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = ncSvc.Get(pCtx, &notifyV1.GetNotificationChannelRequest{})
	_, _ = ncSvc.Create(pCtx, &notifyV1.CreateNotificationChannelRequest{})
	_, _ = ncSvc.Update(pCtx, &notifyV1.UpdateNotificationChannelRequest{})
	_, _ = ncSvc.Delete(pCtx, &notifyV1.DeleteNotificationChannelRequest{})
	_, _ = ncSvc.SendTestEmail(pCtx, &notifyV1.SendTestEmailRequest{})

	nrSvc := &NotificationRuleService{log: l, ruleCli: &fNotifyRuleCli{}}
	_, _ = nrSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = nrSvc.Get(pCtx, &notifyV1.GetNotificationRuleRequest{})
	_, _ = nrSvc.Create(pCtx, &notifyV1.CreateNotificationRuleRequest{})
	_, _ = nrSvc.Update(pCtx, &notifyV1.UpdateNotificationRuleRequest{})
	_, _ = nrSvc.Delete(pCtx, &notifyV1.DeleteNotificationRuleRequest{})
	_, _ = nrSvc.TestDispatch(pCtx, &notifyV1.TestDispatchNotificationRequest{})
}
