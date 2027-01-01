package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/genproto/protobuf/field_mask"

	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestMenuRepoNativeSqlite_CRUDAndTree(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	repo := NewMenuRepo(bctx, entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// Create root menu
	err := repo.Create(ctx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			Name:      trans.Ptr("DashboardRoot"),
			Path:      trans.Ptr("/dashboard"),
			Component: trans.Ptr("BasicLayout"),
			Type:      permissionV1.Menu_CATALOG.Enum(),
			Status:    permissionV1.Menu_ON.Enum(),
			Meta: &permissionV1.MenuMeta{
				Title:       trans.Ptr("Dashboard"),
				Icon:        trans.Ptr("mdi:view-dashboard"),
				Order:       trans.Ptr(int32(1)),
				HideInMenu:  trans.Ptr(false),
				KeepAlive:   trans.Ptr(true),
				AffixTab:    trans.Ptr(true),
				IgnoreAccess: trans.Ptr(false),
			},
		},
	})
	require.NoError(t, err)

	// List flat & count
	cnt, err := repo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt, 1)

	flatResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(100)),
	}, false)
	require.NoError(t, err)
	require.NotEmpty(t, flatResp.Items)

	var rootID int64
	for _, m := range flatResp.Items {
		if m.GetName() == "DashboardRoot" {
			rootID = m.GetId()
			break
		}
	}
	require.NotZero(t, rootID)

	// IsExist & Get
	exists, err := repo.IsExist(ctx, rootID)
	require.NoError(t, err)
	require.True(t, exists)

	got, err := repo.Get(ctx, &permissionV1.GetMenuRequest{
		QueryBy: &permissionV1.GetMenuRequest_Id{Id: rootID},
	})
	require.NoError(t, err)
	require.Equal(t, "DashboardRoot", got.GetName())

	// Create child menu
	err = repo.Create(ctx, &permissionV1.CreateMenuRequest{
		Data: &permissionV1.Menu{
			ParentId:  trans.Ptr(rootID),
			Name:      trans.Ptr("AnalyticsChild"),
			Path:      trans.Ptr("/dashboard/analytics"),
			Component: trans.Ptr("views/dashboard/analytics"),
			Type:      permissionV1.Menu_MENU.Enum(),
			Status:    permissionV1.Menu_ON.Enum(),
		},
	})
	require.NoError(t, err)

	// List tree travel
	treeResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(100)),
	}, true)
	require.NoError(t, err)
	var foundRoot *permissionV1.Menu
	for _, m := range treeResp.Items {
		if m.GetId() == rootID {
			foundRoot = m
			break
		}
	}
	require.NotNil(t, foundRoot)
	require.NotEmpty(t, foundRoot.GetChildren())

	// Update name (note: partial meta.* updates use Postgres JSONB cast syntax not supported by SQLite)
	err = repo.Update(ctx, &permissionV1.UpdateMenuRequest{
		Id: rootID,
		Data: &permissionV1.Menu{
			Name: trans.Ptr("DashboardRootV2"),
		},
		UpdateMask: &field_mask.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	// Delete child then root
	childID := foundRoot.GetChildren()[0].GetId()
	err = repo.Delete(ctx, &permissionV1.DeleteMenuRequest{QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: childID}})
	require.NoError(t, err)
	err = repo.Delete(ctx, &permissionV1.DeleteMenuRequest{QueryBy: &permissionV1.DeleteMenuRequest_Id{Id: rootID}})
	require.NoError(t, err)

	exists, err = repo.IsExist(ctx, rootID)
	require.NoError(t, err)
	require.False(t, exists)
}

func TestSearchRepoNative_NilClientAndHelpers(t *testing.T) {
	bctx := testBootstrapContext()
	repo := NewSearchRepo(bctx, nil)
	ctx := context.Background()

	require.Error(t, repo.EnsureIndexTemplate(ctx))
	require.Error(t, repo.IndexPost(ctx, &PostDocument{TenantID: "1", PostID: "10", Title: "hello"}))
	require.Error(t, repo.DeletePost(ctx, 10))
	_, err := repo.SearchPosts(ctx, "go", 1, "zh-CN", "published", 1, 10)
	require.Error(t, err)
	_, err = repo.SearchPostsExpanded(ctx, "go", []string{"golang"}, 1, "zh-CN", "published", 1, 10)
	require.Error(t, err)
	_, err = repo.SuggestPostTitles(ctx, "go", 1, "zh-CN", 5)
	require.Error(t, err)

	// collectHighlightFragments
	frags := collectHighlightFragments(map[string][]string{
		"title":   {"<mark>Go</mark> CMS"},
		"summary": {"fast <mark>Go</mark> backend"},
	})
	require.Len(t, frags, 2)
	require.Empty(t, collectHighlightFragments(nil))
}
