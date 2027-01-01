package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestPostRepoListPublishedAndReindex_Phase123(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	ptRepo := NewPostTranslationRepo(bctx, entClient)
	pcRepo := NewPostCategoryRepo(bctx, entClient)
	ptgRepo := NewPostTagRepo(bctx, entClient)
	repo := NewPostRepo(bctx, entClient, ptRepo, pcRepo, ptgRepo)

	_, err := repo.GetReindexDocuments(ctx, 0)
	require.Error(t, err)
	_, err = repo.GetReindexDocuments(ctx, 99999)
	require.Error(t, err)

	// Draft post should be excluded
	draft, err := repo.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Status: contentV1.Post_POST_STATUS_DRAFT.Enum(),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Draft 123")},
			},
		},
	})
	require.NoError(t, err)

	// Published post should be included (regression test for Bug #19: Select missed FieldStatus)
	pub, err := repo.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Status: contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Published 123"), Content: trans.Ptr("Body 123")},
			},
		},
	})
	require.NoError(t, err)

	ids, err := repo.ListPublishedPostIDs(ctx)
	require.NoError(t, err)
	require.Contains(t, ids, pub.GetId())
	require.NotContains(t, ids, draft.GetId())

	// GetReindexDocuments on draft -> nil, nil
	docs, err := repo.GetReindexDocuments(ctx, draft.GetId())
	require.NoError(t, err)
	require.Nil(t, docs)

	// Update published post to tenant_id=7 and verify GetReindexDocuments returns doc
	_, err = entClient.DB().ExecContext(ctx, `UPDATE posts SET tenant_id = ? WHERE id = ?`, 7, pub.GetId())
	require.NoError(t, err)
	docs, err = repo.GetReindexDocuments(ctx, pub.GetId())
	require.NoError(t, err)
	require.Len(t, docs, 1)
	require.Equal(t, int64(7), docs[0].TenantID)
	require.Equal(t, "Published 123", docs[0].Title)
}
