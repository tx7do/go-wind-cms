package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestInternalMessageAndTenantRepos_Phase57Deep(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// === InternalMessageRepo ===
	recRepo := NewInternalMessageRecipientRepo(bctx, entClient)
	msgRepo := NewInternalMessageRepo(bctx, entClient, recRepo)

	_, err := msgRepo.List(ctx, nil)
	require.Error(t, err)
	_, err = msgRepo.Get(ctx, nil)
	require.Error(t, err)
	_, err = msgRepo.Create(ctx, nil)
	require.Error(t, err)
	require.Error(t, msgRepo.Update(ctx, nil))
	require.Error(t, msgRepo.Delete(ctx, 0))

	created, err := msgRepo.Create(ctx, &internalMessageV1.CreateInternalMessageRequest{
		Data: &internalMessageV1.InternalMessage{
			TenantId: trans.Ptr(int64(1)),
			Title:    trans.Ptr("Msg57"),
			Content:  trans.Ptr("Body57"),
			Status:   internalMessageV1.InternalMessage_PUBLISHED.Enum(),
			Type:     internalMessageV1.InternalMessage_NOTIFICATION.Enum(),
		},
	})
	require.NoError(t, err)
	msgID := created.GetId()

	cnt, err := msgRepo.Count(ctx, nil)
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt, 1)

	exist, err := msgRepo.IsExist(ctx, msgID)
	require.NoError(t, err)
	require.True(t, exist)

	lst, err := msgRepo.List(newTenantViewerContext(1, 1), &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), lst.GetTotal())

	got, err := msgRepo.Get(newTenantViewerContext(1, 1), &internalMessageV1.GetInternalMessageRequest{
		QueryBy: &internalMessageV1.GetInternalMessageRequest_Id{Id: msgID},
	})
	require.NoError(t, err)
	require.Equal(t, "Msg57", got.GetTitle())

	require.NoError(t, msgRepo.Update(newTenantViewerContext(1, 1), &internalMessageV1.UpdateInternalMessageRequest{
		Id:         msgID,
		Data:       &internalMessageV1.InternalMessage{Title: trans.Ptr("Msg57-v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	}))

	// AllowMissing creates new message
	require.NoError(t, msgRepo.Update(ctx, &internalMessageV1.UpdateInternalMessageRequest{
		Id:           999999,
		AllowMissing: trans.Ptr(true),
		Data: &internalMessageV1.InternalMessage{
			TenantId: trans.Ptr(int64(1)),
			Title:    trans.Ptr("Upsert57"),
			Content:  trans.Ptr("UpsertBody"),
			Status:   internalMessageV1.InternalMessage_DRAFT.Enum(),
			Type:     internalMessageV1.InternalMessage_PRIVATE.Enum(),
		},
	}))

	require.NoError(t, msgRepo.Delete(ctx, msgID))

	// === TenantRepo ===
	tRepo := NewTenantRepo(bctx, entClient)
	_, err = tRepo.List(ctx, nil)
	require.Error(t, err)
	_, err = tRepo.Get(ctx, nil)
	require.Error(t, err)
	_, err = tRepo.Create(ctx, nil)
	require.Error(t, err)
	require.Error(t, tRepo.Update(ctx, nil))
	require.Error(t, tRepo.Delete(ctx, nil))

	ten, err := tRepo.Create(ctx, &identityV1.Tenant{
		Name:   trans.Ptr("Tenant57"),
		Code:   trans.Ptr("tenant57"),
		Status: identityV1.Tenant_ON.Enum(),
		Type:   identityV1.Tenant_PAID.Enum(),
	})
	require.NoError(t, err)
	tenID := ten.GetId()

	tCnt, err := tRepo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, tCnt, 1)

	tExist, err := tRepo.IsExist(ctx, tenID)
	require.NoError(t, err)
	require.True(t, tExist)

	tLst, err := tRepo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, tLst.GetTotal(), int64(1))

	tGot, err := tRepo.Get(ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Id{Id: tenID}})
	require.NoError(t, err)
	require.Equal(t, "tenant57", tGot.GetCode())

	tByCode, err := tRepo.Get(ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Code{Code: "tenant57"}})
	require.NoError(t, err)
	require.Equal(t, tenID, tByCode.GetId())

	require.NoError(t, tRepo.Update(ctx, &identityV1.UpdateTenantRequest{
		Id:         tenID,
		Data:       &identityV1.Tenant{Name: trans.Ptr("Tenant57-v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	}))

	require.NoError(t, tRepo.Delete(ctx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: tenID}}))
}
