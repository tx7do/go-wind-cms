package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
	monitorAlertV1 "go-wind-cms/api/gen/go/monitor_alert/service/v1"
	redisCacheV1 "go-wind-cms/api/gen/go/redis_cache/service/v1"
	serverMonitorV1 "go-wind-cms/api/gen/go/server_monitor/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

type fakeAiKBCli68 struct{ aiV1.AiKnowledgeBaseServiceClient }

func (f *fakeAiKBCli68) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*aiV1.ListAiKnowledgeBaseResponse, error) {
	return &aiV1.ListAiKnowledgeBaseResponse{}, nil
}
func (f *fakeAiKBCli68) Get(context.Context, *aiV1.GetAiKnowledgeBaseRequest, ...grpc.CallOption) (*aiV1.AiKnowledgeBase, error) {
	return &aiV1.AiKnowledgeBase{}, nil
}
func (f *fakeAiKBCli68) Create(context.Context, *aiV1.CreateAiKnowledgeBaseRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeAiKBCli68) Update(context.Context, *aiV1.UpdateAiKnowledgeBaseRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeAiKBCli68) Delete(context.Context, *aiV1.DeleteAiKnowledgeBaseRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeAiKBCli68) UploadDoc(context.Context, *aiV1.UploadAiDocRequest, ...grpc.CallOption) (*aiV1.UploadAiDocResponse, error) {
	return &aiV1.UploadAiDocResponse{}, nil
}
func (f *fakeAiKBCli68) UploadDocFile(context.Context, *aiV1.UploadAiDocFileRequest, ...grpc.CallOption) (*aiV1.UploadAiDocResponse, error) {
	return &aiV1.UploadAiDocResponse{}, nil
}
func (f *fakeAiKBCli68) ListDocs(context.Context, *aiV1.ListAiDocsRequest, ...grpc.CallOption) (*aiV1.ListAiDocsResponse, error) {
	return &aiV1.ListAiDocsResponse{}, nil
}
func (f *fakeAiKBCli68) DeleteDoc(context.Context, *aiV1.DeleteAiDocRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeAiKBCli68) Search(context.Context, *aiV1.SearchAiKnowledgeRequest, ...grpc.CallOption) (*aiV1.SearchAiKnowledgeResponse, error) {
	return &aiV1.SearchAiKnowledgeResponse{}, nil
}
func (f *fakeAiKBCli68) ReindexDocs(context.Context, *aiV1.ReindexDocsRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakeAiProviderCli68 struct{ aiV1.AiProviderServiceClient }

func (f *fakeAiProviderCli68) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*aiV1.ListAiProviderResponse, error) {
	return &aiV1.ListAiProviderResponse{Items: []*aiV1.AiProvider{{ApiKey: trans.Ptr("sk-1234567890abcdef")}}}, nil
}
func (f *fakeAiProviderCli68) Get(context.Context, *aiV1.GetAiProviderRequest, ...grpc.CallOption) (*aiV1.AiProvider, error) {
	return &aiV1.AiProvider{ApiKey: trans.Ptr("sk-1234567890abcdef")}, nil
}
func (f *fakeAiProviderCli68) Create(context.Context, *aiV1.CreateAiProviderRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeAiProviderCli68) Update(context.Context, *aiV1.UpdateAiProviderRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeAiProviderCli68) Delete(context.Context, *aiV1.DeleteAiProviderRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakeMediaAssetCli68 struct{ mediaV1.MediaAssetServiceClient }

func (f *fakeMediaAssetCli68) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*mediaV1.ListMediaAssetResponse, error) {
	return &mediaV1.ListMediaAssetResponse{}, nil
}
func (f *fakeMediaAssetCli68) Get(context.Context, *mediaV1.GetMediaAssetRequest, ...grpc.CallOption) (*mediaV1.MediaAsset, error) {
	return &mediaV1.MediaAsset{}, nil
}
func (f *fakeMediaAssetCli68) FindByHash(context.Context, *mediaV1.FindMediaAssetByHashRequest, ...grpc.CallOption) (*mediaV1.FindMediaAssetByHashResponse, error) {
	return &mediaV1.FindMediaAssetByHashResponse{}, nil
}
func (f *fakeMediaAssetCli68) ListDuplicatedMediaAssets(context.Context, *mediaV1.ListDuplicatedMediaAssetsRequest, ...grpc.CallOption) (*mediaV1.ListDuplicatedMediaAssetsResponse, error) {
	return &mediaV1.ListDuplicatedMediaAssetsResponse{}, nil
}
func (f *fakeMediaAssetCli68) ListMediaAssetReferences(context.Context, *mediaV1.ListMediaAssetReferencesRequest, ...grpc.CallOption) (*mediaV1.ListMediaAssetReferencesResponse, error) {
	return &mediaV1.ListMediaAssetReferencesResponse{}, nil
}
func (f *fakeMediaAssetCli68) Create(context.Context, *mediaV1.CreateMediaAssetRequest, ...grpc.CallOption) (*mediaV1.MediaAsset, error) {
	return &mediaV1.MediaAsset{}, nil
}
func (f *fakeMediaAssetCli68) Update(context.Context, *mediaV1.UpdateMediaAssetRequest, ...grpc.CallOption) (*mediaV1.MediaAsset, error) {
	return &mediaV1.MediaAsset{}, nil
}
func (f *fakeMediaAssetCli68) Delete(context.Context, *mediaV1.DeleteMediaAssetRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakeMonitorAlertCli68 struct{ monitorAlertV1.MonitorAlertServiceClient }

func (f *fakeMonitorAlertCli68) ListMonitorAlertRule(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*monitorAlertV1.ListMonitorAlertRuleResponse, error) {
	return &monitorAlertV1.ListMonitorAlertRuleResponse{}, nil
}
func (f *fakeMonitorAlertCli68) GetMonitorAlertRule(context.Context, *monitorAlertV1.GetMonitorAlertRuleRequest, ...grpc.CallOption) (*monitorAlertV1.MonitorAlertRule, error) {
	return &monitorAlertV1.MonitorAlertRule{}, nil
}
func (f *fakeMonitorAlertCli68) CreateMonitorAlertRule(context.Context, *monitorAlertV1.CreateMonitorAlertRuleRequest, ...grpc.CallOption) (*monitorAlertV1.MonitorAlertRule, error) {
	return &monitorAlertV1.MonitorAlertRule{}, nil
}
func (f *fakeMonitorAlertCli68) UpdateMonitorAlertRule(context.Context, *monitorAlertV1.UpdateMonitorAlertRuleRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeMonitorAlertCli68) DeleteMonitorAlertRule(context.Context, *monitorAlertV1.DeleteMonitorAlertRuleRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeMonitorAlertCli68) EvaluateMonitorAlerts(context.Context, *monitorAlertV1.EvaluateMonitorAlertsRequest, ...grpc.CallOption) (*monitorAlertV1.EvaluateMonitorAlertsResponse, error) {
	return &monitorAlertV1.EvaluateMonitorAlertsResponse{}, nil
}

type fakeServerMonCli68 struct{ serverMonitorV1.ServerMonitorServiceClient }

func (f *fakeServerMonCli68) Get(context.Context, *serverMonitorV1.GetServerMonitorRequest, ...grpc.CallOption) (*serverMonitorV1.ServerMonitorInfo, error) {
	return &serverMonitorV1.ServerMonitorInfo{}, nil
}

type fakeRedisMonCli68 struct{ redisCacheV1.RedisCacheMonitorServiceClient }

func (f *fakeRedisMonCli68) Get(context.Context, *redisCacheV1.GetRedisCacheMonitorRequest, ...grpc.CallOption) (*redisCacheV1.RedisCacheMonitorInfo, error) {
	return &redisCacheV1.RedisCacheMonitorInfo{}, nil
}

type fakeEditLockCli68 struct{ contentV1.EditLockServiceClient }

func (f *fakeEditLockCli68) Acquire(context.Context, *contentV1.AcquireEditLockRequest, ...grpc.CallOption) (*contentV1.EditLock, error) {
	return &contentV1.EditLock{}, nil
}
func (f *fakeEditLockCli68) Release(context.Context, *contentV1.ReleaseEditLockRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestAdminBFFSweep2_Phase68(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)
	platCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          1,
		TenantId:        trans.Ptr(int64(0)),
		IsPlatformAdmin: trans.Ptr(true),
		Roles:           []string{"super:admin"},
	})

	// 1. AiKnowledgeService
	kbSvc := NewAiKnowledgeService(bctx, &fakeAiKBCli68{})
	_, err := kbSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = kbSvc.Get(platCtx, &aiV1.GetAiKnowledgeBaseRequest{})
	require.NoError(t, err)
	_, err = kbSvc.Create(platCtx, &aiV1.CreateAiKnowledgeBaseRequest{})
	require.NoError(t, err)
	_, err = kbSvc.Update(platCtx, &aiV1.UpdateAiKnowledgeBaseRequest{})
	require.NoError(t, err)
	_, err = kbSvc.Delete(platCtx, &aiV1.DeleteAiKnowledgeBaseRequest{})
	require.NoError(t, err)
	_, err = kbSvc.UploadDoc(platCtx, &aiV1.UploadAiDocRequest{})
	require.NoError(t, err)
	_, err = kbSvc.UploadDocFile(platCtx, &aiV1.UploadAiDocFileRequest{})
	require.NoError(t, err)
	_, err = kbSvc.ListDocs(platCtx, &aiV1.ListAiDocsRequest{})
	require.NoError(t, err)
	_, err = kbSvc.DeleteDoc(platCtx, &aiV1.DeleteAiDocRequest{})
	require.NoError(t, err)
	_, err = kbSvc.Search(platCtx, &aiV1.SearchAiKnowledgeRequest{})
	require.NoError(t, err)
	_, err = kbSvc.ReindexDocs(platCtx, &aiV1.ReindexDocsRequest{})
	require.NoError(t, err)

	// 2. AiProviderService
	require.Equal(t, "***", maskApiKey("abc"))
	require.Contains(t, maskApiKey("sk-1234567890abcdef"), "***")
	provSvc := NewAiProviderService(bctx, &fakeAiProviderCli68{})
	_, err = provSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	gotP, err := provSvc.Get(platCtx, &aiV1.GetAiProviderRequest{})
	require.NoError(t, err)
	require.NotNil(t, gotP)
	_, err = provSvc.Create(platCtx, &aiV1.CreateAiProviderRequest{Data: &aiV1.AiProvider{ApiKey: trans.Ptr("sk-1234567890abcdef")}})
	require.NoError(t, err)
	_, err = provSvc.Update(platCtx, &aiV1.UpdateAiProviderRequest{Id: 1, Data: &aiV1.AiProvider{ApiKey: trans.Ptr("sk-1234567890abcdef")}})
	require.NoError(t, err)
	_, err = provSvc.Delete(platCtx, &aiV1.DeleteAiProviderRequest{})
	require.NoError(t, err)

	// 3. MediaAssetService
	maSvc := NewMediaAssetService(bctx, &fakeMediaAssetCli68{})
	_, err = maSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = maSvc.Get(platCtx, &mediaV1.GetMediaAssetRequest{})
	require.NoError(t, err)
	_, err = maSvc.FindByHash(platCtx, &mediaV1.FindMediaAssetByHashRequest{})
	require.NoError(t, err)
	_, err = maSvc.ListDuplicatedMediaAssets(platCtx, &mediaV1.ListDuplicatedMediaAssetsRequest{})
	require.NoError(t, err)
	_, err = maSvc.ListMediaAssetReferences(platCtx, &mediaV1.ListMediaAssetReferencesRequest{})
	require.NoError(t, err)
	_, err = maSvc.Create(platCtx, &mediaV1.CreateMediaAssetRequest{Data: &mediaV1.MediaAsset{}})
	require.NoError(t, err)
	_, err = maSvc.Update(platCtx, &mediaV1.UpdateMediaAssetRequest{Id: 1, Data: &mediaV1.MediaAsset{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}}})
	require.NoError(t, err)
	_, err = maSvc.Delete(platCtx, &mediaV1.DeleteMediaAssetRequest{})
	require.NoError(t, err)

	// 4. MonitorAlertService & Dashboards
	maAlertSvc := NewMonitorAlertService(bctx, &fakeMonitorAlertCli68{})
	_, err = maAlertSvc.ListMonitorAlertRule(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = maAlertSvc.GetMonitorAlertRule(platCtx, &monitorAlertV1.GetMonitorAlertRuleRequest{})
	require.NoError(t, err)
	_, err = maAlertSvc.CreateMonitorAlertRule(platCtx, &monitorAlertV1.CreateMonitorAlertRuleRequest{Data: &monitorAlertV1.MonitorAlertRule{}})
	require.NoError(t, err)
	_, err = maAlertSvc.UpdateMonitorAlertRule(platCtx, &monitorAlertV1.UpdateMonitorAlertRuleRequest{Id: 1, Data: &monitorAlertV1.MonitorAlertRule{}})
	require.NoError(t, err)
	_, err = maAlertSvc.DeleteMonitorAlertRule(platCtx, &monitorAlertV1.DeleteMonitorAlertRuleRequest{})
	require.NoError(t, err)
	_, err = maAlertSvc.EvaluateMonitorAlerts(platCtx, &monitorAlertV1.EvaluateMonitorAlertsRequest{})
	require.NoError(t, err)

	smSvc := NewServerMonitorService(bctx, &fakeServerMonCli68{})
	_, err = smSvc.Get(platCtx, &serverMonitorV1.GetServerMonitorRequest{})
	require.NoError(t, err)
	rmSvc := NewRedisCacheMonitorService(bctx, &fakeRedisMonCli68{})
	_, err = rmSvc.Get(platCtx, &redisCacheV1.GetRedisCacheMonitorRequest{})
	require.NoError(t, err)

	// 5. EditLockService
	elSvc := NewEditLockService(bctx, &fakeEditLockCli68{})
	_, err = elSvc.Acquire(platCtx, &contentV1.AcquireEditLockRequest{})
	require.NoError(t, err)
	_, err = elSvc.Release(platCtx, &contentV1.ReleaseEditLockRequest{})
	require.NoError(t, err)
}
