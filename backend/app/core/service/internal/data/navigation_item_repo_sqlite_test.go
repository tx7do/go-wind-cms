package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestNavigationItemRepoSqlite_CRUDAndTree(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewNavigationItemRepo(testBootstrapContext(), entClient)
	ctx := enttest.NewSystemContext(context.Background())

	const navID = int64(1)
	root, err := repo.Create(ctx, &siteV1.NavigationItem{
		NavigationId: trans.Ptr(navID),
		Title:        trans.Ptr("Home"),
		Url:          trans.Ptr("/"),
		LinkType:     siteV1.NavigationItem_LINK_TYPE_CUSTOM.Enum(),
		SortOrder:    trans.Ptr(uint32(1)),
	})
	require.NoError(t, err)
	require.NotZero(t, root.GetId())

	child, err := repo.Create(ctx, &siteV1.NavigationItem{
		NavigationId: trans.Ptr(navID),
		ParentId:     trans.Ptr(root.GetId()),
		Title:        trans.Ptr("About"),
		Url:          trans.Ptr("/about"),
		LinkType:     siteV1.NavigationItem_LINK_TYPE_CUSTOM.Enum(),
		SortOrder:    trans.Ptr(uint32(2)),
	})
	require.NoError(t, err)
	require.NotZero(t, child.GetId())

	exists, err := repo.IsExist(ctx, navID)
	require.NoError(t, err)
	require.True(t, exists)

	got, err := repo.Get(ctx, &siteV1.GetNavigationItemRequest{
		QueryBy: &siteV1.GetNavigationItemRequest_Id{Id: root.GetId()},
	})
	require.NoError(t, err)
	require.Equal(t, "Home", got.GetTitle())

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.GreaterOrEqual(t, listResp.GetTotal(), int64(1))

	tree, err := repo.ListItems(ctx, navID, true)
	require.NoError(t, err)
	require.Len(t, tree, 1)

	flat, err := repo.ListItems(ctx, navID, false)
	require.NoError(t, err)
	require.Len(t, flat, 2)

	_, err = repo.Update(ctx, &siteV1.UpdateNavigationItemRequest{
		Id: root.GetId(),
		Data: &siteV1.NavigationItem{
			Title: trans.Ptr("Homepage"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	})
	require.NoError(t, err)

	// Note: Upsert uses ON CONFLICT against a composite unique constraint not materialized in SQLite schema.

	require.NoError(t, repo.Delete(ctx, &siteV1.DeleteNavigationItemRequest{
		QueryBy: &siteV1.DeleteNavigationItemRequest_Id{Id: child.GetId()},
	}))

	// Nil guards
	_, err = repo.Create(ctx, nil)
	require.Error(t, err)
	_, err = repo.Update(ctx, nil)
	require.Error(t, err)
	require.Error(t, repo.Delete(ctx, nil))
}
