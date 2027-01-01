package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResumeAgentGraphConditionAndBranches_Phase180(t *testing.T) {
	// approval -> condition -> true end / false end
	g := &agentGraph{
		Nodes: []agentGraphNode{
			{ID: "a", Type: "approval"},
			{ID: "c", Type: "condition", Data: map[string]any{"expression": `a.approved == "yes"`}},
			{ID: "e_yes", Type: "end", Data: map[string]any{"output": "YES:{{a.note}}"}},
			{ID: "e_no", Type: "end", Data: map[string]any{"output": "NO:{{a.note}}"}},
		},
		Edges: []agentGraphEdge{
			{Source: "a", Target: "c"},
			{Source: "c", Target: "e_yes", Branch: "true"},
			{Source: "c", Target: "e_no", Branch: "false"},
		},
	}

	out, trace, _, err := ResumeAgentGraphFrom(context.Background(), g, map[string]map[string]string{
		"a": {"approved": "yes", "note": "ok"},
	}, "a", map[string]string{"approved": "yes"}, &agentEngineDeps{})
	require.NoError(t, err)
	require.Equal(t, "YES:ok", out)
	require.Len(t, trace, 2)

	out, trace, _, err = ResumeAgentGraphFrom(context.Background(), g, map[string]map[string]string{
		"a": {"approved": "no", "note": "bad"},
	}, "a", map[string]string{"approved": "no"}, &agentEngineDeps{})
	require.NoError(t, err)
	require.Equal(t, "NO:bad", out)
	require.Len(t, trace, 2)

	// Unsupported node type error
	gBad := &agentGraph{
		Nodes: []agentGraphNode{
			{ID: "a", Type: "approval"},
			{ID: "x", Type: "unknown_kind"},
		},
		Edges: []agentGraphEdge{{Source: "a", Target: "x"}},
	}
	_, _, _, err = ResumeAgentGraphFrom(context.Background(), gBad, map[string]map[string]string{}, "a", nil, &agentEngineDeps{})
	require.Error(t, err)
}
