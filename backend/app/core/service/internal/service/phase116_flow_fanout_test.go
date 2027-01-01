package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	flowV1 "go-wind-cms/api/gen/go/flow/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestFlowServiceActionsAndScheduled_Phase116(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	flowRepo := data.NewFlowRepo(bctx, entClient)
	svc := NewFlowService(bctx, flowRepo, nil, nil, nil, nil)

	// executeScheduled guards
	require.NoError(t, svc.executeScheduled(sysCtx, &task.FlowExecutePayload{RuleID: 0}))
	require.NoError(t, svc.executeScheduled(sysCtx, &task.FlowExecutePayload{RuleID: 999999}))
	require.NoError(t, svc.resumeExecute(sysCtx, &task.FlowExecutePayload{RuleID: 999999}))

	// Disabled rule
	dis, err := flowRepo.Create(sysCtx, &flowV1.FlowRule{
		Name:    trans.Ptr("dis-116"),
		TriggerEvent: trans.Ptr("schedule"),
		Enabled: trans.Ptr(false),
		Actions: trans.Ptr(`[]`),
	})
	require.NoError(t, err)
	require.NoError(t, svc.executeScheduled(sysCtx, &task.FlowExecutePayload{RuleID: dis.GetId()}))
	require.NoError(t, svc.resumeExecute(sysCtx, &task.FlowExecutePayload{RuleID: dis.GetId()}))

	// Enabled rule with notification + delay + unknown
	en, err := flowRepo.Create(sysCtx, &flowV1.FlowRule{
		Name:        trans.Ptr("en-116"),
		TriggerEvent: trans.Ptr("schedule"),
		Enabled:     trans.Ptr(true),
		Actions:     trans.Ptr(`[{"type":"notification","title":"T","content":"C","title_en":"TE","content_en":"CE","target_user_ids":[1]},{"type":"unknown"},{"type":"delay","seconds":5}]`),
		ElseActions: trans.Ptr(`[{"type":"unknown"}]`),
	})
	require.NoError(t, err)
	require.NoError(t, svc.executeScheduled(sysCtx, &task.FlowExecutePayload{RuleID: en.GetId()}))
	require.NoError(t, svc.resumeExecute(sysCtx, &task.FlowExecutePayload{RuleID: en.GetId(), Chain: flowChainMain, ActionIndex: 1}))
	require.NoError(t, svc.resumeExecute(sysCtx, &task.FlowExecutePayload{RuleID: en.GetId(), Chain: flowChainElse, ActionIndex: 0}))

	// Direct runActionSlice with delay bounds (0 and >max)
	svc.runActionSlice(sysCtx, en, &task.FlowExecutePayload{RuleID: en.GetId()}, []flowAction{
		{Type: "delay", Seconds: 0},
	}, 0, flowChainMain)
	svc.runActionSlice(sysCtx, en, &task.FlowExecutePayload{RuleID: en.GetId()}, []flowAction{
		{Type: "delay", Seconds: maxFlowDelaySeconds + 100},
	}, 0, flowChainMain)
}

func TestNotificationFanoutLocalized_Phase116(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	ruleRepo := data.NewNotificationRuleRepo(bctx, entClient)
	nSvc := &NotificationService{
		log:      bctx.NewLoggerHelper("test/fanout"),
		ruleRepo: ruleRepo,
	}

	// nil render -> skipped
	nSvc.DispatchToSubscribersLocalized(sysCtx, notifyV1.EventType_POST_PUBLISHED, 1, nil)

	// Rule without audience -> skipped
	_, err := ruleRepo.Create(sysCtx, &notifyV1.NotificationRule{
		EventType: notifyV1.EventType_POST_PUBLISHED.Enum(),
		Channel:   notifyV1.Channel_EMAIL.Enum(),
		IsEnabled: trans.Ptr(true),
	}, 1, 0)
	require.NoError(t, err)

	// Rule with INTERNAL audience (no internalMessages wired -> warning)
	_, err = ruleRepo.Create(sysCtx, &notifyV1.NotificationRule{
		EventType: notifyV1.EventType_POST_PUBLISHED.Enum(),
		Channel:   notifyV1.Channel_INTERNAL.Enum(),
		UserIds:   []int64{1},
		IsEnabled: trans.Ptr(true),
	}, 1, 0)
	require.NoError(t, err)

	nSvc.DispatchToSubscribersLocalized(sysCtx, notifyV1.EventType_POST_PUBLISHED, 1, func(locale string) (string, string) {
		return "title-" + locale, "body-" + locale
	})
}
