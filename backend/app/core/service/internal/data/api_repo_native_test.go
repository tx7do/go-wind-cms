package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestApiRepoNativeSqlite_CRUDAndSync(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewApiRepo(testBootstrapContext(), entClient)
	ctx := enttest.NewSystemContext(context.Background())

	// Create
	err := repo.Create(ctx, &permissionV1.CreateApiRequest{
		Data: &permissionV1.Api{
			Operation: trans.Ptr("PostService.List"),
			Path:      trans.Ptr("/admin/v1/posts"),
			Method:    trans.Ptr("GET"),
			Module:    trans.Ptr("content"),
			Scope:     permissionV1.Api_ADMIN.Enum(),
			Status:    permissionV1.Api_ON.Enum(),
		},
	})
	require.NoError(t, err)

	cnt, err := repo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), cnt.GetCount())

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())
	apiID := listResp.GetItems()[0].GetId()

	exists, err := repo.IsExist(ctx, apiID)
	require.NoError(t, err)
	require.True(t, exists)

	got, err := repo.Get(ctx, &permissionV1.GetApiRequest{
		QueryBy: &permissionV1.GetApiRequest_Id{Id: apiID},
	})
	require.NoError(t, err)
	require.Equal(t, "/admin/v1/posts", got.GetPath())

	byEp, err := repo.GetApiByEndpoint(ctx, "/admin/v1/posts", "GET")
	require.NoError(t, err)
	require.Equal(t, apiID, byEp.GetId())

	byIDs, err := repo.GetApiByIDs(ctx, []int64{apiID})
	require.NoError(t, err)
	require.Len(t, byIDs, 1)

	err = repo.Update(ctx, &permissionV1.UpdateApiRequest{
		Id:         apiID,
		Data:       &permissionV1.Api{Description: trans.Ptr("List posts")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"description"}},
	})
	require.NoError(t, err)

	// BatchCreate & SyncApis
	err = repo.BatchCreate(ctx, []*permissionV1.Api{
		{
			Operation: trans.Ptr("TagService.List"),
			Path:      trans.Ptr("/admin/v1/tags"),
			Method:    trans.Ptr("GET"),
			Module:    trans.Ptr("content"),
			Scope:     permissionV1.Api_ADMIN.Enum(),
			Status:    permissionV1.Api_ON.Enum(),
		},
	})
	require.NoError(t, err)

	err = repo.SyncApis(ctx, []*permissionV1.Api{
		{
			Operation: trans.Ptr("PostService.List"),
			Path:      trans.Ptr("/admin/v1/posts"),
			Method:    trans.Ptr("GET"),
			Module:    trans.Ptr("content"),
			Scope:     permissionV1.Api_ADMIN.Enum(),
			Status:    permissionV1.Api_ON.Enum(),
		},
		{
			Operation: trans.Ptr("PageService.List"),
			Path:      trans.Ptr("/admin/v1/pages"),
			Method:    trans.Ptr("GET"),
			Module:    trans.Ptr("content"),
			Scope:     permissionV1.Api_ADMIN.Enum(),
			Status:    permissionV1.Api_ON.Enum(),
		},
	})
	require.NoError(t, err)

	// Delete & Truncate
	err = repo.Delete(ctx, &permissionV1.DeleteApiRequest{
		QueryBy: &permissionV1.DeleteApiRequest_Id{Id: apiID},
	})
	require.NoError(t, err)

	require.NoError(t, repo.Truncate(ctx))
	cnt, err = repo.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(0), cnt.GetCount())

	// Nil guards
	require.Error(t, repo.Create(ctx, nil))
	require.Error(t, repo.Update(ctx, nil))
	require.Error(t, repo.Delete(ctx, nil))
	_, err = repo.Get(ctx, nil)
	require.Error(t, err)
}
