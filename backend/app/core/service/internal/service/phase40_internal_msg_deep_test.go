package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"github.com/tx7do/go-crud/viewer"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestInternalMessageService_Phase40Deep(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	recRepo := data.NewInternalMessageRecipientRepo(bctx, entClient)
	msgRepo := data.NewInternalMessageRepo(bctx, entClient, recRepo)
	catRepo := data.NewInternalMessageCategoryRepo(bctx, entClient)
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uouRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	mRepo := data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)

	fn := &fakeNotifier{}
	svc := NewInternalMessageService(bctx, msgRepo, catRepo, recRepo, userRepo, nil, nil)
	svc.RegisterNotifier(fn)

	// Seed EN and ZH users
	enUser, err := userRepo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("en_user_p40"),
			Email:    trans.Ptr("en@example.com"),
			Locale:   trans.Ptr("en-US"),
			TenantId: trans.Ptr(int64(1)),
		},
	})
	require.NoError(t, err)
	zhUser, err := userRepo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("zh_user_p40"),
			Email:    trans.Ptr("zh@example.com"),
			Locale:   trans.Ptr("zh-CN"),
			TenantId: trans.Ptr(int64(1)),
		},
	})
	require.NoError(t, err)
	otherUser, err := userRepo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{
			Username: trans.Ptr("other_user_p40"),
			TenantId: trans.Ptr(int64(2)),
		},
	})
	require.NoError(t, err)

	// UserLocale
	require.Equal(t, "zh-cn", svc.UserLocale(ctx, 0))
	require.Equal(t, "zh-cn", svc.UserLocale(ctx, 999999))
	require.Equal(t, "en-us", svc.UserLocale(ctx, enUser.GetId()))
	require.Equal(t, "zh-cn", svc.UserLocale(ctx, zhUser.GetId()))

	// CreateSystemNotificationAnchor
	_, err = svc.CreateSystemNotificationAnchor(ctx, 1, "  ", "body")
	require.Error(t, err)
	anchorID, err := svc.CreateSystemNotificationAnchor(ctx, 1, "Anchor", "Anchor Body")
	require.NoError(t, err)
	require.NotZero(t, anchorID)

	// SendSystemNotificationLocalized
	_, err = svc.SendSystemNotificationLocalized(ctx, "标题", "内容", &AltNotificationText{Title: "Title", Content: "Body"}, []int64{0})
	require.Error(t, err)
	locMsgID, err := svc.SendSystemNotificationLocalized(ctx, "标题", "内容", &AltNotificationText{Title: "Title", Content: "Body"}, []int64{enUser.GetId(), zhUser.GetId()})
	require.NoError(t, err)
	require.NotZero(t, locMsgID)
	require.Equal(t, 2, fn.calls)

	// nil alt fallback
	_, err = svc.SendSystemNotificationLocalized(ctx, "标题2", "内容2", nil, []int64{zhUser.GetId()})
	require.NoError(t, err)

	// SendMessage guards
	_, err = svc.SendMessage(ctx, nil)
	require.Error(t, err)
	_, err = svc.SendMessage(ctx, &internalMessageV1.SendMessageRequest{Content: "hi"})
	require.Error(t, err)

	// SendMessage with user viewer (tenant 1)
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(enUser.GetId(), 1, 0, "", 0))
	sendResp, err := svc.SendMessage(uCtx, &internalMessageV1.SendMessageRequest{
		Title:           trans.Ptr("DM"),
		Content:         "Hello DM",
		Type:            internalMessageV1.InternalMessage_PRIVATE,
		RecipientUserId: trans.Ptr(zhUser.GetId()),
	})
	require.NoError(t, err)
	require.NotZero(t, sendResp.GetMessageId())

	// SendMessage cross-tenant blocked by isRecipientAllowed
	require.False(t, svc.isRecipientAllowed(ctx, otherUser.GetId(), 1))
	require.False(t, svc.isRecipientAllowed(ctx, 999999, 1))
	require.True(t, svc.isRecipientAllowed(ctx, otherUser.GetId(), 0))

	// SendMessage TargetUserIds + TargetAll
	_, err = svc.SendMessage(uCtx, &internalMessageV1.SendMessageRequest{
		Title:         trans.Ptr("Group"),
		Content:       "Hello Group",
		Type:          internalMessageV1.InternalMessage_GROUP,
		TargetUserIds: []int64{zhUser.GetId(), otherUser.GetId()},
	})
	require.NoError(t, err)

	_, err = svc.SendMessage(uCtx, &internalMessageV1.SendMessageRequest{
		Title:     trans.Ptr("All"),
		Content:   "Hello All",
		Type:      internalMessageV1.InternalMessage_NOTIFICATION,
		TargetAll: trans.Ptr(true),
	})
	require.NoError(t, err)

	// NotifyUser
	svc.NotifyUser(ctx, 0, "t", "c")
	svc.NotifyUser(ctx, 999999, "t", "c")
	svc.NotifyUser(ctx, zhUser.GetId(), "Sys", "Sys Body")

	// DeleteMessage
	_, err = svc.DeleteMessage(ctx, &internalMessageV1.DeleteInternalMessageRequest{
		QueryBy: &internalMessageV1.DeleteInternalMessageRequest_Id{Id: anchorID},
	})
	require.NoError(t, err)
}
