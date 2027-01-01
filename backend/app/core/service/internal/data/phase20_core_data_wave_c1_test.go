package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/genproto/protobuf/field_mask"

	flowV1 "go-wind-cms/api/gen/go/flow/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestInternalMessageRecipientRepoNative_FullCRUD(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	repo := NewInternalMessageRecipientRepo(bctx, entClient)
	ctx := newTenantViewerContext(42, 0)

	created, err := repo.Create(ctx, &internalMessageV1.InternalMessageRecipient{
		MessageId:       trans.Ptr(int64(101)),
		RecipientUserId: trans.Ptr(int64(42)),
		Status:          internalMessageV1.InternalMessageRecipient_SENT.Enum(),
	})
	require.NoError(t, err)
	id := created.GetId()
	require.NotZero(t, id)

	exists, err := repo.IsExist(ctx, id)
	require.NoError(t, err)
	require.True(t, exists)

	cnt, err := repo.Count(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, 1, cnt)

	got, err := repo.Get(ctx, &internalMessageV1.GetInternalMessageRecipientRequest{
		QueryBy: &internalMessageV1.GetInternalMessageRecipientRequest_Id{Id: id},
	})
	require.NoError(t, err)
	require.Equal(t, int64(101), got.GetMessageId())

	list, err := repo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, list.GetTotal(), int64(1))

	err = repo.Update(ctx, &internalMessageV1.UpdateInternalMessageRecipientRequest{
		Id:         id,
		Data:       &internalMessageV1.InternalMessageRecipient{Status: internalMessageV1.InternalMessageRecipient_READ.Enum()},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"status"}},
	})
	require.NoError(t, err)

	// RevokeMessage & DeleteNotificationFromInbox need a user viewer context
	uCtx := newTenantViewerContext(42, 0)
	_ = repo.DeleteNotificationFromInbox(uCtx, &internalMessageV1.DeleteNotificationFromInboxRequest{
		RecipientIds: []int64{id},
	})
	_ = repo.RevokeMessage(uCtx, &internalMessageV1.RevokeMessageRequest{
		MessageId: 101,
		UserId:    42,
	})

	// Delete remaining
	err = repo.Delete(ctx, id)
	require.NoError(t, err)
}

func TestTenantQuotaRepoNative_FullCRUDAndMeters(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	repo := NewTenantQuotaRepo(bctx, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	id, err := repo.Create(ctx, &identityV1.TenantQuota{
		TenantId:   trans.Ptr(int64(7)),
		QuotaType:  identityV1.TenantQuota_USER_LIMIT.Enum(),
		QuotaValue: trans.Ptr(uint64(50)),
	}, 1)
	require.NoError(t, err)
	require.NotZero(t, id)

	got, err := repo.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, uint64(50), got.GetQuotaValue())

	list, err := repo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, list.GetTotal(), int64(1))

	err = repo.Update(ctx, id, &identityV1.TenantQuota{QuotaValue: trans.Ptr(uint64(100))}, 1)
	require.NoError(t, err)

	// Meters
	uCnt, err := repo.CountUsersInTenant(ctx, 7)
	require.NoError(t, err)
	require.Equal(t, int64(0), uCnt)

	sSum, err := repo.SumStorageInTenant(ctx, 7)
	require.NoError(t, err)
	require.Equal(t, int64(0), sSum)

	aCnt, err := repo.CountApiCallsInTenant(ctx, 7)
	require.NoError(t, err)
	require.Equal(t, int64(0), aCnt)

	aiSum, err := repo.SumAiTokensInTenantSince(ctx, 7, time.Now().Add(-24*time.Hour))
	require.NoError(t, err)
	require.Equal(t, int64(0), aiSum)

	err = repo.Delete(ctx, id)
	require.NoError(t, err)
}

func TestFlowRepoNative_FullCRUD(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	repo := NewFlowRepo(bctx, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &flowV1.FlowRule{
		Name:         trans.Ptr("Notify on Publish"),
		TriggerEvent: trans.Ptr("post.published"),
		Enabled:      trans.Ptr(true),
		Conditions:   trans.Ptr(`[{"field":"status","op":"eq","value":"published"}]`),
		Actions:      trans.Ptr(`[{"type":"INTERNAL_MESSAGE","title":"Published"}]`),
	})
	require.NoError(t, err)
	id := created.GetId()
	require.NotZero(t, id)

	got, err := repo.Get(ctx, id)
	require.NoError(t, err)
	require.Equal(t, "Notify on Publish", got.GetName())

	list, err := repo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, list.GetTotal(), int64(1))

	updated, err := repo.Update(ctx, id, &flowV1.FlowRule{
		Name:         trans.Ptr("Notify on Publish v2"),
		TriggerEvent: trans.Ptr("post.published"),
		Enabled:      trans.Ptr(false),
	})
	require.NoError(t, err)
	require.Equal(t, "Notify on Publish v2", updated.GetName())

	err = repo.Delete(ctx, id)
	require.NoError(t, err)
}

func TestTenantAndPermissionRepoNative_WaveC1(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// TenantRepo
	tRepo := NewTenantRepo(bctx, entClient)
	created, err := tRepo.Create(ctx, &identityV1.Tenant{
		Name:   trans.Ptr("WaveC Tenant"),
		Code:   trans.Ptr("wavec"),
		Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)
	tID := created.GetId()

	gotT, err := tRepo.Get(ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Id{Id: tID}})
	require.NoError(t, err)
	require.Equal(t, "wavec", gotT.GetCode())

	gotByCode, err := tRepo.Get(ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Code{Code: "wavec"}})
	require.NoError(t, err)
	require.Equal(t, tID, gotByCode.GetId())

	err = tRepo.Update(ctx, &identityV1.UpdateTenantRequest{
		Id:         tID,
		Data:       &identityV1.Tenant{Name: trans.Ptr("WaveC Tenant v2")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	ex, err := tRepo.TenantExists(ctx, &identityV1.TenantExistsRequest{Code: "wavec", Name: "WaveC Tenant v2"})
	require.NoError(t, err)
	require.True(t, ex.GetExist())

	// PermissionRepo
	paRepo := NewPermissionApiRepo(bctx, entClient)
	pmRepo := NewPermissionMenuRepo(bctx, entClient)
	rpRepo := NewRolePermissionRepo(bctx, entClient)
	pRepo := NewPermissionRepo(bctx, entClient, paRepo, pmRepo, rpRepo)

	err = pRepo.Create(ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Name:   trans.Ptr("WaveC Perm"),
			Code:   trans.Ptr("wavec:read"),
			Status: permissionV1.Permission_ON.Enum(),
		},
	})
	require.NoError(t, err)

	pList, err := pRepo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(20))}, nil)
	require.NoError(t, err)
	require.NotEmpty(t, pList.Items)

	var pid int64
	for _, p := range pList.Items {
		if p.GetCode() == "wavec:read" {
			pid = p.GetId()
			break
		}
	}
	require.NotZero(t, pid)

	gotP, err := pRepo.Get(ctx, &permissionV1.GetPermissionRequest{QueryBy: &permissionV1.GetPermissionRequest_Id{Id: pid}})
	require.NoError(t, err)
	require.Equal(t, "wavec:read", gotP.GetCode())

	err = pRepo.Update(ctx, &permissionV1.UpdatePermissionRequest{
		Id:         pid,
		Data:       &permissionV1.Permission{Name: trans.Ptr("WaveC Perm v2")},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	err = pRepo.Delete(ctx, &permissionV1.DeletePermissionRequest{QueryBy: &permissionV1.DeletePermissionRequest_Id{Id: pid}})
	require.NoError(t, err)
}
