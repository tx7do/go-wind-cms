package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	commentV1 "go-wind-cms/api/gen/go/comment/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestCommentRepoSqlite_CRUDAndTree(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewCommentRepo(testBootstrapContext(), entClient)
	ctx := enttest.NewSystemContext(context.Background())

	root, err := repo.Create(ctx, &commentV1.CreateCommentRequest{
		Data: &commentV1.Comment{
			ContentType: commentV1.Comment_CONTENT_TYPE_POST.Enum(),
			ObjectId:    trans.Ptr(int64(10)),
			Content:     trans.Ptr("Great article!"),
			AuthorName:  trans.Ptr("Alice"),
			AuthorType:  commentV1.Comment_AUTHOR_TYPE_GUEST.Enum(),
		},
	})
	require.NoError(t, err)
	rootID := root.GetId()
	require.NotZero(t, rootID)

	exists, err := repo.IsExist(ctx, rootID)
	require.NoError(t, err)
	require.True(t, exists)
	exists, err = repo.IsExist(ctx, 999999)
	require.NoError(t, err)
	require.False(t, exists)

	got, err := repo.Get(ctx, &commentV1.GetCommentRequest{
		Id: rootID,
	})
	require.NoError(t, err)
	require.Equal(t, "Great article!", got.GetContent())

	cnt, err := repo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, 1, cnt)

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	}, true)
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	listFlat, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	}, false)
	require.NoError(t, err)
	require.Len(t, listFlat.GetItems(), 1)

	_, err = repo.Update(ctx, &commentV1.UpdateCommentRequest{
		Id: rootID,
		Data: &commentV1.Comment{
			Content: trans.Ptr("Updated comment"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"content"}},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Delete(ctx, &commentV1.DeleteCommentRequest{
		QueryBy: &commentV1.DeleteCommentRequest_Id{Id: rootID},
	}))

	// Nil guards
	_, err = repo.Create(ctx, nil)
	require.Error(t, err)
	_, err = repo.Update(ctx, nil)
	require.Error(t, err)
	_, err = repo.Get(ctx, nil)
	require.Error(t, err)
}
