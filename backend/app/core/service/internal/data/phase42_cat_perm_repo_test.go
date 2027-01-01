package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestCategoryAndPermissionRepos_Phase42Deep(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// CategoryRepo
	catRepo := NewCategoryRepo(bctx, entClient, NewCategoryTranslationRepo(bctx, entClient))
	parent, err := catRepo.Create(ctx, &contentV1.CreateCategoryRequest{
		Data: &contentV1.Category{
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Parent Cat"), Slug: trans.Ptr("parent-cat-42")},
			},
		},
	})
	require.NoError(t, err)
	child, err := catRepo.Create(ctx, &contentV1.CreateCategoryRequest{
		Data: &contentV1.Category{
			ParentId: parent.Id,
			Translations: []*contentV1.CategoryTranslation{
				{LanguageCode: trans.Ptr("en"), Name: trans.Ptr("Child Cat"), Slug: trans.Ptr("child-cat-42")},
			},
		},
	})
	require.NoError(t, err)

	// buildCategoryTree
	tree := catRepo.buildCategoryTree([]*contentV1.Category{
		{Id: parent.Id},
		{Id: child.Id, ParentId: parent.Id},
	}, 0)
	require.Len(t, tree, 1)
	require.Len(t, tree[0].GetChildren(), 1)

	// getCategoryWithChildren + Get
	gotWithKids, err := catRepo.getCategoryWithChildren(ctx, parent.GetId(), "", nil, nil)
	require.NoError(t, err)
	require.Len(t, gotWithKids.GetChildren(), 1)

	got, err := catRepo.Get(ctx, &contentV1.GetCategoryRequest{
		QueryBy: &contentV1.GetCategoryRequest_Id{Id: parent.GetId()},
	})
	require.NoError(t, err)
	require.Equal(t, parent.GetId(), got.GetId())

	exists, err := catRepo.IsExist(ctx, parent.GetId())
	require.NoError(t, err)
	require.True(t, exists)

	// PermissionRepo
	permRepo := NewPermissionRepo(bctx, entClient, NewPermissionApiRepo(bctx, entClient), NewPermissionMenuRepo(bctx, entClient), NewRolePermissionRepo(bctx, entClient))

	// clearFilterExprByFieldNames
	expr := &paginationV1.FilterExpr{
		Conditions: []*paginationV1.FilterCondition{
			{Field: "group_id"},
			{Field: "code"},
		},
		Groups: []*paginationV1.FilterExpr{
			{
				Conditions: []*paginationV1.FilterCondition{
					{Field: "group_id"},
				},
			},
		},
	}
	clearFilterExprByFieldNames(nil, "group_id")
	clearFilterExprByFieldNames(expr, "group_id")
	require.Len(t, expr.GetConditions(), 1)
	require.Empty(t, expr.GetGroups()[0].GetConditions())

	// Create + ListPermissionResources
	err = permRepo.Create(ctx, &permissionV1.CreatePermissionRequest{
		Data: &permissionV1.Permission{
			Name:   trans.Ptr("P42"),
			Code:   trans.Ptr("p42:read"),
			Status: permissionV1.Permission_ON.Enum(),
		},
	})
	require.NoError(t, err)
	pEnt, err := entClient.Client().Permission.Query().First(ctx)
	require.NoError(t, err)

	_, err = permRepo.ListPermissionResources(ctx, &permissionV1.ListPermissionResourcesRequest{})
	require.Error(t, err)

	resResp, err := permRepo.ListPermissionResources(ctx, &permissionV1.ListPermissionResourcesRequest{
		PermissionIds: []int64{pEnt.ID},
		ResourceTypes: []permissionV1.ListPermissionResourcesRequest_ResourceType{
			permissionV1.ListPermissionResourcesRequest_API,
			permissionV1.ListPermissionResourcesRequest_MENU,
		},
	})
	require.NoError(t, err)
	require.NotNil(t, resResp.GetResources())

	// Truncate
	require.NoError(t, permRepo.Truncate(ctx))
	cnt, err := permRepo.Count(ctx, nil)
	require.NoError(t, err)
	require.Equal(t, int64(0), cnt.GetCount())
}
