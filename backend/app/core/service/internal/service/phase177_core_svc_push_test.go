package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestCoreSvcDispatchAndSearchGuards_Phase177(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	// FlowService.DispatchFlow with empty rules -> no-op
	flowSvc := &FlowService{
		log:      bctx.NewLoggerHelper("flow/test"),
		flowRepo: data.NewFlowRepo(bctx, entClient),
	}
	flowSvc.DispatchFlow(ctx, "post.created", 1, map[string]string{"status": "DRAFT"})

	// AiAgentService.searchKnowledgeForAgent nil knowledgeSvc returns a func
	agentSvc := &AiAgentService{
		log: bctx.NewLoggerHelper("agent/test"),
	}
	fn := agentSvc.searchKnowledgeForAgent(0, 0)
	require.NotNil(t, fn)
	_, _, err := fn(ctx, &agentGraphNode{ID: "k1"}, "query")
	require.Error(t, err)
}
