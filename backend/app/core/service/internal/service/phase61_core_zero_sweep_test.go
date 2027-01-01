package service

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	dictV1 "go-wind-cms/api/gen/go/dict/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestCoreZeroSweep_Phase61(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. DictTypeService & DictEntryService
	deRepo := data.NewDictEntryRepo(bctx, entClient, data.NewDictEntryI18nRepo(bctx, entClient))
	dtRepo := data.NewDictTypeRepo(bctx, entClient, deRepo)
	dtSvc := NewDictTypeService(bctx, dtRepo)
	deSvc := NewDictEntryService(bctx, deRepo)

	_, err := dtSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	tvCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 1, 0, "", 0))
	_, err = dtSvc.Create(tvCtx, &dictV1.CreateDictTypeRequest{
		Data: &dictV1.DictType{TenantId: trans.Ptr(int64(1)), TypeCode: trans.Ptr("color61"), TypeName: trans.Ptr("Color61")},
	})
	require.NoError(t, err)
	gotDT, err := dtSvc.Get(tvCtx, &dictV1.GetDictTypeRequest{QueryBy: &dictV1.GetDictTypeRequest_Code{Code: "color61"}})
	require.NoError(t, err)
	require.Equal(t, "color61", gotDT.GetTypeCode())

	_, err = deSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = deSvc.ListByTypeCode(tvCtx, &dictV1.ListDictEntryByTypeCodeRequest{TypeCode: "color61"})
	require.NoError(t, err)

	// 2. EditLockService (miniredis)
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	lockSvc := NewEditLockService(bctx, rdb, nil)
	_, _ = lockSvc.Acquire(ctx, &contentV1.AcquireEditLockRequest{})
	_, _ = lockSvc.Release(ctx, &contentV1.ReleaseEditLockRequest{})

	// 3. LanguageService
	langSvc := NewLanguageService(bctx, data.NewLanguageRepo(bctx, entClient))
	_, err = langSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = langSvc.Create(ctx, &dictV1.CreateLanguageRequest{
		Data: &dictV1.Language{LanguageCode: trans.Ptr("xx-ZZ"), LanguageName: trans.Ptr("TestLang"), NativeName: trans.Ptr("TestLang")},
	})
	require.NoError(t, err)
	langEnt, err := entClient.Client().Language.Query().First(ctx)
	require.NoError(t, err)
	_, err = langSvc.Update(ctx, &dictV1.UpdateLanguageRequest{
		Id:         langEnt.ID,
		Data:       &dictV1.Language{LanguageName: trans.Ptr("French v2"), NativeName: trans.Ptr("TestLang v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"language_name", "native_name"}},
	})
	require.NoError(t, err)

	// 4. LoginAuditLogService
	laSvc := NewLoginAuditLogService(bctx, data.NewLoginAuditLogRepo(bctx, entClient))
	_, err = laSvc.Create(ctx, &auditV1.CreateLoginAuditLogRequest{
		Data: &auditV1.LoginAuditLog{Username: trans.Ptr("u61")},
	})
	require.NoError(t, err)
	laList, err := laSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, laList.GetTotal(), int64(1))
	_, err = laSvc.Get(ctx, &auditV1.GetLoginAuditLogRequest{
		QueryBy: &auditV1.GetLoginAuditLogRequest_Id{Id: laList.GetItems()[0].GetId()},
	})
	require.NoError(t, err)

	// 5. InternalMessageCategoryService & InternalMessageSender
	catSvc := NewInternalMessageCategoryService(bctx, data.NewInternalMessageCategoryRepo(bctx, entClient))
	_, err = catSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = catSvc.Create(ctx, &internalMessageV1.CreateInternalMessageCategoryRequest{
		Data: &internalMessageV1.InternalMessageCategory{Name: trans.Ptr("Cat61"), Code: trans.Ptr("cat61")},
	})
	require.NoError(t, err)
	catEnt, err := entClient.Client().InternalMessageCategory.Query().First(ctx)
	require.NoError(t, err)
	_, err = catSvc.Get(ctx, &internalMessageV1.GetInternalMessageCategoryRequest{
		QueryBy: &internalMessageV1.GetInternalMessageCategoryRequest_Id{Id: catEnt.ID},
	})
	require.NoError(t, err)
	_, err = catSvc.Update(ctx, &internalMessageV1.UpdateInternalMessageCategoryRequest{
		Id:         catEnt.ID,
		Data:       &internalMessageV1.InternalMessageCategory{Name: trans.Ptr("Cat61-v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	sender := NewInternalMessageSender(nil, nil, nil)
	require.Equal(t, notifyV1.Channel_INTERNAL, sender.Channel())

	// 6. InteractionService helpers
	require.NotNil(t, toUint32KeyMap(map[int64]int64{1: 5}))
	iRepo := data.NewInteractionRepo(bctx, entClient)
	iSvc := NewInteractionService(bctx, iRepo, nil)
	_, _ = iSvc.GetCounts(ctx, nil)

	// 7. InteractionAdminService guards
	iaSvc := NewInteractionAdminService(bctx, iRepo, data.NewOperationAuditLogRepo(bctx, entClient))
	_, err = iaSvc.PurgeTargetInteractions(ctx, nil)
	require.Error(t, err)
	_, err = iaSvc.PurgeUserInteractions(ctx, nil)
	require.Error(t, err)
	_, err = iaSvc.ResetCounter(ctx, nil)
	require.Error(t, err)

	// 8. FormSubmissionService
	fsSvc := NewFormSubmissionService(bctx, data.NewFormSubmissionRepo(bctx, entClient), nil)
	_, err = fsSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = fsSvc.Get(ctx, &contentV1.GetFormSubmissionRequest{Id: 999999})
	require.Error(t, err)
	_, err = fsSvc.Delete(ctx, &contentV1.DeleteFormSubmissionRequest{Id: 999999})
	require.Error(t, err)

	// 9. FileService & MenuService Count
	fileSvc := NewFileService(bctx, data.NewFileRepoForTest(entClient), nil)
	_, err = fileSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = fileSvc.Update(ctx, nil)
	require.Error(t, err)
	menuSvc := NewMenuService(bctx, data.NewMenuRepo(bctx, entClient))
	_, err = menuSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
}
