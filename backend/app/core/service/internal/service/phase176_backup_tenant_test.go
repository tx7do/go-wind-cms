package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestBackupArchiveAndTenantEnrich_Phase176(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	// BackupArchiveService guards & nil SDK
	baSvc := NewBackupArchiveService(bctx, nil)
	require.NotNil(t, baSvc)
	require.Error(t, guardBackupKey("../secret"))
	require.Error(t, guardBackupKey("other-project/a.json.gz"))
	require.NoError(t, guardBackupKey(backupObjectPrefix+"2026/01/01/b.json.gz"))
	_, err := baSvc.ListBackups(ctx, &taskV1.ListBackupsRequest{})
	require.Error(t, err)
	_, err = baSvc.DownloadBackup(ctx, &taskV1.DownloadBackupRequest{ObjectKey: backupObjectPrefix + "a.json.gz"})
	require.Error(t, err)

	// TenantService.enrichRelations with real user row
	u, err := entClient.Client().User.Create().SetUsername("admin176").SetTenantID(0).Save(ctx)
	require.NoError(t, err)

	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uoRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	memRepo := data.NewMembershipRepo(bctx, entClient, nil, nil, nil)
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uoRepo, upRepo, memRepo)

	tSvc := &TenantService{
		log:      bctx.NewLoggerHelper("tenant/test"),
		userRepo: userRepo,
	}
	tenants := []*identityV1.Tenant{
		{Id: trans.Ptr(int64(1)), AdminUserId: trans.Ptr(u.ID)},
		{Id: trans.Ptr(int64(2)), AdminUserId: trans.Ptr(int64(0))},
	}
	require.NoError(t, tSvc.enrichRelations(ctx, tenants))
	require.Equal(t, "admin176", tenants[0].GetAdminUserName())
	require.Equal(t, "", tenants[1].GetAdminUserName())

	// PageService.syncPageReferences
	pageSvc := &PageService{
		log:      bctx.NewLoggerHelper("page/test"),
		pageRepo: data.NewPageRepo(bctx, entClient, data.NewPageTranslationRepo(bctx, entClient), data.NewSectionRepo(bctx, entClient, data.NewSectionTranslationRepo(bctx, entClient))),
	}
	pageSvc.syncPageReferences(ctx, 1) // nil tracker no-op
	pageSvc.referenceTracker = &ReferenceTrackingService{}
	pageSvc.syncPageReferences(ctx, 999999) // missing page logged safely

	// ApiAuditLogService.Get missing ID
	aalSvc := NewApiAuditLogService(bctx, data.NewApiAuditLogRepo(bctx, entClient), data.NewApiRepo(bctx, entClient))
	_, err = aalSvc.Get(ctx, &auditV1.GetApiAuditLogRequest{QueryBy: &auditV1.GetApiAuditLogRequest_Id{Id: 999999}})
	require.Error(t, err)

	// WebhookService.DispatchEvent with empty DB -> no-op
	whSvc := &WebhookService{
		log:         bctx.NewLoggerHelper("webhook/test"),
		webhookRepo: data.NewWebhookRepo(bctx, entClient),
	}
	whSvc.DispatchEvent(ctx, "post.created", 1)
}
