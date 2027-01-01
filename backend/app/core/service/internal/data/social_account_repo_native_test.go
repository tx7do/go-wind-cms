package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestSocialAccountRepoNativeSqlite_CRUD(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	repo := NewSocialAccountRepo(testBootstrapContext(), entClient)
	ctx := enttest.NewSystemContext(context.Background())

	created, err := repo.Create(ctx, &socialV1.CreateSocialAccountRequest{
		Data: &socialV1.SocialAccount{
			Platform:    socialV1.Platform_PLATFORM_MASTODON.Enum(),
			Name:        trans.Ptr("Official Mastodon"),
			Handle:      trans.Ptr("@cms@mastodon.social"),
			Credentials: trans.Ptr(`{"token":"abc"}`),
			IsEnabled:   trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	id := created.GetId()
	require.NotZero(t, id)

	got, err := repo.Get(ctx, &socialV1.GetSocialAccountRequest{
		Id: id,
	})
	require.NoError(t, err)
	require.Equal(t, "Official Mastodon", got.GetName())
	// Note: SocialAccountRepo.Get returns raw credentials for internal publisher use; service/BFF scrubs before HTTP output.

	byID, err := repo.GetByID(ctx, id)
	require.NoError(t, err)
	require.Equal(t, id, byID.GetId())

	listResp, err := repo.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())

	enabled, err := repo.ListEnabledByPlatforms(ctx, []socialV1.Platform{socialV1.Platform_PLATFORM_MASTODON})
	require.NoError(t, err)
	require.Len(t, enabled, 1)

	enabledTenant, err := repo.ListEnabledAccountsWithTenant(ctx, []socialV1.Platform{socialV1.Platform_PLATFORM_MASTODON})
	require.NoError(t, err)
	require.Len(t, enabledTenant, 1)

	_, err = repo.Update(ctx, &socialV1.UpdateSocialAccountRequest{
		Id:         id,
		Data:       &socialV1.SocialAccount{Name: trans.Ptr("Mastodon v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	err = repo.Delete(ctx, &socialV1.DeleteSocialAccountRequest{
		QueryBy: &socialV1.DeleteSocialAccountRequest_Id{Id: id},
	})
	require.NoError(t, err)
}
