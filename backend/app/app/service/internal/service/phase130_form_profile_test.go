package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
)

type fakeExpCli130 struct {
	contentV1.ExperimentServiceClient
	converted bool
}

func (f *fakeExpCli130) ListRunningByPage(context.Context, *contentV1.ListRunningExperimentsByPageRequest, ...grpc.CallOption) (*contentV1.ListExperimentsResponse, error) {
	return &contentV1.ListExperimentsResponse{
		Items: []*contentV1.Experiment{{Id: trans.Ptr(int64(9))}},
	}, nil
}

func (f *fakeExpCli130) RecordExperimentConversion(context.Context, *contentV1.RecordExperimentConversionRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	f.converted = true
	return &emptypb.Empty{}, nil
}

func TestAppFormAndProfile_Phase130(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)

	expCli := &fakeExpCli130{}
	fs := NewFormSubmissionService(bctx, nil, expCli, nil)
	fs.attributeConversion("", 0, "")
	fs.attributeConversion("5", 1, "vid-130")
	require.True(t, expCli.converted)

	ps := NewUserProfileService(bctx, nil, nil, nil, nil, nil, nil)
	_, err := ps.BindContact(context.Background(), &identityV1.BindContactRequest{})
	require.Error(t, err)
	_, err = ps.VerifyContact(context.Background(), &identityV1.VerifyContactRequest{})
	require.Error(t, err)
}
