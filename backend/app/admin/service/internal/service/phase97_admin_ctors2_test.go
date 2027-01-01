package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
)

func TestAdminCtors2_Phase97(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)

	require.NotNil(t, NewMFAService(bctx, nil))
	require.NotNil(t, NewNavigationItemService(bctx, nil))
	require.NotNil(t, NewNavigationService(bctx, nil))
	require.NotNil(t, NewNotificationChannelService(bctx, nil))
	require.NotNil(t, NewNotificationRuleService(bctx, nil))
	require.NotNil(t, NewNotificationService(bctx, nil))
	require.NotNil(t, NewOnlineSessionService(bctx, nil))
	require.NotNil(t, NewOperationAuditLogService(bctx, nil))
	require.NotNil(t, NewOrgUnitService(bctx, nil, nil))
	require.NotNil(t, NewPageService(bctx, nil, nil, nil))
	require.NotNil(t, NewPermissionAuditLogService(bctx, nil))
	require.NotNil(t, NewPermissionGroupService(bctx, nil, nil))
	require.NotNil(t, NewPolicyEvaluationLogService(bctx, nil))
	require.NotNil(t, NewPositionService(bctx, nil, nil))
	require.NotNil(t, NewPostService(bctx, nil, nil, nil))
	require.NotNil(t, NewPreviewService(bctx, nil, nil))
	require.NotNil(t, NewRedirectService(bctx, nil))
	require.NotNil(t, NewReviewLogService(bctx, nil))
	require.NotNil(t, NewRoleService(bctx, nil, nil))
	require.NotNil(t, NewSiteService(bctx, nil))
	require.NotNil(t, NewSiteSettingService(bctx, nil))
	require.NotNil(t, NewSocialService(bctx, nil))
	require.NotNil(t, NewStatsService(bctx, nil))
	require.NotNil(t, NewTagService(bctx, nil))
	require.NotNil(t, NewTaskService(bctx, nil))
	require.NotNil(t, NewTenantQuotaService(bctx, nil))
	require.NotNil(t, NewTenantService(bctx, nil, nil, nil, nil))
	require.NotNil(t, NewTranslatorService(bctx, nil))
	require.NotNil(t, NewUserService(bctx, nil, nil, nil, nil, nil, nil))
	require.NotNil(t, NewWebhookService(bctx, nil))
}
