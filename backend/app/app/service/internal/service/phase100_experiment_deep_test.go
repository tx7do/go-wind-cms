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
)

type fakeExpCli100 struct {
	contentV1.ExperimentServiceClient
	recorded int
}

func (f *fakeExpCli100) ListRunningByPage(context.Context, *contentV1.ListRunningExperimentsByPageRequest, ...grpc.CallOption) (*contentV1.ListExperimentsResponse, error) {
	return &contentV1.ListExperimentsResponse{
		Items: []*contentV1.Experiment{{
			Id:     trans.Ptr(int64(1)),
			PageId: trans.Ptr(int64(10)),
			Status: contentV1.Experiment_EXPERIMENT_STATUS_RUNNING.Enum(),
			Variants: []*contentV1.ExperimentVariant{
				{Name: trans.Ptr("A"), Weight: trans.Ptr(int32(100)), Sections: trans.Ptr(`{"sections":[]}`)},
			},
		}},
	}, nil
}
func (f *fakeExpCli100) RecordParticipant(context.Context, *contentV1.RecordExperimentParticipantRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	f.recorded++
	return &emptypb.Empty{}, nil
}

func TestAppExperimentDeep_Phase100(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)
	expCli := &fakeExpCli100{}
	ps := NewPageService(bctx, nil, expCli, nil)

	vid, isNew, err := ps.visitorID(context.Background())
	require.NoError(t, err)
	require.True(t, isNew)
	require.NotEmpty(t, vid)
	setVisitorCookie(context.Background(), vid)

	pg := &contentV1.Page{Id: trans.Ptr(int64(10))}
	ps.applyExperiment(context.Background(), pg, "en")
	require.Equal(t, 1, expCli.recorded)
}
