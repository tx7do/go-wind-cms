package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func newPostRepoForTest(t *testing.T) (*PostRepo, *PostTranslationRepo, *CategoryRepo, *TagRepo) {
	t.Helper()
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ptRepo := NewPostTranslationRepo(bctx, entClient)
	pcRepo := NewPostCategoryRepo(bctx, entClient)
	ptgRepo := NewPostTagRepo(bctx, entClient)
	catRepo := NewCategoryRepo(bctx, entClient, NewCategoryTranslationRepo(bctx, entClient))
	tagRepo := NewTagRepo(bctx, entClient, NewTagTranslationRepo(bctx, entClient))
	return NewPostRepo(bctx, entClient, ptRepo, pcRepo, ptgRepo), ptRepo, catRepo, tagRepo
}

func TestPostRepoSqlite_CRUDAndTranslations(t *testing.T) {
	repo, _, catRepo, tagRepo := newPostRepoForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	cat, err := catRepo.Create(ctx, &contentV1.CreateCategoryRequest{
		Data: &contentV1.Category{
			Code:   trans.Ptr("news"),
			Status: contentV1.Category_CATEGORY_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("新闻"), Slug: trans.Ptr("news")},
			},
		},
	})
	require.NoError(t, err)
	require.NotZero(t, cat.GetId())

	tag, err := tagRepo.Create(ctx, &contentV1.CreateTagRequest{
		Data: &contentV1.Tag{
			Code:   trans.Ptr("golang"),
			Status: contentV1.Tag_TAG_STATUS_ACTIVE.Enum(),
			Translations: []*contentV1.TagTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Name: trans.Ptr("Go语言"), Slug: trans.Ptr("golang")},
			},
		},
	})
	require.NoError(t, err)
	require.NotZero(t, tag.GetId())

	// Create post with translation, category, and tag
	created, err := repo.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Code:        trans.Ptr("hello-cms"),
			Status:      contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
			EditorType:  contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			AuthorId:    trans.Ptr(int64(1)),
			CategoryIds: []int64{cat.GetId()},
			TagIds:      []int64{tag.GetId()},
			Translations: []*contentV1.PostTranslation{
				{
					LanguageCode: trans.Ptr("zh-CN"),
					Title:        trans.Ptr("你好 CMS"),
					Slug:         trans.Ptr("hello-cms"),
					Summary:      trans.Ptr("摘要"),
					Content:      trans.Ptr("正文内容"),
				},
			},
		},
	})
	require.NoError(t, err)
	postID := created.GetId()
	require.NotZero(t, postID)

	// IsExist & GetTenantID
	exists, err := repo.IsExist(ctx, postID)
	require.NoError(t, err)
	require.True(t, exists)
	exists, err = repo.IsExist(ctx, 999999)
	require.NoError(t, err)
	require.False(t, exists)

	tid, err := repo.GetTenantID(ctx, postID)
	require.NoError(t, err)
	require.Equal(t, int64(0), tid)

	// Get by id
	got, err := repo.Get(ctx, &contentV1.GetPostRequest{
		QueryBy: &contentV1.GetPostRequest_Id{Id: postID},
		Locale:  trans.Ptr("zh-CN"),
	})
	require.NoError(t, err)
	require.Equal(t, "hello-cms", got.GetCode())

	// Get missing
	_, err = repo.Get(ctx, &contentV1.GetPostRequest{
		QueryBy: &contentV1.GetPostRequest_Id{Id: 999999},
	})
	require.Error(t, err)

	// List
	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())
	require.Len(t, listResp.GetItems(), 1)

	// ListPublishedPostIDs & GetReindexDocuments
	_, err = repo.ListPublishedPostIDs(ctx)
	require.NoError(t, err)

	_, err = repo.GetReindexDocuments(ctx, postID)
	require.NoError(t, err)

	// Update
	_, err = repo.Update(ctx, &contentV1.UpdatePostRequest{
		Id: postID,
		Data: &contentV1.Post{
			Code:   trans.Ptr("hello-cms-updated"),
			Status: contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"code"}},
	})
	require.NoError(t, err)

	// Translation CRUD
	trExists, err := repo.TranslationExists(ctx, postID, "en-US")
	require.NoError(t, err)
	require.False(t, trExists)

	tr, err := repo.CreateTranslation(ctx, &contentV1.CreatePostTranslationRequest{
		PostId: postID,
		Data: &contentV1.PostTranslation{
			LanguageCode: trans.Ptr("en-US"),
			Title:        trans.Ptr("Hello CMS"),
			Slug:         trans.Ptr("hello-cms-en"),
			Content:      trans.Ptr("English body"),
		},
	})
	require.NoError(t, err)
	require.NotZero(t, tr.GetId())

	trExists, err = repo.TranslationExists(ctx, postID, "en-US")
	require.NoError(t, err)
	require.True(t, trExists)

	gotTr, err := repo.GetTranslation(ctx, &contentV1.GetPostRequest{
		QueryBy: &contentV1.GetPostRequest_Id{Id: postID},
		Locale:  trans.Ptr("en-US"),
	})
	require.NoError(t, err)
	require.Equal(t, "Hello CMS", gotTr.GetTitle())

	_, err = repo.UpdateTranslation(ctx, &contentV1.UpdatePostTranslationRequest{
		Id: tr.GetId(),
		Data: &contentV1.PostTranslation{
			PostId:       trans.Ptr(postID),
			LanguageCode: trans.Ptr("en-US"),
			Title:        trans.Ptr("Hello CMS v2"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	})
	require.NoError(t, err)

	trs, err := repo.ListTranslations(ctx, postID)
	require.NoError(t, err)
	require.Len(t, trs, 2)

	require.NoError(t, repo.DeleteTranslation(ctx, &contentV1.DeletePostTranslationRequest{
		QueryBy: &contentV1.DeletePostTranslationRequest_Id{Id: tr.GetId()},
	}))

	// Scheduled post due check
	past := time.Now().Add(-time.Minute)
	sched, err := repo.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Code:        trans.Ptr("scheduled-post"),
			Status:      contentV1.Post_POST_STATUS_SCHEDULED.Enum(),
			PublishTime: timestamppb.New(past),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("定时文章"), Slug: trans.Ptr("scheduled-post")},
			},
		},
	})
	require.NoError(t, err)
	dueIDs, err := repo.ListDueScheduledPostIDs(ctx, time.Now())
	require.NoError(t, err)
	require.Contains(t, dueIDs, sched.GetId())

	// Delete post
	require.NoError(t, repo.Delete(ctx, &contentV1.DeletePostRequest{
		QueryBy: &contentV1.DeletePostRequest_Id{Id: postID},
	}))
	exists, err = repo.IsExist(ctx, postID)
	require.NoError(t, err)
	require.False(t, exists)

	// Nil guards
	_, err = repo.Create(ctx, nil)
	require.Error(t, err)
	_, err = repo.Update(ctx, nil)
	require.Error(t, err)
	require.Error(t, repo.Delete(ctx, nil))
	_, err = repo.Get(ctx, nil)
	require.Error(t, err)
}
