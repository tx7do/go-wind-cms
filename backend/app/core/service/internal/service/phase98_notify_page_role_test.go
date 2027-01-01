package service

import (
	"context"
	"testing"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

type fakeEnqueuer98 struct{ count int }

func (f *fakeEnqueuer98) NewTask(string, any, ...asynq.Option) error { f.count++; return nil }

func TestNotifyPageRole_Phase98(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))

	// 1. notification_service: applyTemplate, dispatchAsync, attachWebhookRuleParams
	tplRepo := data.NewNotificationTemplateRepo(bctx, entClient)
	ruleRepo := data.NewNotificationRuleRepo(bctx, entClient)
	delivRepo := data.NewNotificationDeliveryRepo(bctx, entClient)
	ns := NewNotificationService(bctx, delivRepo, ruleRepo, tplRepo, nil)
	enq := &fakeEnqueuer98{}
	ns.RegisterTaskEnqueuer(enq)

	tplReq := &notifyV1.SendDirectNotificationRequest{
		EventType: notifyV1.EventType_POST_PUBLISHED,
		Target:    "a@b.com",
		Title:     "Default Title",
		Content:   "Default Content",
		Params:    map[string]string{"name": "Alice"},
	}
	require.Error(t, ns.applyTemplate(ctx, tplReq))

	_, dispatched, err := ns.dispatchAsync(ctx, 1, tplReq, &dispatchRoute{channel: notifyV1.Channel_EMAIL, isAsync: true}, nil)
	require.NoError(t, err)
	require.True(t, dispatched)
	require.Equal(t, 1, enq.count)

	whRuleID, err := ruleRepo.Create(ctx, &notifyV1.NotificationRule{
		EventType:  notifyV1.EventType_POST_PUBLISHED.Enum(),
		Channel:    notifyV1.Channel_WEBHOOK.Enum(),
		WebhookUrl: trans.Ptr("https://example.com/wh98"),
	}, 0, 1)
	require.NoError(t, err)
	whReq := &notifyV1.SendDirectNotificationRequest{EventType: notifyV1.EventType_POST_PUBLISHED}
	ns.attachWebhookRuleParams(ctx, whReq)
	_ = whRuleID

	// 2. page_service: RejectReview, notifyPageReviewResult, dispatchNotificationFanout
	secTrRepo := data.NewSectionTranslationRepo(bctx, entClient)
	pageRepo := data.NewPageRepo(bctx, entClient, data.NewPageTranslationRepo(bctx, entClient), data.NewSectionRepo(bctx, entClient, secTrRepo))
	pvRepo := data.NewPageVersionRepo(bctx, entClient)
	pageSvc := NewPageService(bctx, pageRepo, nil, pvRepo, nil, nil, nil, nil, nil, nil, nil)
	pg, err := pageSvc.Create(uCtx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Slug:   trans.Ptr("pg-98"),
			Status: contentV1.Page_PAGE_STATUS_DRAFT.Enum(),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Page 98"), Slug: trans.Ptr("pg-98")},
			},
		},
	})
	require.NoError(t, err)
	_, err = pageSvc.SubmitReview(uCtx, &contentV1.SubmitPageReviewRequest{PageId: pg.GetId()})
	require.NoError(t, err)
	_, err = pageSvc.RejectReview(uCtx, &contentV1.RejectPageReviewRequest{PageId: pg.GetId(), Reason: "fix copy"})
	require.NoError(t, err)
	pageSvc.notifyPageReviewResult(uCtx, pg, false, "fix copy")
	pageSvc.dispatchNotificationFanout(uCtx, notifyV1.EventType_PAGE_PUBLISHED, 0, "Page 98", "Body 98")

	// 3. role_service: List enriches tenant names (fetchRelationInfo + bindRelations)
	tRepo := data.NewTenantRepo(bctx, entClient)
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), rpRepo)
	roleRepo := data.NewRoleRepo(bctx, entClient, rpRepo, permRepo, data.NewRoleMetadataRepo(bctx, entClient), urRepo)
	tenEnt, err := entClient.Client().Tenant.Create().SetName("T98").SetCode("t98").Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().Role.Create().SetName("R98").SetCode("r98").SetTenantID(tenEnt.ID).Save(ctx)
	require.NoError(t, err)
	roleSvc := NewRoleService(bctx, roleRepo, tRepo, urRepo, nil, data.NewRoleFieldPermissionRepo(bctx, entClient))
	rList, err := roleSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.NotEmpty(t, rList.GetItems())
	_ = permissionV1.Role{}

	// 4. OrgUnitService & PositionService constructors
	require.NotNil(t, NewOrgUnitService(bctx, data.NewOrgUnitRepo(bctx, entClient), nil))
	require.NotNil(t, NewPositionService(bctx, data.NewPositionRepo(bctx, entClient), nil))
}
