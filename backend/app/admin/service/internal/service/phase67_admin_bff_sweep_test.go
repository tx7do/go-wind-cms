package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	accesskeyV1 "go-wind-cms/api/gen/go/access_key/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

type fakeApiCli67 struct{ permissionV1.ApiServiceClient }

func (f *fakeApiCli67) Count(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.CountApiResponse, error) {
	return &permissionV1.CountApiResponse{Count: 1}, nil
}
func (f *fakeApiCli67) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*permissionV1.ListApiResponse, error) {
	return &permissionV1.ListApiResponse{}, nil
}
func (f *fakeApiCli67) Get(context.Context, *permissionV1.GetApiRequest, ...grpc.CallOption) (*permissionV1.Api, error) {
	return &permissionV1.Api{Id: trans.Ptr(int64(1))}, nil
}
func (f *fakeApiCli67) Create(context.Context, *permissionV1.CreateApiRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeApiCli67) Update(context.Context, *permissionV1.UpdateApiRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeApiCli67) Delete(context.Context, *permissionV1.DeleteApiRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeApiCli67) SyncApis(context.Context, *permissionV1.SyncApisRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakeRouteWalker struct{}

func (fakeRouteWalker) WalkRoute(fn http.WalkRouteFunc) error {
	return fn(http.RouteInfo{Method: "GET", Path: "/admin/v1/test"})
}

type fakeAccessKeyCli67 struct{ accesskeyV1.AccessKeyServiceClient }

func (f *fakeAccessKeyCli67) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*accesskeyV1.ListAccessKeyResponse, error) {
	return &accesskeyV1.ListAccessKeyResponse{}, nil
}
func (f *fakeAccessKeyCli67) Get(context.Context, *accesskeyV1.GetAccessKeyRequest, ...grpc.CallOption) (*accesskeyV1.AccessKey, error) {
	return &accesskeyV1.AccessKey{}, nil
}
func (f *fakeAccessKeyCli67) Create(context.Context, *accesskeyV1.CreateAccessKeyRequest, ...grpc.CallOption) (*accesskeyV1.CreateAccessKeyResponse, error) {
	return &accesskeyV1.CreateAccessKeyResponse{}, nil
}
func (f *fakeAccessKeyCli67) Update(context.Context, *accesskeyV1.UpdateAccessKeyRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeAccessKeyCli67) Delete(context.Context, *accesskeyV1.DeleteAccessKeyRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeAccessKeyCli67) ResetSecret(context.Context, *accesskeyV1.ResetAccessKeySecretRequest, ...grpc.CallOption) (*accesskeyV1.CreateAccessKeyResponse, error) {
	return &accesskeyV1.CreateAccessKeyResponse{}, nil
}
func (f *fakeAccessKeyCli67) IssueToken(context.Context, *accesskeyV1.IssueTokenRequest, ...grpc.CallOption) (*accesskeyV1.IssueTokenResponse, error) {
	return &accesskeyV1.IssueTokenResponse{}, nil
}

type fakeNotifyTemplateClient struct{ notifyV1.NotificationTemplateServiceClient }

func (f *fakeNotifyTemplateClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*notifyV1.ListNotificationTemplateResponse, error) {
	return &notifyV1.ListNotificationTemplateResponse{}, nil
}
func (f *fakeNotifyTemplateClient) Get(context.Context, *notifyV1.GetNotificationTemplateRequest, ...grpc.CallOption) (*notifyV1.NotificationTemplate, error) {
	return &notifyV1.NotificationTemplate{}, nil
}
func (f *fakeNotifyTemplateClient) Create(context.Context, *notifyV1.CreateNotificationTemplateRequest, ...grpc.CallOption) (*notifyV1.NotificationTemplate, error) {
	return &notifyV1.NotificationTemplate{}, nil
}
func (f *fakeNotifyTemplateClient) Update(context.Context, *notifyV1.UpdateNotificationTemplateRequest, ...grpc.CallOption) (*notifyV1.NotificationTemplate, error) {
	return &notifyV1.NotificationTemplate{}, nil
}
func (f *fakeNotifyTemplateClient) Delete(context.Context, *notifyV1.DeleteNotificationTemplateRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeNotifyTemplateClient) Render(context.Context, *notifyV1.RenderNotificationTemplateRequest, ...grpc.CallOption) (*notifyV1.RenderNotificationTemplateResponse, error) {
	return &notifyV1.RenderNotificationTemplateResponse{}, nil
}

