package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	configV1 "go-wind-cms/api/gen/go/config/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

type fakeConfigCli struct{ configV1.ConfigServiceClient }

func (f *fakeConfigCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*configV1.ListConfigResponse, error) {
	return &configV1.ListConfigResponse{Total: 1}, nil
}
func (f *fakeConfigCli) Get(_ context.Context, _ *configV1.GetConfigRequest, _ ...grpc.CallOption) (*configV1.Config, error) {
	return &configV1.Config{Id: trans.Ptr(int64(1))}, nil
}
func (f *fakeConfigCli) Create(_ context.Context, _ *configV1.CreateConfigRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeConfigCli) Update(_ context.Context, _ *configV1.UpdateConfigRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeConfigCli) Delete(_ context.Context, _ *configV1.DeleteConfigRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakeMFACli struct{ authenticationV1.MFAServiceClient }

func (f *fakeMFACli) GetMFAStatus(_ context.Context, _ *authenticationV1.GetMFAStatusRequest, _ ...grpc.CallOption) (*authenticationV1.GetMFAStatusResponse, error) {
	return &authenticationV1.GetMFAStatusResponse{}, nil
}
func (f *fakeMFACli) StartEnrollMethod(_ context.Context, _ *authenticationV1.StartEnrollMethodRequest, _ ...grpc.CallOption) (*authenticationV1.StartEnrollMethodResponse, error) {
	return &authenticationV1.StartEnrollMethodResponse{}, nil
}
func (f *fakeMFACli) ConfirmEnrollMethod(_ context.Context, _ *authenticationV1.ConfirmEnrollMethodRequest, _ ...grpc.CallOption) (*authenticationV1.ConfirmEnrollMethodResponse, error) {
	return &authenticationV1.ConfirmEnrollMethodResponse{}, nil
}
func (f *fakeMFACli) DisableMFA(_ context.Context, _ *authenticationV1.DisableMFARequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeMFACli) VerifyMFAChallenge(_ context.Context, _ *authenticationV1.VerifyMFAChallengeRequest, _ ...grpc.CallOption) (*authenticationV1.VerifyMFAChallengeResponse, error) {
	return &authenticationV1.VerifyMFAChallengeResponse{AccessToken: trans.Ptr("tok"), ExpiresIn: trans.Ptr(int64(3600))}, nil
}
func (f *fakeMFACli) ResetUserMFA(_ context.Context, _ *authenticationV1.ResetUserMFARequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestConfigAndMFAServices_Phase48(t *testing.T) {
	platCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          1,
		Username:        trans.Ptr("admin"),
		IsPlatformAdmin: trans.Ptr(true),
	})
	nonPlatCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          2,
		IsPlatformAdmin: trans.Ptr(false),
	})

	// ConfigService
	cfgSvc := &ConfigService{log: log.NewHelper(log.DefaultLogger), configServiceClient: &fakeConfigCli{}}
	lst, err := cfgSvc.List(platCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), lst.GetTotal())

	got, err := cfgSvc.Get(platCtx, &configV1.GetConfigRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), got.GetId())

	_, err = cfgSvc.Create(nonPlatCtx, &configV1.CreateConfigRequest{Data: &configV1.Config{}})
	require.Error(t, err)
	_, err = cfgSvc.Create(platCtx, nil)
	require.Error(t, err)
	_, err = cfgSvc.Create(platCtx, &configV1.CreateConfigRequest{Data: &configV1.Config{}})
	require.NoError(t, err)

	_, err = cfgSvc.Update(nonPlatCtx, &configV1.UpdateConfigRequest{Data: &configV1.Config{}})
	require.Error(t, err)
	_, err = cfgSvc.Update(platCtx, nil)
	require.Error(t, err)
	_, err = cfgSvc.Update(platCtx, &configV1.UpdateConfigRequest{
		Data:       &configV1.Config{},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"value"}},
	})
	require.NoError(t, err)

	_, err = cfgSvc.Delete(nonPlatCtx, &configV1.DeleteConfigRequest{})
	require.Error(t, err)
	_, err = cfgSvc.Delete(platCtx, &configV1.DeleteConfigRequest{})
	require.NoError(t, err)

	// MFAService
	mfaSvc := &MFAService{log: log.NewHelper(log.DefaultLogger), mfaServiceClient: &fakeMFACli{}}
	_, err = mfaSvc.GetMFAStatus(context.Background(), nil)
	require.Error(t, err)
	_, err = mfaSvc.GetMFAStatus(platCtx, nil)
	require.NoError(t, err)

	_, err = mfaSvc.StartEnrollMethod(platCtx, nil)
	require.Error(t, err)
	_, err = mfaSvc.StartEnrollMethod(platCtx, &authenticationV1.StartEnrollMethodRequest{})
	require.NoError(t, err)

	_, err = mfaSvc.ConfirmEnrollMethod(platCtx, &authenticationV1.ConfirmEnrollMethodRequest{})
	require.NoError(t, err)

	_, err = mfaSvc.DisableMFA(platCtx, nil)
	require.Error(t, err)
	_, err = mfaSvc.DisableMFA(platCtx, &authenticationV1.DisableMFARequest{})
	require.NoError(t, err)

	lr, err := mfaSvc.VerifyMFAChallenge(platCtx, &authenticationV1.VerifyMFAChallengeRequest{})
	require.NoError(t, err)
	require.Equal(t, "tok", lr.GetAccessToken())

	_, err = mfaSvc.ResetUserMFA(nonPlatCtx, &authenticationV1.ResetUserMFARequest{})
	require.Error(t, err)
	_, err = mfaSvc.ResetUserMFA(platCtx, nil)
	require.Error(t, err)
	_, err = mfaSvc.ResetUserMFA(platCtx, &authenticationV1.ResetUserMFARequest{})
	require.NoError(t, err)
}
