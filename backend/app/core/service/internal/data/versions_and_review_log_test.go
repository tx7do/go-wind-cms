package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestVersionsAndReviewLogNativeSqlite(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// PostVersionRepo
	pvRepo := NewPostVersionRepo(bctx, entClient)
	v1, err := pvRepo.CreateSnapshot(ctx, 101, &contentV1.Post{
		Code: trans.Ptr("post-101"),
		Translations: []*contentV1.PostTranslation{
			{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("v1")},
		},
	}, "initial")
	require.NoError(t, err)
	require.Equal(t, uint32(1), v1)

	v2, err := pvRepo.CreateSnapshot(ctx, 101, &contentV1.Post{
		Code: trans.Ptr("post-101"),
		Translations: []*contentV1.PostTranslation{
			{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("v2")},
		},
	}, "update")
	require.NoError(t, err)
	require.Equal(t, uint32(2), v2)

	pvList, err := pvRepo.ListByPost(ctx, 101)
	require.NoError(t, err)
	require.Len(t, pvList, 2)

	pvGot, err := pvRepo.Get(ctx, pvList[0].GetId())
	require.NoError(t, err)
	require.Equal(t, pvList[0].GetId(), pvGot.GetId())

	// PageVersionRepo
	pgvRepo := NewPageVersionRepo(bctx, entClient)
	pg1, err := pgvRepo.CreateSnapshot(ctx, 202, &contentV1.Page{
		Slug: trans.Ptr("page-202"),
	}, "initial page")
	require.NoError(t, err)
	require.Equal(t, uint32(1), pg1)

	pgvList, err := pgvRepo.ListByPage(ctx, 202)
	require.NoError(t, err)
	require.Len(t, pgvList, 1)

	pgvGot, err := pgvRepo.Get(ctx, pgvList[0].GetId())
	require.NoError(t, err)
	require.Equal(t, pgvList[0].GetId(), pgvGot.GetId())

	// ReviewLogRepo
	rlRepo := NewReviewLogRepo(bctx, entClient)
	require.NoError(t, rlRepo.Create(ctx, "post", 101, "SUBMIT", 1, "ready for review", 10, 0))
	require.NoError(t, rlRepo.Create(ctx, "post", 101, "APPROVE", 2, "looks good", 20, 0))

	lvl, err := rlRepo.CurrentLevel(ctx, "post", 101)
	require.NoError(t, err)
	require.Equal(t, uint32(2), lvl)

	logs, err := rlRepo.ListByEntity(ctx, "post", 101)
	require.NoError(t, err)
	require.Len(t, logs, 2)
}