type fakeNotifyPrefClient struct{ notifyV1.NotificationPreferenceServiceClient }

func (f *fakeNotifyPrefClient) GetMyNotificationPreference(context.Context, *emptypb.Empty, ...grpc.CallOption) (*notifyV1.NotificationPreference, error) {
	return &notifyV1.NotificationPreference{}, nil
}
func (f *fakeNotifyPrefClient) UpdateMyNotificationPreference(context.Context, *notifyV1.UpdateNotificationPreferenceRequest, ...grpc.CallOption) (*notifyV1.NotificationPreference, error) {
	return &notifyV1.NotificationPreference{}, nil
}
func (f *fakeNotifyPrefClient) ListMyNotificationCategories(context.Context, *emptypb.Empty, ...grpc.CallOption) (*notifyV1.ListMyNotificationCategoriesResponse, error) {
	return &notifyV1.ListMyNotificationCategoriesResponse{}, nil
}

type fakeSearchSynonymClient struct{ contentV1.SearchSynonymServiceClient }

func (f *fakeSearchSynonymClient) List(context.Context, *emptypb.Empty, ...grpc.CallOption) (*contentV1.ListSearchSynonymsResponse, error) {
	return &contentV1.ListSearchSynonymsResponse{}, nil
}
func (f *fakeSearchSynonymClient) Create(context.Context, *contentV1.CreateSearchSynonymRequest, ...grpc.CallOption) (*contentV1.SearchSynonym, error) {
	return &contentV1.SearchSynonym{}, nil
}
func (f *fakeSearchSynonymClient) Delete(context.Context, *contentV1.DeleteSearchSynonymRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakeFormSubmissionClient struct{ contentV1.FormSubmissionServiceClient }

func (f *fakeFormSubmissionClient) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*contentV1.ListFormSubmissionsResponse, error) {
	return &contentV1.ListFormSubmissionsResponse{}, nil
}
func (f *fakeFormSubmissionClient) Get(context.Context, *contentV1.GetFormSubmissionRequest, ...grpc.CallOption) (*contentV1.FormSubmission, error) {
	return &contentV1.FormSubmission{}, nil
}
func (f *fakeFormSubmissionClient) Delete(context.Context, *contentV1.DeleteFormSubmissionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakeIMRClient struct{ internalMessageV1.InternalMessageRecipientServiceClient }

func (f *fakeIMRClient) ListUserInbox(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*internalMessageV1.ListUserInboxResponse, error) {
	return &internalMessageV1.ListUserInboxResponse{}, nil
}
func (f *fakeIMRClient) DeleteNotificationFromInbox(context.Context, *internalMessageV1.DeleteNotificationFromInboxRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeIMRClient) MarkNotificationAsRead(context.Context, *internalMessageV1.MarkNotificationAsReadRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeIMRClient) MarkNotificationsStatus(context.Context, *internalMessageV1.MarkNotificationsStatusRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestAdminBFFSweep_Phase67(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)
	platCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          1,
		TenantId:        trans.Ptr(int64(0)),
		IsPlatformAdmin: trans.Ptr(true),
		Roles:           []string{"super:admin"},
	})
	nonPlatCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   2,
		TenantId: trans.Ptr(int64(5)),
		Roles:    []string{"editor"},
	})

	// 1. ApiService
	apiSvc := NewApiService(bctx, &fakeApiCli67{})
	apiSvc.RegisterRouteWalker(fakeRouteWalker{})
	_, err := apiSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = apiSvc.Get(platCtx, &permissionV1.GetApiRequest{})
	require.NoError(t, err)
	_, err = apiSvc.Create(nonPlatCtx, &permissionV1.CreateApiRequest{})
	require.Error(t, err)
	_, err = apiSvc.Create(platCtx, nil)
	require.Error(t, err)
	_, err = apiSvc.Create(platCtx, &permissionV1.CreateApiRequest{Data: &permissionV1.Api{Path: trans.Ptr("/x")}})
	require.NoError(t, err)
	_, err = apiSvc.Update(platCtx, nil)
	require.Error(t, err)
	_, err = apiSvc.Update(platCtx, &permissionV1.UpdateApiRequest{Id: 1, Data: &permissionV1.Api{}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"path"}}})
	require.NoError(t, err)
	_, err = apiSvc.Delete(platCtx, &permissionV1.DeleteApiRequest{})
	require.NoError(t, err)
	_, err = apiSvc.GetWalkRouteData(platCtx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = apiSvc.SyncApis(platCtx, &emptypb.Empty{})
	require.NoError(t, err)

	// 2. AccessKeyService
	akSvc := NewAccessKeyService(bctx, &fakeAccessKeyCli67{})
	_, err = akSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = akSvc.Get(platCtx, &accesskeyV1.GetAccessKeyRequest{})
	require.NoError(t, err)
	_, err = akSvc.Create(platCtx, &accesskeyV1.CreateAccessKeyRequest{Data: &accesskeyV1.AccessKey{}})
	require.NoError(t, err)
	_, err = akSvc.Update(platCtx, &accesskeyV1.UpdateAccessKeyRequest{Data: &accesskeyV1.AccessKey{}})
	require.NoError(t, err)
	_, err = akSvc.Delete(platCtx, &accesskeyV1.DeleteAccessKeyRequest{})
	require.NoError(t, err)
	_, err = akSvc.ResetSecret(platCtx, &accesskeyV1.ResetAccessKeySecretRequest{})
	require.NoError(t, err)
	_, err = akSvc.IssueToken(platCtx, &accesskeyV1.IssueTokenRequest{})
	require.NoError(t, err)

	// 3. NotificationTemplateService
	ntSvc := NewNotificationTemplateService(bctx, &fakeNotifyTemplateClient{})
	_, err = ntSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = ntSvc.Get(platCtx, &notifyV1.GetNotificationTemplateRequest{})
	require.NoError(t, err)
	_, err = ntSvc.Create(platCtx, &notifyV1.CreateNotificationTemplateRequest{})
	require.NoError(t, err)
	_, err = ntSvc.Update(platCtx, &notifyV1.UpdateNotificationTemplateRequest{})
	require.NoError(t, err)
	_, err = ntSvc.Delete(platCtx, &notifyV1.DeleteNotificationTemplateRequest{})
	require.NoError(t, err)
	_, err = ntSvc.Render(platCtx, &notifyV1.RenderNotificationTemplateRequest{})
	require.NoError(t, err)

	// 4. NotificationPreferenceService
	npSvc := NewNotificationPreferenceService(bctx, &fakeNotifyPrefClient{})
	_, err = npSvc.GetMyNotificationPreference(platCtx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = npSvc.UpdateMyNotificationPreference(platCtx, &notifyV1.UpdateNotificationPreferenceRequest{})
	require.NoError(t, err)
	_, err = npSvc.ListMyNotificationCategories(platCtx, &emptypb.Empty{})
	require.NoError(t, err)

	// 5. SearchSynonymService
	ssSvc := NewSearchSynonymService(bctx, &fakeSearchSynonymClient{})
	_, err = ssSvc.List(platCtx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = ssSvc.Create(platCtx, &contentV1.CreateSearchSynonymRequest{})
	require.NoError(t, err)
	_, err = ssSvc.Delete(platCtx, &contentV1.DeleteSearchSynonymRequest{})
	require.NoError(t, err)

	// 6. FormSubmissionService
	fsSvc := NewFormSubmissionService(bctx, &fakeFormSubmissionClient{})
	_, err = fsSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = fsSvc.Get(platCtx, &contentV1.GetFormSubmissionRequest{})
	require.NoError(t, err)
	_, err = fsSvc.Delete(platCtx, &contentV1.DeleteFormSubmissionRequest{})
	require.NoError(t, err)

	// 7. InternalMessageRecipientService
	imrSvc := NewInternalMessageRecipientService(bctx, nil, &fakeIMRClient{})
	_, err = imrSvc.ListUserInbox(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = imrSvc.DeleteNotificationFromInbox(platCtx, &internalMessageV1.DeleteNotificationFromInboxRequest{})
	require.NoError(t, err)
	_, err = imrSvc.MarkNotificationAsRead(platCtx, &internalMessageV1.MarkNotificationAsReadRequest{})
	require.NoError(t, err)
	_, err = imrSvc.MarkNotificationsStatus(platCtx, &internalMessageV1.MarkNotificationsStatusRequest{})
	require.NoError(t, err)
}
