package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/genproto/protobuf/field_mask"

	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestInternalMessageCategoryRepoNative_WaveF(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	repo := NewInternalMessageCategoryRepo(bctx, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	err := repo.Create(ctx, &internalMessageV1.CreateInternalMessageCategoryRequest{
		Data: &internalMessageV1.InternalMessageCategory{
			Name:      trans.Ptr("System Alerts"),
			Code:      trans.Ptr("sys_alerts"),
			IsEnabled: trans.Ptr(true),
		},
	})
	require.NoError(t, err)

	cnt, err := repo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt, 1)

	list, err := repo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.NotEmpty(t, list.Items)

	var id int64
	for _, item := range list.Items {
		if item.GetCode() == "sys_alerts" {
			id = item.GetId()
			break
		}
	}
	require.NotZero(t, id)

	exists, err := repo.IsExist(ctx, id)
	require.NoError(t, err)
	require.True(t, exists)

	got, err := repo.Get(ctx, &internalMessageV1.GetInternalMessageCategoryRequest{
		QueryBy: &internalMessageV1.GetInternalMessageCategoryRequest_Id{Id: id},
	})
	require.NoError(t, err)
	require.Equal(t, "System Alerts", got.GetName())

	byIDs, err := repo.ListCategoriesByIds(ctx, []int64{id})
	require.NoError(t, err)
	require.Len(t, byIDs, 1)

	err = repo.Update(ctx, &internalMessageV1.UpdateInternalMessageCategoryRequest{
		Id:         id,
		Data:       &internalMessageV1.InternalMessageCategory{Name: trans.Ptr("System Alerts v2")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	err = repo.Delete(ctx, &internalMessageV1.DeleteInternalMessageCategoryRequest{QueryBy: &internalMessageV1.DeleteInternalMessageCategoryRequest_Id{Id: id}})
	require.NoError(t, err)

	exists, err = repo.IsExist(ctx, id)
	require.NoError(t, err)
	require.False(t, exists)
}

func TestNotificationChannelRepoNative_WaveF(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	repo := NewNotificationChannelRepo(bctx, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// Helpers
	s := "EMAIL"
	require.Equal(t, "EMAIL", derefEnum(&s))
	var nilS *string
	require.Empty(t, derefEnum(nilS))
	require.NotEmpty(t, statusFromEnabled(true))
	require.NotEmpty(t, statusFromEnabled(false))

	// CRUD
	created, err := repo.Create(ctx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name:    trans.Ptr("WaveF SMTP"),
			Type:    notifyV1.NotificationChannel_EMAIL.Enum(),
			Enabled: trans.Ptr(true),
		},
	}, 0)
	require.NoError(t, err)
	id := created.GetId()
	require.NotZero(t, id)

	got, err := repo.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, "WaveF SMTP", got.GetName())

	list, err := repo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))}, 0)
	require.NoError(t, err)
	require.GreaterOrEqual(t, list.GetTotal(), int64(1))

	_, err = repo.Update(ctx, &notifyV1.UpdateNotificationChannelRequest{
		Id:         id,
		Data:       &notifyV1.NotificationChannel{Name: trans.Ptr("WaveF SMTP v2")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Delete(ctx, id))
}
