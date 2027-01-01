package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/emptypb"

	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestCoreZeroSweep2_Phase62(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "", 0))

	// 1. NavigationItemService
	niSvc := NewNavigationItemService(bctx, data.NewNavigationItemRepo(bctx, entClient))
	_, err := niSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = niSvc.Get(ctx, &siteV1.GetNavigationItemRequest{QueryBy: &siteV1.GetNavigationItemRequest_Id{Id: 999999}})
	require.Error(t, err)
	_, err = niSvc.Delete(ctx, &siteV1.DeleteNavigationItemRequest{QueryBy: &siteV1.DeleteNavigationItemRequest_Id{Id: 999999}})
	require.NoError(t, err)

	// 2. NotificationChannelService ListChannelSchemas
	ncSvc := NewNotificationChannelService(bctx, data.NewNotificationChannelRepo(bctx, entClient), nil)
	schemas, err := ncSvc.ListChannelSchemas(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	require.NotEmpty(t, schemas.GetItems())

	// 3. NotificationPreferenceService
	npSvc := NewNotificationPreferenceService(bctx, data.NewNotificationPreferenceRepo(bctx, entClient), data.NewInternalMessageCategoryRepo(bctx, entClient))
	require.NoError(t, validateQuietWindow(true, 22, 8))
	require.Error(t, validateQuietWindow(true, -1, 8))
	_, err = npSvc.GetMyNotificationPreference(uCtx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = npSvc.ListMyNotificationCategories(uCtx, &emptypb.Empty{})
	require.NoError(t, err)

	// 4. NotificationRuleService helpers
	_ = isSubscribableEventForRule(notifyV1.EventType_POST_PUBLISHED)
	_ = operatorIDOf(uCtx)
	_, _ = ruleTestNotificationCopy(1, "POST_PUBLISHED")

	// 5. NotificationTemplateService
	ntSvc := NewNotificationTemplateService(bctx, data.NewNotificationTemplateRepo(bctx, entClient))
	_, err = ntSvc.GetByCode(ctx, &notifyV1.GetNotificationTemplateByCodeRequest{Code: "missing"})
	require.Error(t, err)
	_, err = ntSvc.Render(ctx, &notifyV1.RenderNotificationTemplateRequest{})
	require.Error(t, err)

	// 6. OperationAuditLogService
	opSvc := NewOperationAuditLogService(bctx, data.NewOperationAuditLogRepo(bctx, entClient))
	_, err = opSvc.Create(ctx, &auditV1.CreateOperationAuditLogRequest{
		Data: &auditV1.OperationAuditLog{Action: auditV1.OperationAuditLog_CREATE.Enum()},
	})
	require.NoError(t, err)
	opList, err := opSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, opList.GetTotal(), int64(1))
	_, err = opSvc.Get(ctx, &auditV1.GetOperationAuditLogRequest{
		QueryBy: &auditV1.GetOperationAuditLogRequest_Id{Id: opList.GetItems()[0].GetId()},
	})
	require.NoError(t, err)

	// 7. PermissionAuditLogService
	paSvc := NewPermissionAuditLogService(bctx, data.NewPermissionAuditLogRepo(bctx, entClient))
	_, err = paSvc.Create(ctx, &auditV1.CreatePermissionAuditLogRequest{
		Data: &auditV1.PermissionAuditLog{Action: auditV1.PermissionAuditLog_GRANT.Enum()},
	})
	require.NoError(t, err)
	paList, err := paSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, paList.GetTotal(), int64(1))
	_, err = paSvc.Get(ctx, &auditV1.GetPermissionAuditLogRequest{
		QueryBy: &auditV1.GetPermissionAuditLogRequest_Id{Id: paList.GetItems()[0].GetId()},
	})
	require.NoError(t, err)

	// 8. PolicyEvaluationLogService
	peSvc := NewPolicyEvaluationLogService(bctx, data.NewPolicyEvaluationLogRepo(bctx, entClient))
	peList, err := peSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(0), peList.GetTotal())

	// 9. PermissionGroupService
	permRepo := data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), data.NewRolePermissionRepo(bctx, entClient))
	pgSvc := NewPermissionGroupService(bctx, data.NewPermissionGroupRepo(bctx, entClient), permRepo)
	_, err = pgSvc.Get(ctx, &permissionV1.GetPermissionGroupRequest{QueryBy: &permissionV1.GetPermissionGroupRequest_Id{Id: 999999}})
	require.Error(t, err)
	_, err = pgSvc.Delete(ctx, &permissionV1.DeletePermissionGroupRequest{QueryBy: &permissionV1.DeletePermissionGroupRequest_Id{Id: 999999}})
	require.NoError(t, err)

	// 10. RedisCacheMonitorService
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	sections := parseInfoSections("# Server\r\nredis_version:7.0.0\r\n")
	require.NotEmpty(t, sections)
	san := sanitizeSlowLogArgs([]string{"SET", "key", "secret"})
	require.NotEmpty(t, san)
	rcSvc := NewRedisCacheMonitorService(bctx, rdb)
	_, _ = rcSvc.Get(ctx, nil)

	// 11. OnlineSessionService
	aOpt := &authenticationV1.AuthenticatorOption{
		Admin: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "phase62-online-session-admin-secret-key-1234",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
		App: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "phase62-online-session-app-secret-key-5678",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
	}
	osSvc := NewOnlineSessionService(bctx, data.NewAuthenticator(bctx, aOpt, data.NewUserTokenCache(bctx, rdb)))
	_, _ = osSvc.List(ctx, nil)
	_, _ = osSvc.ListMy(uCtx, nil)
}
