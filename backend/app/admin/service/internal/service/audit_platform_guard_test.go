package service

import (
	"context"
	"io"
	"testing"

	kerrors "github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	monitorAlertV1 "go-wind-cms/api/gen/go/monitor_alert/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

type fakeTenantQuotaClient struct {
	identityV1.TenantQuotaServiceClient
	lastMyUsageTenantID int64
}

func (f *fakeTenantQuotaClient) GetMyTenantUsage(_ context.Context, req *identityV1.GetMyTenantUsageRequest, _ ...grpc.CallOption) (*identityV1.TenantUsage, error) {
	f.lastMyUsageTenantID = req.GetTenantId()
	return &identityV1.TenantUsage{TenantId: trans.Ptr(req.GetTenantId())}, nil
}

func tenantOperatorCtx(userID, tenantID int64) context.Context {
	return auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          userID,
		TenantId:        trans.Ptr(tenantID),
		IsPlatformAdmin: trans.Ptr(false),
	})
}

func assertForbidden(t *testing.T, name string, err error) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected 403 Forbidden for non-platform admin, got nil", name)
	}
	if !kerrors.IsForbidden(err) {
		t.Fatalf("%s: expected 403 Forbidden, got %v", name, err)
	}
}

func TestAdminPlatformGuardsBlockTenantOperators(t *testing.T) {
	discardLog := log.NewHelper(log.NewStdLogger(io.Discard))
	ctx := tenantOperatorCtx(42, 7)

	// 1. BackupService (contains sys_user_credentials password hashes)
	backupSvc := &BackupService{log: discardLog}
	_, err := backupSvc.ListBackups(ctx, &taskV1.ListBackupsRequest{})
	assertForbidden(t, "BackupService.ListBackups", err)
	_, err = backupSvc.DownloadBackup(ctx, &taskV1.DownloadBackupRequest{})
	assertForbidden(t, "BackupService.DownloadBackup", err)

	// 2. TenantQuotaService (platform quota & plan management)
	quotaCli := &fakeTenantQuotaClient{}
	quotaSvc := &TenantQuotaService{log: discardLog, tenantQuotaClient: quotaCli}
	_, err = quotaSvc.List(ctx, &paginationV1.PagingRequest{})
	assertForbidden(t, "TenantQuotaService.List", err)
	_, err = quotaSvc.Get(ctx, &identityV1.GetTenantQuotaRequest{})
	assertForbidden(t, "TenantQuotaService.Get", err)
	_, err = quotaSvc.Create(ctx, &identityV1.CreateTenantQuotaRequest{})
	assertForbidden(t, "TenantQuotaService.Create", err)
	_, err = quotaSvc.Update(ctx, &identityV1.UpdateTenantQuotaRequest{})
	assertForbidden(t, "TenantQuotaService.Update", err)
	_, err = quotaSvc.Delete(ctx, &identityV1.DeleteTenantQuotaRequest{})
	assertForbidden(t, "TenantQuotaService.Delete", err)
	_, err = quotaSvc.GetUsage(ctx, &identityV1.GetTenantUsageRequest{})
	assertForbidden(t, "TenantQuotaService.GetUsage", err)
	_, err = quotaSvc.ListQuotaPlans(ctx, &identityV1.ListQuotaPlansRequest{})
	assertForbidden(t, "TenantQuotaService.ListQuotaPlans", err)
	_, err = quotaSvc.CreateQuotaPlan(ctx, &identityV1.CreateQuotaPlanRequest{})
	assertForbidden(t, "TenantQuotaService.CreateQuotaPlan", err)
	_, err = quotaSvc.DeleteQuotaPlan(ctx, &identityV1.DeleteQuotaPlanRequest{})
	assertForbidden(t, "TenantQuotaService.DeleteQuotaPlan", err)
	_, err = quotaSvc.ApplyQuotaPlan(ctx, &identityV1.ApplyQuotaPlanRequest{})
	assertForbidden(t, "TenantQuotaService.ApplyQuotaPlan", err)

	// Tenant self-service GetMyTenantUsage must still work and handle nil req safely.
	usage, err := quotaSvc.GetMyTenantUsage(ctx, nil)
	if err != nil {
		t.Fatalf("TenantQuotaService.GetMyTenantUsage(nil) unexpected error: %v", err)
	}
	if quotaCli.lastMyUsageTenantID != 7 || usage.GetTenantId() != 7 {
		t.Fatalf("expected injected tenant_id=7, got cli=%d resp=%d", quotaCli.lastMyUsageTenantID, usage.GetTenantId())
	}

	// 3. TaskService (system-wide asynq scheduled tasks)
	taskSvc := &TaskService{log: discardLog}
	_, err = taskSvc.InspectSystemTasks(ctx, &taskV1.InspectSystemTasksRequest{})
	assertForbidden(t, "TaskService.InspectSystemTasks", err)
	_, err = taskSvc.Create(ctx, &taskV1.CreateTaskRequest{Data: &taskV1.Task{}})
	assertForbidden(t, "TaskService.Create", err)
	_, err = taskSvc.Update(ctx, &taskV1.UpdateTaskRequest{Data: &taskV1.Task{}})
	assertForbidden(t, "TaskService.Update", err)
	_, err = taskSvc.Delete(ctx, &taskV1.DeleteTaskRequest{})
	assertForbidden(t, "TaskService.Delete", err)
	_, err = taskSvc.ControlTask(ctx, &taskV1.ControlTaskRequest{})
	assertForbidden(t, "TaskService.ControlTask", err)
	_, err = taskSvc.StopAllTask(ctx, &emptypb.Empty{})
	assertForbidden(t, "TaskService.StopAllTask", err)
	_, err = taskSvc.StartAllTask(ctx, &emptypb.Empty{})
	assertForbidden(t, "TaskService.StartAllTask", err)
	_, err = taskSvc.RestartAllTask(ctx, &emptypb.Empty{})
	assertForbidden(t, "TaskService.RestartAllTask", err)

	// 4. MonitorAlertService (platform-level rules)
	monSvc := &MonitorAlertService{log: discardLog}
	_, err = monSvc.CreateMonitorAlertRule(ctx, &monitorAlertV1.CreateMonitorAlertRuleRequest{Data: &monitorAlertV1.MonitorAlertRule{}})
	assertForbidden(t, "MonitorAlertService.CreateMonitorAlertRule", err)
	_, err = monSvc.UpdateMonitorAlertRule(ctx, &monitorAlertV1.UpdateMonitorAlertRuleRequest{Data: &monitorAlertV1.MonitorAlertRule{}})
	assertForbidden(t, "MonitorAlertService.UpdateMonitorAlertRule", err)
	_, err = monSvc.DeleteMonitorAlertRule(ctx, &monitorAlertV1.DeleteMonitorAlertRuleRequest{})
	assertForbidden(t, "MonitorAlertService.DeleteMonitorAlertRule", err)
	_, err = monSvc.EvaluateMonitorAlerts(ctx, &monitorAlertV1.EvaluateMonitorAlertsRequest{})
	assertForbidden(t, "MonitorAlertService.EvaluateMonitorAlerts", err)

	// 5. NotificationChannelService / RuleService / TemplateService
	chSvc := &NotificationChannelService{log: discardLog}
	_, err = chSvc.Create(ctx, &notifyV1.CreateNotificationChannelRequest{})
	assertForbidden(t, "NotificationChannelService.Create", err)
	_, err = chSvc.Update(ctx, &notifyV1.UpdateNotificationChannelRequest{})
	assertForbidden(t, "NotificationChannelService.Update", err)
	_, err = chSvc.Delete(ctx, &notifyV1.DeleteNotificationChannelRequest{})
	assertForbidden(t, "NotificationChannelService.Delete", err)
	_, err = chSvc.SendTestEmail(ctx, &notifyV1.SendTestEmailRequest{})
	assertForbidden(t, "NotificationChannelService.SendTestEmail", err)

	ruleSvc := &NotificationRuleService{log: discardLog}
	_, err = ruleSvc.Create(ctx, &notifyV1.CreateNotificationRuleRequest{})
	assertForbidden(t, "NotificationRuleService.Create", err)
	_, err = ruleSvc.Update(ctx, &notifyV1.UpdateNotificationRuleRequest{})
	assertForbidden(t, "NotificationRuleService.Update", err)
	_, err = ruleSvc.Delete(ctx, &notifyV1.DeleteNotificationRuleRequest{})
	assertForbidden(t, "NotificationRuleService.Delete", err)
	_, err = ruleSvc.TestDispatch(ctx, &notifyV1.TestDispatchNotificationRequest{})
	assertForbidden(t, "NotificationRuleService.TestDispatch", err)

	tplSvc := &NotificationTemplateService{log: discardLog}
	_, err = tplSvc.Create(ctx, &notifyV1.CreateNotificationTemplateRequest{})
	assertForbidden(t, "NotificationTemplateService.Create", err)
	_, err = tplSvc.Update(ctx, &notifyV1.UpdateNotificationTemplateRequest{})
	assertForbidden(t, "NotificationTemplateService.Update", err)
	_, err = tplSvc.Delete(ctx, &notifyV1.DeleteNotificationTemplateRequest{})
	assertForbidden(t, "NotificationTemplateService.Delete", err)

	// 6. MFAService.ResetUserMFA (cross-tenant TOTP wipe) & nil request guards
	mfaSvc := &MFAService{log: discardLog}
	_, err = mfaSvc.ResetUserMFA(ctx, &authenticationV1.ResetUserMFARequest{UserId: 1})
	assertForbidden(t, "MFAService.ResetUserMFA", err)
	if _, err = mfaSvc.StartEnrollMethod(ctx, nil); err == nil {
		t.Fatal("MFAService.StartEnrollMethod(nil): expected error, got nil")
	}
	if _, err = mfaSvc.DisableMFA(ctx, nil); err == nil {
		t.Fatal("MFAService.DisableMFA(nil): expected error, got nil")
	}

	// 7. AiKnowledgeService.ReindexDocs(baseId=0) global platform reindex blocked for tenant operators
	kbSvc := &AiKnowledgeService{log: discardLog}
	_, err = kbSvc.ReindexDocs(ctx, &aiV1.ReindexDocsRequest{})
	assertForbidden(t, "AiKnowledgeService.ReindexDocs(global)", err)
}
