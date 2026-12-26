package service

import (
	"context"
	"strings"
	"testing"

	kerrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
)

func TestValidateAgentGraphRejectsSelfLoop(t *testing.T) {
	g := &agentGraph{
		Nodes: []agentGraphNode{
			{ID: "start", Type: "start"},
			{ID: "llm", Type: "llm"},
			{ID: "end", Type: "end"},
		},
		Edges: []agentGraphEdge{
			{ID: "e1", Source: "start", Target: "llm"},
			{ID: "e-self", Source: "llm", Target: "llm"},
			{ID: "e2", Source: "llm", Target: "end"},
		},
	}
	err := validateAgentGraph(g)
	if err == nil || !strings.Contains(err.Error(), "self-loop") {
		t.Fatalf("expected self-loop error, got %v", err)
	}
}

func TestOrgUnitUpdateRejectsDirectSelfCycle(t *testing.T) {
	svc := &OrgUnitService{}
	_, err := svc.Update(context.Background(), &identityV1.UpdateOrgUnitRequest{
		Id:   10,
		Data: &identityV1.OrgUnit{ParentId: trans.Ptr(int64(10))},
	})
	if !kerrors.IsForbidden(err) {
		t.Fatalf("expected 403 Forbidden for direct self-parent org unit, got %v", err)
	}
}
