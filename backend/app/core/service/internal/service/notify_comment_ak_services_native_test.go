package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	accesskeyV1 "go-wind-cms/api/gen/go/access_key/service/v1"
	commentV1 "go-wind-cms/api/gen/go/comment/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestNotifyCommentAndAccessKeyServicesNativeSqlite(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. NotificationTemplateService
	tplRepo := data.NewNotificationTemplateRepo(bctx, entClient)
	tplSvc := NewNotificationTemplateService(bctx, tplRepo)

	tpl, err := tplSvc.Create(ctx, &notifyV1.CreateNotificationTemplateRequest{
		Data: &notifyV1.NotificationTemplate{
			Name:          trans.Ptr("Welcome Email"),
			Code:          trans.Ptr("welcome_email"),
			TitleTemplate: trans.Ptr("Hello {{name}}"),
			ContentTemplate: trans.Ptr("Welcome, {{name}}!"),
			IsEnabled:     trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	tplID := tpl.GetId()

	gotTpl, err := tplSvc.Get(ctx, &notifyV1.GetNotificationTemplateRequest{Id: tplID})
	require.NoError(t, err)
	require.Equal(t, "welcome_email", gotTpl.GetCode())

	tplList, err := tplSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), tplList.GetTotal())

	_, err = tplSvc.Update(ctx, &notifyV1.UpdateNotificationTemplateRequest{
		Id:         tplID,
		Data:       &notifyV1.NotificationTemplate{Name: trans.Ptr("Welcome Email v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = tplSvc.Delete(ctx, &notifyV1.DeleteNotificationTemplateRequest{Id: tplID})
	require.NoError(t, err)

	// 2. CommentService
	commentRepo := data.NewCommentRepo(bctx, entClient)
	cfgRepo := data.NewConfigRepoForTest(entClient)
	commentSvc := NewCommentService(bctx, commentRepo, nil, cfgRepo, nil)

	cCreated, err := commentSvc.Create(ctx, &commentV1.CreateCommentRequest{
		Data: &commentV1.Comment{
			ContentType: commentV1.Comment_CONTENT_TYPE_POST.Enum(),
			ObjectId:    trans.Ptr(int64(1)),
			Content:     trans.Ptr("Nice post!"),
			AuthorName:  trans.Ptr("Guest"),
			AuthorType:  commentV1.Comment_AUTHOR_TYPE_GUEST.Enum(),
		},
	})
	require.NoError(t, err)
	cID := cCreated.GetId()

	cGot, err := commentSvc.Get(ctx, &commentV1.GetCommentRequest{Id: cID})
	require.NoError(t, err)
	require.Equal(t, "Nice post!", cGot.GetContent())

	cList, err := commentSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), cList.GetTotal())

	_, err = commentSvc.Update(ctx, &commentV1.UpdateCommentRequest{
		Id:         cID,
		Data:       &commentV1.Comment{Content: trans.Ptr("Edited comment")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"content"}},
	})
	require.NoError(t, err)

	_, err = commentSvc.Delete(ctx, &commentV1.DeleteCommentRequest{QueryBy: &commentV1.DeleteCommentRequest_Id{Id: cID}})
	require.NoError(t, err)

	// 3. AccessKeyService
	akRepo := data.NewAccessKeyRepo(bctx, entClient)
	akSvc := NewAccessKeyService(bctx, akRepo, nil, nil)

	akCreated, err := akSvc.Create(ctx, &accesskeyV1.CreateAccessKeyRequest{
		Data: &accesskeyV1.AccessKey{
			Name:   trans.Ptr("Deploy Key"),
			Status: accesskeyV1.AccessKey_ON.Enum(),
		},
	})
	require.NoError(t, err)
	require.NotEmpty(t, akCreated.GetSecret())
	akID := akCreated.GetData().GetId()

	_, err = akSvc.Get(ctx, &accesskeyV1.GetAccessKeyRequest{QueryBy: &accesskeyV1.GetAccessKeyRequest_Id{Id: akID}})
	require.NoError(t, err)

	akList, err := akSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), akList.GetTotal())

	_, err = akSvc.Update(ctx, &accesskeyV1.UpdateAccessKeyRequest{
		Id:         akID,
		Data:       &accesskeyV1.AccessKey{Name: trans.Ptr("Deploy Key v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	_, err = akSvc.Delete(ctx, &accesskeyV1.DeleteAccessKeyRequest{Id: akID})
	require.NoError(t, err)
}
