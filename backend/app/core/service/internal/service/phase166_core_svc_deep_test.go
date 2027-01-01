package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	flowV1 "go-wind-cms/api/gen/go/flow/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestNotificationApplyTemplateAndRequestId_Phase166(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	// resolveRequestId
	require.Equal(t, "req-166", resolveRequestId(&notifyV1.SendDirectNotificationRequest{RequestId: trans.Ptr("  req-166  ")}))
	require.NotEmpty(t, resolveRequestId(&notifyV1.SendDirectNotificationRequest{}))

	// nil templateRepo
	svc := &NotificationService{log: bctx.NewLoggerHelper("notify/test")}
	require.Error(t, svc.applyTemplate(ctx, &notifyV1.SendDirectNotificationRequest{TemplateCode: trans.Ptr("tpl")}))

	// Wire templateRepo
	tplRepo := data.NewNotificationTemplateRepo(bctx, entClient)
	svc.templateRepo = tplRepo

	// Missing template
	require.Error(t, svc.applyTemplate(ctx, &notifyV1.SendDirectNotificationRequest{TemplateCode: trans.Ptr("missing166")}))

	// Disabled template
	_, err := entClient.Client().NotificationTemplate.Create().
		SetCode("dis166").SetName("dis").SetTitleTemplate("T").SetContentTemplate("C").
		SetIsEnabled(false).Save(ctx)
	require.NoError(t, err)
	require.Error(t, svc.applyTemplate(ctx, &notifyV1.SendDirectNotificationRequest{TemplateCode: trans.Ptr("dis166")}))

	// Happy path
	_, err = entClient.Client().NotificationTemplate.Create().
		SetCode("ok166").SetName("ok").SetTitleTemplate("Hi {{name}}").SetContentTemplate("Body {{val}}").
		SetIsEnabled(true).Save(ctx)
	require.NoError(t, err)
	req := &notifyV1.SendDirectNotificationRequest{
		TemplateCode: trans.Ptr("ok166"),
		TemplateVars: map[string]string{"name": "Alice", "val": "42"},
	}
	require.NoError(t, svc.applyTemplate(ctx, req))
	require.Equal(t, "Hi Alice", req.Title)
	require.Equal(t, "Body 42", req.Content)
}

func TestFlowEvaluateAndExecuteDeep_Phase166(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	svc := &FlowService{log: bctx.NewLoggerHelper("flow/test")}
	ctx := context.Background()

	// Schedule event always matches
	ok, err := svc.evaluateCondition(ctx, &flowV1.FlowRule{}, &task.FlowExecutePayload{Event: flowScheduleEvent})
	require.NoError(t, err)
	require.True(t, ok)

	// Condition status mismatch & match via snapshot
	ok, err = svc.evaluateCondition(ctx, &flowV1.FlowRule{ConditionStatus: trans.Ptr("PUBLISHED")}, &task.FlowExecutePayload{
		Event: "post.updated", Snapshot: map[string]string{"status": "DRAFT"},
	})
	require.NoError(t, err)
	require.False(t, ok)

	ok, err = svc.evaluateCondition(ctx, &flowV1.FlowRule{ConditionStatus: trans.Ptr("PUBLISHED")}, &task.FlowExecutePayload{
		Event: "post.updated", Snapshot: map[string]string{"status": "PUBLISHED"},
	})
	require.NoError(t, err)
	require.True(t, ok)

	// Invalid conditions JSON
	_, err = svc.evaluateCondition(ctx, &flowV1.FlowRule{Conditions: trans.Ptr("{bad-json")}, &task.FlowExecutePayload{
		Event: "post.updated", Snapshot: map[string]string{},
	})
	require.Error(t, err)

	// Condition op mismatch & match
	ok, err = svc.evaluateCondition(ctx, &flowV1.FlowRule{Conditions: trans.Ptr(`[{"field":"lang","op":"eq","value":"en"}]`)}, &task.FlowExecutePayload{
		Event: "post.updated", Snapshot: map[string]string{"lang": "zh"},
	})
	require.NoError(t, err)
	require.False(t, ok)
	ok, err = svc.evaluateCondition(ctx, &flowV1.FlowRule{Conditions: trans.Ptr(`[{"field":"lang","op":"eq","value":"en"}]`)}, &task.FlowExecutePayload{
		Event: "post.updated", Snapshot: map[string]string{"lang": "en"},
	})
	require.NoError(t, err)
	require.True(t, ok)

	// executeChain & executeActionsJSON branches (no panic)
	svc.executeChain(ctx, &flowV1.FlowRule{}, &task.FlowExecutePayload{}, flowChainElse)
	svc.executeChain(ctx, &flowV1.FlowRule{ElseActions: trans.Ptr("{bad-json")}, &task.FlowExecutePayload{}, flowChainElse)
	svc.executeChain(ctx, &flowV1.FlowRule{Actions: trans.Ptr(`[{"type":"notification","title":"t","content":"c"}]`)}, &task.FlowExecutePayload{}, flowChainMain)
}
