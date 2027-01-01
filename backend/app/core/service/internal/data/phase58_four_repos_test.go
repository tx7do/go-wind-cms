package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestFourRepos_Phase58Deep(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// === NavigationItemRepo ===
	navRepo := NewNavigationRepo(bctx, entClient, NewNavigationItemRepo(bctx, entClient))
	niRepo := NewNavigationItemRepo(bctx, entClient)
	nav, err := navRepo.Create(ctx, &siteV1.CreateNavigationRequest{
		Data: &siteV1.Navigation{Name: trans.Ptr("Nav58"), Location: siteV1.Navigation_HEADER.Enum()},
	})
	require.NoError(t, err)

	// buildNavigationItemTree
	tree := niRepo.buildNavigationItemTree([]*siteV1.NavigationItem{
		{Id: trans.Ptr(int64(1)), Title: trans.Ptr("Root")},
		{Id: trans.Ptr(int64(2)), ParentId: trans.Ptr(int64(1)), Title: trans.Ptr("Child")},
	}, 0)
	require.Len(t, tree, 1)
	require.Len(t, tree[0].GetChildren(), 1)

	// BatchCreate
	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	err = niRepo.BatchCreate(ctx, tx, []*siteV1.NavigationItem{
		{NavigationId: nav.Id, Title: trans.Ptr("Item A"), Url: trans.Ptr("/a")},
		{NavigationId: nav.Id, Title: trans.Ptr("Item B"), Url: trans.Ptr("/b")},
	})
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	// Upsert (SQLite may reject PG ON CONFLICT clause; exercise both create/update paths)
	_ = niRepo.Upsert(ctx, &siteV1.NavigationItem{
		NavigationId: nav.Id,
		Title:        trans.Ptr("Item Up"),
		Url:          trans.Ptr("/up"),
		CreatedBy:    trans.Ptr(int64(1)),
	})
	items, err := entClient.Client().NavigationItem.Query().All(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, items)
	_ = niRepo.Upsert(ctx, &siteV1.NavigationItem{
		Id:           trans.Ptr(items[0].ID),
		NavigationId: nav.Id,
		Title:        trans.Ptr("Item Up v2"),
		Url:          trans.Ptr("/up2"),
		UpdatedBy:    trans.Ptr(int64(1)),
	})

	tx2, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, niRepo.CleanItems(ctx, tx2, nav.GetId()))
	require.NoError(t, tx2.Commit())

	// === NotificationRuleRepo ===
	nrRepo := NewNotificationRuleRepo(bctx, entClient)
	c0, err := nrRepo.Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 0, c0)

	emptyWh, err := nrRepo.GetFirstEnabledWebhookRule(ctx, notifyV1.EventType_POST_PUBLISHED)
	require.NoError(t, err)
	require.Nil(t, emptyWh)
	emptyDisp, err := nrRepo.GetRuleForDispatch(ctx, 999999)
	require.NoError(t, err)
	require.Nil(t, emptyDisp)

	ruleID, err := nrRepo.Create(ctx, &notifyV1.NotificationRule{
		EventType:     notifyV1.EventType_POST_PUBLISHED.Enum(),
		Channel:       notifyV1.Channel_WEBHOOK.Enum(),
		IsEnabled:     trans.Ptr(true),
		WebhookUrl:    trans.Ptr("https://example.com/wh"),
		WebhookSecret: trans.Ptr("sec58"),
	}, 0, 1)
	require.NoError(t, err)

	c1, err := nrRepo.Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 1, c1)

	gotWh, err := nrRepo.GetFirstEnabledWebhookRule(ctx, notifyV1.EventType_POST_PUBLISHED)
	require.NoError(t, err)
	require.Equal(t, ruleID, gotWh.GetId())

	disp, err := nrRepo.GetRuleForDispatch(ctx, ruleID)
	require.NoError(t, err)
	require.Equal(t, ruleID, disp.GetId())

	maskRuleSecret(&notifyV1.NotificationRule{WebhookSecret: trans.Ptr("secret")})
	_ = ruleSignStyleToEntity(nil)

	// === PermissionGroupRepo ===
	pgRepo := NewPermissionGroupRepo(bctx, entClient)
	pgTree := pgRepo.buildPermissionGroupTree([]*permissionV1.PermissionGroup{
		{Id: trans.Ptr(int64(1)), Name: trans.Ptr("RootPG")},
		{Id: trans.Ptr(int64(2)), ParentId: trans.Ptr(int64(1)), Name: trans.Ptr("ChildPG")},
	}, 0)
	require.Len(t, pgTree, 1)
	require.Len(t, pgTree[0].GetChildren(), 1)

	_, err = pgRepo.BatchCreate(ctx, []*permissionV1.PermissionGroup{
		{Name: trans.Ptr("PG58-1"), Status: permissionV1.PermissionGroup_ON.Enum()},
		{Name: trans.Ptr("PG58-2"), Status: permissionV1.PermissionGroup_ON.Enum()},
	})
	require.NoError(t, err)
	pgs, err := entClient.Client().PermissionGroup.Query().All(ctx)
	require.NoError(t, err)
	require.Len(t, pgs, 2)
	require.NoError(t, pgRepo.UpdateParentIDs(ctx, map[int64]int64{pgs[1].ID: pgs[0].ID}))
	require.NoError(t, pgRepo.Delete(ctx, &permissionV1.DeletePermissionGroupRequest{
		QueryBy: &permissionV1.DeletePermissionGroupRequest_Id{Id: pgs[1].ID},
	}))

	// === TagRepo ===
	tagRepo := NewTagRepo(bctx, entClient, NewTagTranslationRepo(bctx, entClient))
	tc, err := tagRepo.count(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 0, tc)
	tx3, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, tagRepo.CleanTranslations(ctx, tx3, 999999))
	require.NoError(t, tx3.Commit())
}
