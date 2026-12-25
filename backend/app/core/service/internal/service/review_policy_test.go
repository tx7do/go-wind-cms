package service

import (
	"context"
	"io"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/go-crud/viewer"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestReviewPolicyNilAndDefaults(t *testing.T) {
	var nilPolicy *ReviewPolicy
	if got := nilPolicy.Levels(context.Background(), 1); got != 1 {
		t.Fatalf("nil policy Levels should fallback to 1, got %d", got)
	}
	if roles := nilPolicy.levelRoles(context.Background(), 1, 1); roles != nil {
		t.Fatalf("nil policy levelRoles should be nil, got %v", roles)
	}
	if err := nilPolicy.CheckApprover(context.Background(), 1, 99, 1); err != nil {
		t.Fatalf("nil policy CheckApprover should allow, got %v", err)
	}

	empty := &ReviewPolicy{
		log: log.NewHelper(log.NewStdLogger(io.Discard)),
	}
	if got := empty.Levels(context.Background(), 1); got != 1 {
		t.Fatalf("empty configRepo Levels should fallback to 1, got %d", got)
	}
	if err := empty.CheckApprover(context.Background(), 1, 99, 2); err != nil {
		t.Fatalf("empty configRepo CheckApprover should allow, got %v", err)
	}
}

func TestOperatorTenantUserID(t *testing.T) {
	if uid, tid, ok := operatorTenantUserID(context.Background()); ok || uid != 0 || tid != 0 {
		t.Fatalf("expected empty viewer, got uid=%d tid=%d ok=%v", uid, tid, ok)
	}

	vc := appViewer.NewUserViewer(12, 34, 0, "", 0)
	ctx := viewer.WithContext(context.Background(), vc)
	uid, tid, ok := operatorTenantUserID(ctx)
	if !ok || uid != 12 || tid != 34 {
		t.Fatalf("expected uid=12 tid=34 ok=true, got uid=%d tid=%d ok=%v", uid, tid, ok)
	}
}

func TestReviewLogServiceParamValidation(t *testing.T) {
	svc := &ReviewLogService{log: log.NewHelper(log.NewStdLogger(io.Discard))}

	if _, err := svc.List(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil List request")
	}
	if _, err := svc.List(context.Background(), &contentV1.ListReviewLogsRequest{EntityType: "post"}); err == nil {
		t.Fatal("expected error for zero entity_id List request")
	}
	if _, err := svc.Count(context.Background(), nil); err == nil {
		t.Fatal("expected error for nil Count request")
	}
	if _, err := svc.Count(context.Background(), &contentV1.CountReviewLogsRequest{EntityId: 1}); err == nil {
		t.Fatal("expected error for empty entity_type Count request")
	}
}
