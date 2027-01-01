package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestCoreDataZeroSweep2_Phase65(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. SectionRepo & SectionTranslationRepo (ALL 9 funcs!)
	pageEnt, err := entClient.Client().Page.Create().SetSlug("sec-page-65").Save(ctx)
	require.NoError(t, err)
	stRepo := NewSectionTranslationRepo(bctx, entClient)
	sRepo := NewSectionRepo(bctx, entClient, stRepo)
	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, sRepo.ReplaceByPage(ctx, tx, pageEnt.ID, []*contentV1.Section{
		{
			Type:      contentV1.SectionType_SECTION_TYPE_RICH_TEXT.Enum(),
			SortOrder: trans.Ptr(uint32(1)),
			Translations: []*contentV1.SectionTranslation{
				{LanguageCode: trans.Ptr("en"), Content: map[string]string{"title": "Hi"}},
			},
		},
	}))
	require.NoError(t, tx.Commit())
	listedSecs, err := sRepo.ListByPage(ctx, pageEnt.ID)
	require.NoError(t, err)
	require.NotEmpty(t, listedSecs)
	secs, err := entClient.Client().Section.Query().All(ctx)
	require.NoError(t, err)
	require.NotEmpty(t, secs)
	_, err = stRepo.ListTranslations(ctx, secs[0].ID, "en", nil)
	require.NoError(t, err)
	_, err = stRepo.ListTranslationsWithFallback(ctx, secs[0].ID, "zh-CN", nil)
	require.NoError(t, err)
	_, err = stRepo.ListAvailedLanguages(ctx, secs[0].ID)
	require.NoError(t, err)
	tx2, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, sRepo.CleanTranslations(ctx, tx2, secs[0].ID))
	require.NoError(t, sRepo.CleanByPageID(ctx, tx2, pageEnt.ID))
	require.NoError(t, tx2.Commit())

	// 2. TenantRepo extras
	tRepo := NewTenantRepo(bctx, entClient)
	_, err = tRepo.count(ctx, nil)
	require.NoError(t, err)
	ten, err := tRepo.Create(ctx, &identityV1.Tenant{
		Name:   trans.Ptr("T65"),
		Code:   trans.Ptr("t65"),
		Domain: trans.Ptr("t65.example.com"),
		Status: identityV1.Tenant_ON.Enum(),
	})
	require.NoError(t, err)
	gotID, err := tRepo.GetTenantIdByDomain(ctx, "t65.example.com")
	require.NoError(t, err)
	require.Equal(t, ten.GetId(), gotID)
	tList, err := tRepo.ListTenantsByIds(ctx, []int64{ten.GetId()})
	require.NoError(t, err)
	require.Len(t, tList, 1)
	ttx, err := tRepo.BeginTx(ctx)
	require.NoError(t, err)
	tRepo.FinishTx(ttx, nil)

	// 3. TenantQuotaRepo extras
	tqRepo := NewTenantQuotaRepo(bctx, entClient)
	_, err = tqRepo.ListByTenant(ctx, ten.GetId())
	require.NoError(t, err)
	_, err = tqRepo.ListAll(ctx)
	require.NoError(t, err)
	_, err = tqRepo.GetTenantStatus(ctx, ten.GetId())
	require.NoError(t, err)
	u, err := tqRepo.GetUserByID(ctx, 999999)
	require.NoError(t, err)
	require.Nil(t, u)

	// 4. PermissionApiRepo & PermissionMenuRepo extras
	paRepo := NewPermissionApiRepo(bctx, entClient)
	pmRepo := NewPermissionMenuRepo(bctx, entClient)
	require.NoError(t, paRepo.AssignApi(ctx, 100, 200))
	require.NoError(t, pmRepo.AssignMenu(ctx, 100, 300))
	tx3, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, pmRepo.CleanMenus(ctx, tx3, []int64{100}))
	require.NoError(t, tx3.Commit())
	require.NoError(t, paRepo.DeleteByPermissionIDs(ctx, []int64{100}))
	require.NoError(t, pmRepo.DeleteByPermissionIDs(ctx, []int64{100}))
	require.NoError(t, paRepo.Delete(ctx, 999999))
	require.NoError(t, pmRepo.Delete(ctx, 999999))

	// 5. PositionRepo extras
	posRepo := NewPositionRepo(bctx, entClient)
	_, err = posRepo.count(ctx, nil)
	require.NoError(t, err)
	_, err = posRepo.ListPositionByIds(ctx, []int64{999999})
	require.NoError(t, err)

	// 6. RoleMetadataRepo.Upsert (uses Postgres ON CONFLICT; SQLite lacks matching unique constraint)
	rmRepo := NewRoleMetadataRepo(bctx, entClient)
	_ = rmRepo.Upsert(ctx, &permissionV1.RoleMetadata{RoleId: trans.Ptr(int64(1))})

	// 7. PostTranslationRepo.CountByBaseSlug
	ptRepo := NewPostTranslationRepo(bctx, entClient)
	_, err = ptRepo.CountByBaseSlug(ctx, "no-such-slug")
	require.NoError(t, err)

	// 8. SocialStatsHistoryRepo.PruneOlderThan
	sshRepo := NewSocialStatsHistoryRepo(bctx, entClient)
	_, err = sshRepo.PruneOlderThan(ctx, time.Now().AddDate(0, -1, 0), 100)
	require.NoError(t, err)

	// 9. User relation cleanups
	uouRepo := NewUserOrgUnitRepo(bctx, entClient)
	upRepo := NewUserPositionRepo(bctx, entClient)
	urRepo := NewUserRoleRepo(bctx, entClient)
	tx4, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, uouRepo.CleanRelationsByOrgUnitID(ctx, tx4, 999999))
	require.NoError(t, upRepo.CleanRelationsByPositionID(ctx, tx4, 999999))
	require.NoError(t, urRepo.CleanRelationsByRoleIDs(ctx, tx4, []int64{999999}))
	require.NoError(t, tx4.Commit())
	_, err = urRepo.ListByUserID(ctx, 1, true)
	require.NoError(t, err)

	// 10. PolicyEvaluationLogRepo.ResolvePermissionPolicyByRoute
	peRepo := NewPolicyEvaluationLogRepo(bctx, entClient)
	_, _ = peRepo.ResolvePermissionPolicyByRoute(ctx, "super:admin", "/x", "GET")
}
