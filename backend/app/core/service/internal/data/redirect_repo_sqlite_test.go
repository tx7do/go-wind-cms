package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestRedirectRepoSqlite_CRUD(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewRedirectRepo(testBootstrapContext(), entClient)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &contentV1.Redirect{
		FromPath:    trans.Ptr("/old-path"),
		ToUrl:       trans.Ptr("/new-path"),
		StatusCode:  trans.Ptr(uint32(301)),
		Enabled:     trans.Ptr(true),
		Description: trans.Ptr("legacy route"),
	})
	require.NoError(t, err)
	require.NotZero(t, created.GetId())

	got, err := repo.Get(ctx, created.GetId())
	require.NoError(t, err)
	require.Equal(t, "/old-path", got.GetFromPath())

	items, total, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Len(t, items, 1)

	enabled, err := repo.ListEnabled(ctx)
	require.NoError(t, err)
	require.Len(t, enabled, 1)

	updated, err := repo.Update(ctx, created.GetId(), &contentV1.Redirect{
		FromPath:   trans.Ptr("/old-path-2"),
		ToUrl:      trans.Ptr("/new-path-2"),
		StatusCode: trans.Ptr(uint32(302)),
		Enabled:    trans.Ptr(false),
	})
	require.NoError(t, err)
	require.Equal(t, "/new-path-2", updated.GetToUrl())

	enabled, err = repo.ListEnabled(ctx)
	require.NoError(t, err)
	require.Empty(t, enabled)

	require.NoError(t, repo.Delete(ctx, created.GetId()))
	_, err = repo.Get(ctx, created.GetId())
	require.Error(t, err)
}
