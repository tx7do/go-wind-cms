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

func TestSiteRepoSqlite_CRUDAndDomain(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewSiteRepo(testBootstrapContext(), entClient)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &siteV1.CreateSiteRequest{
		Data: &siteV1.Site{
			Name:          trans.Ptr("Main Site"),
			Slug:          trans.Ptr("main-site"),
			Domain:        trans.Ptr("example.com"),
			DefaultLocale: trans.Ptr("zh-CN"),
			Status:        siteV1.Site_SITE_STATUS_ACTIVE.Enum(),
		},
	})
	require.NoError(t, err)
	siteID := created.GetId()
	require.NotZero(t, siteID)

	exists, err := repo.IsExist(ctx, siteID)
	require.NoError(t, err)
	require.True(t, exists)
	exists, err = repo.IsExist(ctx, 999999)
	require.NoError(t, err)
	require.False(t, exists)

	got, err := repo.Get(ctx, &siteV1.GetSiteRequest{
		Id: siteID,
	})
	require.NoError(t, err)
	require.Equal(t, "Main Site", got.GetName())

	byDomain, err := repo.GetByDomain(ctx, &siteV1.GetSiteByDomainRequest{
		Domain: "example.com",
	})
	require.NoError(t, err)
	require.Equal(t, siteID, byDomain.GetId())

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	_, err = repo.Update(ctx, &siteV1.UpdateSiteRequest{
		Id: siteID,
		Data: &siteV1.Site{
			Name: trans.Ptr("Main Site v2"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	deleted, err := repo.Delete(ctx, &siteV1.DeleteSiteRequest{
		QueryBy: &siteV1.DeleteSiteRequest_Id{Id: siteID},
	})
	require.NoError(t, err)
	require.True(t, deleted)

	// Nil guards
	_, err = repo.Create(ctx, nil)
	require.Error(t, err)
	_, err = repo.Update(ctx, nil)
	require.Error(t, err)
	_, err = repo.Get(ctx, nil)
	require.Error(t, err)
}
