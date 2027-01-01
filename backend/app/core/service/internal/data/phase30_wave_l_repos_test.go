package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	interactionV1 "go-wind-cms/api/gen/go/interaction/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestCategoryRepoTreeAndHelpers_WaveL(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	catTrRepo := NewCategoryTranslationRepo(bctx, entClient)
	repo := NewCategoryRepo(bctx, entClient, catTrRepo)

	// Root category
	root, err := repo.Create(ctx, &contentV1.CreateCategoryRequest{
		Data: &contentV1.Category{
			Code:   trans.Ptr("tech-root"),
			Status: contentV1.Category_CATEGORY_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("技术根"), Slug: trans.Ptr("tech-root")},
				{LanguageCode: trans.Ptr("en-US"), Name: trans.Ptr("Tech Root"), Slug: trans.Ptr("tech-root-en")},
			},
		},
	})
	require.NoError(t, err)
	rootID := root.GetId()

	// Child category
	child, err := repo.Create(ctx, &contentV1.CreateCategoryRequest{
		Data: &contentV1.Category{
			Code:     trans.Ptr("go-child"),
			ParentId: trans.Ptr(rootID),
			Status:   contentV1.Category_CATEGORY_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("Go 语言"), Slug: trans.Ptr("go-child")},
			},
		},
	})
	require.NoError(t, err)
	childID := child.GetId()

	// count
	cnt, err := repo.count(ctx, nil)
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt, 2)

	// FilterViewMask helper
	require.NotNil(t, FilterViewMask([]string{"id", "code"}, &fieldmaskpb.FieldMask{Paths: []string{"id", "code", "translations"}}))

	// Get with children (exercises getCategoryWithChildren & buildCategoryTree)
	gotRoot, err := repo.Get(ctx, &contentV1.GetCategoryRequest{
		QueryBy: &contentV1.GetCategoryRequest_Id{Id: rootID},
	})
	require.NoError(t, err)
	require.Equal(t, rootID, gotRoot.GetId())

	// List with NoPaging (exercises buildCategoryTree)
	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{NoPaging: trans.Ptr(true)})
	require.NoError(t, err)
	require.NotEmpty(t, listResp.GetItems())

	// CleanTranslations in tx
	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, repo.CleanTranslations(ctx, tx, childID))
	require.NoError(t, tx.Commit())

	// Delete child then root
	require.NoError(t, repo.Delete(ctx, &contentV1.DeleteCategoryRequest{QueryBy: &contentV1.DeleteCategoryRequest_Id{Id: childID}}))
	require.NoError(t, repo.Delete(ctx, &contentV1.DeleteCategoryRequest{QueryBy: &contentV1.DeleteCategoryRequest_Id{Id: rootID}}))
}

func TestPostAndInteractionReposDeep_WaveL(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	postRepo := NewPostRepo(bctx, entClient, NewPostTranslationRepo(bctx, entClient), NewPostCategoryRepo(bctx, entClient), NewPostTagRepo(bctx, entClient))
	post, err := postRepo.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Code:       trans.Ptr("wave-l-post"),
			Status:     contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
			EditorType: contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			AuthorId:   trans.Ptr(int64(1)),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("Wave L 文章"), Summary: trans.Ptr("摘要"), Content: trans.Ptr("正文内容")},
			},
		},
	})
	require.NoError(t, err)
	postID := post.GetId()

	// count, GetTenantID, GetReindexDocuments
	cnt, err := postRepo.count(ctx, nil)
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt, 1)

	tid, err := postRepo.GetTenantID(ctx, postID)
	require.NoError(t, err)
	require.Equal(t, int64(0), tid)

	docs, err := postRepo.GetReindexDocuments(ctx, postID)
	require.NoError(t, err)
	_ = docs

	// List with filters & paging
	listResp, err := postRepo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, listResp.GetTotal(), int64(1))

	// InteractionRepo full flow (Like, Watch, GetInteractionStatus, ListWatchedPosts, Unlike, Unwatch, ResetCounter, Purge)
	iRepo := NewInteractionRepo(bctx, entClient)
	_, _, err = iRepo.Like(ctx, 1, interactionV1.TargetType_TARGET_TYPE_POST, postID)
	require.NoError(t, err)
	_, _, err = iRepo.Watch(ctx, 1, postID)
	require.NoError(t, err)

	statusMap, err := iRepo.GetInteractionStatus(ctx, 1, interactionV1.TargetType_TARGET_TYPE_POST, []int64{postID})
	require.NoError(t, err)
	require.True(t, statusMap[postID].GetLiked())
	require.True(t, statusMap[postID].GetWatched())

	watched, err := iRepo.ListWatchedPosts(ctx, 1, postRepo, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, watched.GetTotal(), int64(1))
	require.NotEmpty(t, watched.GetItems())

	_, _, err = iRepo.Unlike(ctx, 1, interactionV1.TargetType_TARGET_TYPE_POST, postID)
	require.NoError(t, err)
	_, _, err = iRepo.Unwatch(ctx, 1, postID)
	require.NoError(t, err)

	viewerCtx := newTenantViewerContext(1, 0)
	_, _ = iRepo.ResetCounter(viewerCtx, interactionV1.TargetType_TARGET_TYPE_POST, postID, interactionV1.CounterMetric_COUNTER_METRIC_LIKE)
	_, _ = iRepo.PurgeTargetInteractions(viewerCtx, interactionV1.TargetType_TARGET_TYPE_POST, postID)

	// CleanTranslations / CleanCategories in tx
	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, postRepo.CleanTranslations(ctx, tx, postID))
	require.NoError(t, postRepo.CleanCategories(ctx, tx, postID))
	require.NoError(t, tx.Commit())
}

func TestInternalMessageCategoryTree_WaveL(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	repo := NewInternalMessageCategoryRepo(bctx, entClient)
	require.NoError(t, repo.Create(ctx, &internalMessageV1.CreateInternalMessageCategoryRequest{
		Data: &internalMessageV1.InternalMessageCategory{Name: trans.Ptr("ParentCat"), Code: trans.Ptr("p_cat"), IsEnabled: trans.Ptr(true)},
	}))
	list, err := repo.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	var pid int64
	for _, it := range list.Items {
		if it.GetCode() == "p_cat" {
			pid = it.GetId()
			break
		}
	}
	require.NotZero(t, pid)

	require.NoError(t, repo.Create(ctx, &internalMessageV1.CreateInternalMessageCategoryRequest{
		Data: &internalMessageV1.InternalMessageCategory{Name: trans.Ptr("ChildCat"), Code: trans.Ptr("c_cat"), ParentId: trans.Ptr(pid), IsEnabled: trans.Ptr(true)},
	}))

	cnt, err := repo.count(ctx, nil)
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt, 2)

	// Self-parent cycle rejected
	err = repo.ensureParentAcyclic(ctx, pid, pid)
	require.Error(t, err)

	// Get parent includes children (exercises getWithChildren + buildTree)
	got, err := repo.Get(ctx, &internalMessageV1.GetInternalMessageCategoryRequest{
		QueryBy: &internalMessageV1.GetInternalMessageCategoryRequest_Id{Id: pid},
	})
	require.NoError(t, err)
	require.NotNil(t, got)
}
