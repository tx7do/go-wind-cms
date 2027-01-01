package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
)

func TestResumeAgentGraphFrom_Phase165(t *testing.T) {
	// Not an approval node
	g := &agentGraph{
		Nodes: []agentGraphNode{
			{ID: "s", Type: "start"},
			{ID: "a", Type: "approval"},
			{ID: "k", Type: "knowledge", Data: map[string]any{"query": "{{s.q}}"}},
			{ID: "e", Type: "end", Data: map[string]any{"output": "{{k.context}}"}},
		},
	}
	deps := &agentEngineDeps{
		searchKnowledge: func(_ context.Context, _ *agentGraphNode, query string) (string, int, error) {
			return "ctx:" + query, 2, nil
		},
	}

	_, _, _, err := ResumeAgentGraphFrom(context.Background(), g, map[string]map[string]string{}, "missing", nil, deps)
	require.Error(t, err)
	_, _, _, err = ResumeAgentGraphFrom(context.Background(), g, map[string]map[string]string{}, "s", nil, deps)
	require.Error(t, err)

	// Approval node with no outgoing edge
	_, _, _, err = ResumeAgentGraphFrom(context.Background(), g, map[string]map[string]string{}, "a", nil, deps)
	require.Error(t, err)

	// Dangling target
	gBad := &agentGraph{
		Nodes: []agentGraphNode{{ID: "a", Type: "approval"}},
		Edges: []agentGraphEdge{{Source: "a", Target: "ghost"}},
	}
	_, _, _, err = ResumeAgentGraphFrom(context.Background(), gBad, map[string]map[string]string{}, "a", nil, deps)
	require.Error(t, err)

	// Full resume: a -> k -> e
	g.Edges = []agentGraphEdge{
		{Source: "a", Target: "k"},
		{Source: "k", Target: "e"},
	}
	var events []string
	deps.onStep = func(ev, nodeID, _, _ string) {
		events = append(events, ev+":"+nodeID)
	}
	vars := map[string]map[string]string{"s": {"q": "hello"}}
	out, trace, _, err := ResumeAgentGraphFrom(context.Background(), g, vars, "a", map[string]string{"q": "hello"}, deps)
	require.NoError(t, err)
	require.Equal(t, "ctx:hello", out)
	require.Len(t, trace, 2)
	require.NotEmpty(t, events)
}

func TestNotificationHelpers_Phase165(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)

	// decryptRuleSecret
	sec, err := decryptRuleSecret(nil)
	require.NoError(t, err)
	require.Nil(t, sec)
	sec, err = decryptRuleSecret(&notifyV1.NotificationRule{WebhookSecret: trans.Ptr("plain-165")})
	require.NoError(t, err)
	require.NotNil(t, sec)
	require.Equal(t, "plain-165", *sec)

	// resolveRegionFromIP on AuthenticationService
	authSvc := &AuthenticationService{log: bctx.NewLoggerHelper("auth/test")}
	require.Equal(t, "", authSvc.resolveRegionFromIP(""))
	require.Equal(t, "", authSvc.resolveRegionFromIP("127.0.0.1"))
	_ = authSvc.resolveRegionFromIP("8.8.8.8")
}
