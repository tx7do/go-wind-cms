package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	"go-wind-cms/pkg/sseevent"
)

type fakeAiAgentCli96 struct{ aiV1.AiAgentServiceClient }

func (f *fakeAiAgentCli96) ApproveRun(context.Context, *aiV1.ApproveAgentRunRequest, ...grpc.CallOption) (*aiV1.AiAgentRun, error) {
	return &aiV1.AiAgentRun{}, nil
}

func TestAdminCtorsAndExtras_Phase96(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)
	ctx := context.Background()

	require.NotNil(t, NewRouterService(bctx, nil, nil, nil, nil))
	agSvc := NewAiAgentService(bctx, &fakeAiAgentCli96{})
	require.NotNil(t, agSvc)
	agSvc.RegisterAiAgentRunPublisher(nil)
	_, err := agSvc.ApproveRun(ctx, &aiV1.ApproveAgentRunRequest{RunId: 1})
	require.NoError(t, err)
	agSvc.pushAgentRunFrames(ctx, nil, sseevent.AgentRunEvent{UserID: 1})

	require.NotNil(t, NewAiChatService(bctx, nil, nil))
	require.NotNil(t, NewAiContentService(bctx, nil))
	require.NotNil(t, NewAiConversationService(bctx, nil))
	require.NotNil(t, NewAiMessageService(bctx, nil))
	require.NotNil(t, NewAiQueryService(bctx, nil))

	require.NotNil(t, NewAiUsageLogService(bctx, nil))

	require.NotNil(t, NewApiAuditLogService(bctx, nil, nil))
	require.NotNil(t, NewBackupService(bctx, nil))
	require.NotNil(t, NewCategoryService(bctx, nil))
	require.NotNil(t, NewCommentService(bctx, nil))
	require.NotNil(t, NewComponentDefinitionService(bctx, nil))
	require.NotNil(t, NewConfigService(bctx, nil))
	require.NotNil(t, NewContentModelService(bctx, nil))
	require.NotNil(t, NewDataAccessAuditLogService(bctx, nil))
	require.NotNil(t, NewDictEntryService(bctx, nil))
	require.NotNil(t, NewDictTypeService(bctx, nil))
	require.NotNil(t, NewExperimentService(bctx, nil))
	require.NotNil(t, NewFileService(bctx, nil))
	require.NotNil(t, NewFileTransferService(bctx, nil, nil, nil, nil))
	require.NotNil(t, NewFlowRuleService(bctx, nil))
	require.NotNil(t, NewInteractionAdminService(bctx, nil))
	require.NotNil(t, NewInternalMessageCategoryService(bctx, nil))
	require.NotNil(t, NewLanguageService(bctx, nil))
	require.NotNil(t, NewLoginAuditLogService(bctx, nil))
	require.NotNil(t, NewLoginPolicyService(bctx, nil))
	require.NotNil(t, NewMenuService(bctx, nil))

	// ApiService.syncWithWalkRoute
	apiSvc := NewApiService(bctx, &fakeApiCli67{})
	apiSvc.RegisterRouteWalker(fakeRouteWalker{})
	require.NoError(t, apiSvc.syncWithWalkRoute(ctx))
	_, _ = apiSvc.GetWalkRouteData(ctx, &emptypb.Empty{})
}
