package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestCoreDataZeroSweep_Phase64(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. DataAccessAuditLogRepo (ALL 7 funcs)
	daRepo := NewDataAccessAuditLogRepo(bctx, entClient)
	require.NoError(t, daRepo.Create(ctx, &auditV1.CreateDataAccessAuditLogRequest{
		Data: &auditV1.DataAccessAuditLog{
			TableName: trans.Ptr("posts"),
			UserId:    trans.Ptr(int64(1)),
		},
	}))
	daCnt, err := daRepo.Count(ctx, nil)
	require.NoError(t, err)
	require.GreaterOrEqual(t, daCnt, 1)
	daList, err := daRepo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, daList.GetTotal(), int64(1))
	daID := daList.GetItems()[0].GetId()
	exist, err := daRepo.IsExist(ctx, daID)
	require.NoError(t, err)
	require.True(t, exist)
	gotDA, err := daRepo.Get(ctx, &auditV1.GetDataAccessAuditLogRequest{QueryBy: &auditV1.GetDataAccessAuditLogRequest_Id{Id: daID}})
	require.NoError(t, err)
	require.Equal(t, daID, gotDA.GetId())

	// 2. ConfigRepo.SeedDefaults
	cfgRepo := NewConfigRepoForTest(entClient)
	require.NoError(t, cfgRepo.SeedDefaults(ctx, nil))

	// 3. NewPasswordCrypto
	pc := NewPasswordCrypto()
	require.NotNil(t, pc)

	// 4. BackupRepo / AuditRetentionRepo IsConfigured
	bRepo := NewBackupRepo(bctx, entClient)
	require.True(t, bRepo.IsConfigured())
	arRepo := NewAuditLogRetentionRepo(bctx, entClient)
	require.True(t, arRepo.IsConfigured())

	// 5. AiUsageLogRepo MonthStats / MonthBreakdown & AiMessageRepo.Count
	uRepo := NewAiUsageLogRepo(bctx, entClient)
	now := time.Now()
	_, _, err = uRepo.MonthStats(ctx, 1, now.AddDate(0, -1, 0))
	require.NoError(t, err)
	_, err = uRepo.MonthBreakdown(ctx, 1, now.AddDate(0, -1, 0))
	require.NoError(t, err)
	amRepo := NewAiMessageRepo(bctx, entClient)
	_, err = amRepo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)

	// 6. LanguageRepo HasAny / count
	langRepo := NewLanguageRepo(bctx, entClient)
	_, err = langRepo.HasAny(ctx)
	require.NoError(t, err)
	_, err = langRepo.count(ctx, nil)
	require.NoError(t, err)

	// 7. Count helpers across 6 repos
	_, err = NewCommentRepo(bctx, entClient).count(ctx, nil)
	require.NoError(t, err)
	_, err = NewMediaAssetRepo(bctx, entClient, NewMediaVariantRepo(bctx, entClient)).count(ctx, nil)
	require.NoError(t, err)
	_, err = NewNavigationRepo(bctx, entClient, NewNavigationItemRepo(bctx, entClient)).count(ctx, nil)
	require.NoError(t, err)
	deRepo := NewDictEntryRepo(bctx, entClient, NewDictEntryI18nRepo(bctx, entClient))
	_, err = deRepo.Count(ctx, nil)
	require.NoError(t, err)
	_, err = NewDictTypeRepo(bctx, entClient, deRepo).count(ctx, nil)
	require.NoError(t, err)
	fRepo := NewFileRepoForTest(entClient)
	_, err = fRepo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = fRepo.count(ctx, nil)
	require.NoError(t, err)

	// 8. MonitorAlertRuleRepo List / ListEnabled
	maRepo := NewMonitorAlertRuleRepo(bctx, entClient)
	_, err = maRepo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = maRepo.ListEnabled(ctx)
	require.NoError(t, err)

	// 9. MenuRepo.buildMenuTree
	mRepo := NewMenuRepo(bctx, entClient)
	mt := mRepo.buildMenuTree([]*permissionV1.Menu{
		{Id: trans.Ptr(int64(1)), Name: trans.Ptr("Root")},
		{Id: trans.Ptr(int64(2)), ParentId: trans.Ptr(int64(1)), Name: trans.Ptr("Child")},
	}, 0)
	require.Len(t, mt, 1)
	require.Len(t, mt[0].GetChildren(), 1)

	// 10. FormSubmissionRepo.condValueUint & PermissionApiRepo.CleanApis
	_, _ = condValueUint("42")
	paRepo := NewPermissionApiRepo(bctx, entClient)
	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, paRepo.CleanApis(ctx, tx, []int64{999999}))
	require.NoError(t, tx.Commit())

	// 11. FlowRepo ListEnabledForEvent / ListEnabledCronRules
	flRepo := NewFlowRepo(bctx, entClient)
	_, err = flRepo.ListEnabledForEvent(ctx, 1, "post.published")
	require.NoError(t, err)
	_, err = flRepo.ListEnabledCronRules(ctx)
	require.NoError(t, err)
}
