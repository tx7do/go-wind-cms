package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestTranslationReposUpsertAndSlugCount_WaveO(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// CategoryTranslationRepo
	ctRepo := NewCategoryTranslationRepo(bctx, entClient)
	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	err = ctRepo.UpsertTranslations(ctx, tx, 10, []*contentV1.CategoryTranslation{
		{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("技术"), Slug: trans.Ptr("tech")},
		{LanguageCode: trans.Ptr("en-US"), Name: trans.Ptr("Tech"), Slug: trans.Ptr("tech-en")},
	})
	require.NoError(t, err)
	require.NoError(t, tx.Commit())

	cnt, err := ctRepo.CountByBaseSlug(ctx, "tech")
	require.NoError(t, err)
	require.GreaterOrEqual(t, int64(cnt), int64(1))

	// PageTranslationRepo
	ptRepo := NewPageTranslationRepo(bctx, entClient)
	tx2, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	err = ptRepo.UpsertTranslations(ctx, tx2, 20, []*contentV1.PageTranslation{
		{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("关于"), Slug: trans.Ptr("about")},
	})
	require.NoError(t, err)
	require.NoError(t, tx2.Commit())

	pCnt, err := ptRepo.CountByBaseSlug(ctx, "about")
	require.NoError(t, err)
	require.GreaterOrEqual(t, int64(pCnt), int64(1))

	// TagTranslationRepo
	ttRepo := NewTagTranslationRepo(bctx, entClient)
	tx3, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	err = ttRepo.UpsertTranslations(ctx, tx3, 30, []*contentV1.TagTranslation{
		{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("GoLang"), Slug: trans.Ptr("golang")},
	})
	require.NoError(t, err)
	require.NoError(t, tx3.Commit())

	tCnt, err := ttRepo.CountByBaseSlug(ctx, "golang")
	require.NoError(t, err)
	require.GreaterOrEqual(t, int64(tCnt), int64(1))
}

func TestMembershipRepoDeep_WaveO(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	mRepo := NewMembershipRepo(bctx, entClient, NewMembershipRoleRepo(bctx, entClient), NewMembershipPositionRepo(bctx, entClient), NewMembershipOrgUnitRepo(bctx, entClient))

	// Create membership
	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	m, err := mRepo.createMembership(ctx, tx, &identityV1.Membership{
		UserId:    trans.Ptr(int64(77)),
		TenantId:  trans.Ptr(int64(8)),
		Status:    identityV1.Membership_ACTIVE.Enum(),
		IsPrimary: trans.Ptr(true),
	})
	require.NoError(t, err)
	require.NoError(t, tx.Commit())
	require.NotNil(t, m)

	// Lookups
	got, err := mRepo.GetMembershipByUserTenant(ctx, 77)
	require.NoError(t, err)
	require.Equal(t, int64(77), got.GetUserId())

	active, err := mRepo.GetUserActiveMemberships(ctx, 77)
	require.NoError(t, err)
	require.NotEmpty(t, active)

	// SetUserRoleID
	require.NoError(t, mRepo.SetUserRoleID(ctx, 77, 99))
}

func TestAiKnowledgeRepoHelpers_WaveO(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	repo := NewAiKnowledgeRepo(bctx, entClient)
	refs, err := repo.ListChunkRefsByBase(ctx, 1)
	require.NoError(t, err)
	require.Empty(t, refs)
}
