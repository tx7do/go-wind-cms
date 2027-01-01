package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestTenantQuotaAndFlow_Phase50Deep(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	qRepo := data.NewTenantQuotaRepo(bctx, entClient)
	pRepo := data.NewQuotaPlanRepo(bctx, entClient)
	tRepo := data.NewTenantRepo(bctx, entClient)
	qSvc := NewTenantQuotaService(bctx, qRepo, pRepo)
	qSvc.RegisterInternalMessages(nil)
	qSvc.RegisterNotificationFanout(nil)

	// adminLocaleOf
	require.Equal(t, "zh-cn", qSvc.adminLocaleOf(ctx, 0))
	require.Equal(t, "zh-cn", qSvc.adminLocaleOf(ctx, 999999))

	// GetMyTenantUsage guards
	_, err := qSvc.GetMyTenantUsage(ctx, nil)
	require.Error(t, err)
	_, err = qSvc.GetMyTenantUsage(ctx, &identityV1.GetMyTenantUsageRequest{})
	require.Error(t, err)

	// Seed active tenant + suspended tenant
	ten, err := tRepo.Create(ctx, &identityV1.Tenant{
		Name:   trans.Ptr("T50"),
		Code:   trans.Ptr("t50"),
		Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)
	susTen, err := tRepo.Create(ctx, &identityV1.Tenant{
		Name:   trans.Ptr("T50Sus"),
		Code:   trans.Ptr("t50sus"),
		Status: identityV1.Tenant_OFF.Enum(),
	})
	require.NoError(t, err)

	usage, err := qSvc.GetMyTenantUsage(ctx, &identityV1.GetMyTenantUsageRequest{TenantId: ten.GetId()})
	require.NoError(t, err)
	require.Equal(t, ten.GetId(), usage.GetTenantId())

	// CheckTenantAccess
	_, err = qSvc.CheckTenantAccess(ctx, nil)
	require.NoError(t, err)
	_, err = qSvc.CheckTenantAccess(ctx, &identityV1.CheckTenantAccessRequest{TenantId: ten.GetId()})
	require.NoError(t, err)
	_, err = qSvc.CheckTenantAccess(ctx, &identityV1.CheckTenantAccessRequest{TenantId: susTen.GetId()})
	require.Error(t, err)

	// Create quota via service + ScanQuotaWatermarks + AsyncTenantQuotaWatermarkScan
	_, err = qSvc.Create(ctx, &identityV1.CreateTenantQuotaRequest{
		Data: &identityV1.TenantQuota{
			TenantId:  ten.Id,
			QuotaType: identityV1.TenantQuota_USER_LIMIT.Enum(),
			QuotaValue: trans.Ptr(uint64(1)),
		},
	})
	require.NoError(t, err)
	_, err = qSvc.ScanQuotaWatermarks(ctx, time.Now().AddDate(0, -1, 0))
	require.NoError(t, err)
	require.NoError(t, qSvc.AsyncTenantQuotaWatermarkScan("t", &task.TenantQuotaWatermarkTaskData{}))

	// FlowService extra helpers
	flowRepo := data.NewFlowRepo(bctx, entClient)
	flowSvc := NewFlowService(bctx, flowRepo, nil, nil, nil, nil)
	flowSvc.DispatchFlow(ctx, "", 1, nil)
	flowSvc.DispatchFlow(ctx, "post.published", 0, nil)
	flowSvc.DispatchFlow(ctx, "post.published", 1, map[string]string{"status": "PUBLISHED"})
	require.NoError(t, flowSvc.ScheduleTickWorker("t", nil))

	rule, err := entClient.Client().FlowRule.Create().
		SetName("r50").
		SetTriggerEvent("post.published").
		SetEnabled(true).
		SetActions(`[{"type":"delay","delay_seconds":1}]`).
		SetElseActions(`[]`).
		Save(ctx)
	require.NoError(t, err)
	require.NoError(t, flowSvc.resumeExecute(ctx, &task.FlowExecutePayload{RuleID: 999999}))
	require.NoError(t, flowSvc.resumeExecute(ctx, &task.FlowExecutePayload{RuleID: rule.ID, Chain: flowChainElse, ActionIndex: 0}))
	require.NoError(t, flowSvc.resumeExecute(ctx, &task.FlowExecutePayload{RuleID: rule.ID, ActionIndex: 0}))
}
