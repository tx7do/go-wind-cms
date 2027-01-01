package service

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestInternalMessageDeep_Phase102(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	imrRepo := data.NewInternalMessageRecipientRepo(bctx, entClient)
	imRepo := data.NewInternalMessageRepo(bctx, entClient, imrRepo)
	imcRepo := data.NewInternalMessageCategoryRepo(bctx, entClient)
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, data.NewUserOrgUnitRepo(bctx, entClient), data.NewUserPositionRepo(bctx, entClient), nil)

	svc := NewInternalMessageService(bctx, imRepo, imcRepo, imrRepo, userRepo, rdb, &TaskService{log: bctx.NewLoggerHelper("ts-102")})
	svc.RegisterNotifier(&fakeNotifier84{})

	// Seed category + user with email + message
	catEnt, err := entClient.Client().InternalMessageCategory.Create().
		SetName("Cat102").SetCode("cat102").Save(ctx)
	require.NoError(t, err)
	uEnt, err := entClient.Client().User.Create().
		SetUsername("u102").SetEmail("u102@example.com").SetTenantID(0).Save(ctx)
	require.NoError(t, err)
	msg, err := imRepo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			Title:      trans.Ptr("Msg102"),
			Content:    trans.Ptr("Body102"),
			CategoryId: trans.Ptr(catEnt.ID),
			Status:     internalMessageV1.InternalMessage_PUBLISHED.Enum(),
			Type:       internalMessageV1.InternalMessage_NOTIFICATION.Enum(),
		},
	})
	require.NoError(t, err)

	// ListMessage triggers extractRelationIDs + fetchRelationInfo + bindRelations
	lst, err := svc.ListMessage(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.NotEmpty(t, lst.GetItems())

	// deliverViaNotifier + SendEmailWorker happy path
	resp, err := svc.deliverViaNotifier(ctx, &notifyV1.SendDirectNotificationRequest{
		EventType: notifyV1.EventType_SYSTEM_NOTIFY,
		Target:    "u102@example.com",
		Title:     "T102",
		Content:   "C102",
	})
	require.NoError(t, err)
	require.Equal(t, notifyV1.DeliveryStatus_SENT, resp.GetStatus())

	require.NoError(t, svc.SendEmailWorker("notify.email", &task.NotifyEmailPayload{
		UserID:    uEnt.ID,
		MessageID: msg.GetId(),
		Title:     "Email102",
		Content:   "Body102",
	}))

	// publishNotifyEvent
	svc.publishNotifyEvent(uEnt.ID, "T102", "C102")

	// RevokeMessage & DeleteMessage
	_, _ = svc.RevokeMessage(ctx, &internalMessageV1.RevokeMessageRequest{MessageId: msg.GetId()})
	_, err = svc.DeleteMessage(ctx, &internalMessageV1.DeleteInternalMessageRequest{QueryBy: &internalMessageV1.DeleteInternalMessageRequest_Id{Id: msg.GetId()}})
	require.NoError(t, err)
}
