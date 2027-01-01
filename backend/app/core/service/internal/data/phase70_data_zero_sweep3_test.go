package data

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	monitorAlertV1 "go-wind-cms/api/gen/go/monitor_alert/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestCoreDataZeroSweep3_Phase70(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. CollabDocStateRepo (all 5 funcs -> 100%)
	cdsRepo := NewCollabDocStateRepo(bctx, entClient)
	require.NoError(t, cdsRepo.Store(ctx, "post:70:en", []byte{1, 2, 3}))
	require.NoError(t, cdsRepo.Store(ctx, "post:70:en", []byte{4, 5, 6}))
	gotCDS, err := cdsRepo.Get(ctx, "post:70:en")
	require.NoError(t, err)
	require.Equal(t, []byte{4, 5, 6}, gotCDS.GetDocUpdate())
	require.NoError(t, cdsRepo.DeleteByPrefix(ctx, "post:70:"))
	gotCDS2, err := cdsRepo.Get(ctx, "post:70:en")
	require.NoError(t, err)
	require.Empty(t, gotCDS2.GetDocUpdate())

	// 2. UserTokenCache extras (miniredis)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	tc := NewUserTokenCache(bctx, rdb)
	require.Equal(t, "abc", tc.extractJtiFromKey("prefix:user:1:abc"))
	exist, _, err := tc.IsExistRefreshToken(ctx, authenticationV1.ClientType_admin, 1, "tok-70")
	require.NoError(t, err)
	require.False(t, exist)
	require.Equal(t, "", tc.get(ctx, "no-such-key"))

	// 3. InternalMessageCategoryRepo buildTree / getWithChildren
	imcRepo := NewInternalMessageCategoryRepo(bctx, entClient)
	catParent, err := entClient.Client().InternalMessageCategory.Create().
		SetName("Parent70").SetCode("p70").Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().InternalMessageCategory.Create().
		SetName("Child70").SetCode("c70").SetParentID(catParent.ID).Save(ctx)
	require.NoError(t, err)
	dtoCats := []*internalMessageV1.InternalMessageCategory{
		{Id: trans.Ptr(int64(1)), Name: trans.Ptr("P")},
		{Id: trans.Ptr(int64(2)), Name: trans.Ptr("C"), ParentId: trans.Ptr(int64(1))},
	}
	require.NotEmpty(t, imcRepo.buildTree(dtoCats, 0))
	gotCat, err := imcRepo.getWithChildren(ctx, catParent.ID)
	require.NoError(t, err)
	require.NotNil(t, gotCat)

	// 4. InternalMessageRecipientRepo Mark*
	imrRepo := NewInternalMessageRecipientRepo(bctx, entClient)
	rec, err := entClient.Client().InternalMessageRecipient.Create().
		SetMessageID(1).SetRecipientUserID(1).Save(ctx)
	require.NoError(t, err)
	uCtx := newTenantViewerContext(1, 0)
	require.NoError(t, imrRepo.MarkNotificationAsRead(uCtx, &internalMessageV1.MarkNotificationAsReadRequest{
		UserId:       1,
		RecipientIds: []int64{rec.ID},
	}))
	require.NoError(t, imrRepo.MarkNotificationsStatus(uCtx, &internalMessageV1.MarkNotificationsStatusRequest{
		UserId:       1,
		RecipientIds: []int64{rec.ID},
		NewStatus:    internalMessageV1.InternalMessageRecipient_READ,
	}))

	// 5. AiAgentRunRepo GetStatusEntity
	aarRepo := NewAiAgentRunRepo(bctx, entClient)
	_, err = aarRepo.GetStatusEntity(ctx, 999999)
	require.Error(t, err)

	// 6. FlowRepo IncrMatchCount
	flowRepo := NewFlowRepo(bctx, entClient)
	_ = flowRepo.IncrMatchCount(ctx, 999999)

	// 7. MonitorAlertRuleRepo Update
	marRepo := NewMonitorAlertRuleRepo(bctx, entClient)
	marID, err := marRepo.Create(ctx, &monitorAlertV1.MonitorAlertRule{
		Name: trans.Ptr("rule70"),
	}, 1)
	if err == nil && marID > 0 {
		_ = marRepo.Update(ctx, marID, &monitorAlertV1.MonitorAlertRule{
			Name: trans.Ptr("rule70-upd"),
		}, 1)
	}

	// 8. SocialDistributionRepo MoveStatus
	sdRepo := NewSocialDistributionRepo(bctx, entClient)
	moved, err := sdRepo.MoveStatus(ctx, 999999, socialV1.SocialDistribution_Status(1), 0)
	require.NoError(t, err)
	require.False(t, moved)

	// 9. PostCategoryRepo / PostTagRepo Delete
	pcRepo := NewPostCategoryRepo(bctx, entClient)
	ptagRepo := NewPostTagRepo(bctx, entClient)
	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, pcRepo.Delete(ctx, tx, 999999, 999999))
	require.NoError(t, ptagRepo.Delete(ctx, tx, 999999, 999999))
	require.NoError(t, tx.Commit())

	// 10. TenantRepo AssignTenantAdmin
	tRepo := NewTenantRepo(bctx, entClient)
	tenEnt, err := entClient.Client().Tenant.Create().SetName("T70").SetCode("t70").Save(ctx)
	require.NoError(t, err)
	tx2, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, tRepo.AssignTenantAdmin(ctx, tx2, tenEnt.ID, 1))
	require.NoError(t, tx2.Commit())

	// 11. Audit log & policy constructors
	require.NotNil(t, NewApiAuditLogRepo(bctx, entClient))
	require.NotNil(t, NewLoginAuditLogRepo(bctx, entClient))
	require.NotNil(t, NewLoginPolicyRepo(bctx, entClient))
	require.NotNil(t, NewOperationAuditLogRepo(bctx, entClient))
	require.NotNil(t, NewPermissionAuditLogRepo(bctx, entClient))
}
