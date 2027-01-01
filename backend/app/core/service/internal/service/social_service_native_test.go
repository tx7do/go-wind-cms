package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestSocialServiceNativeSqlite_AccountsDistributionsAndInbox(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	acctRepo := data.NewSocialAccountRepo(bctx, entClient)
	distRepo := data.NewSocialDistributionRepo(bctx, entClient)
	histRepo := data.NewSocialStatsHistoryRepo(bctx, entClient)
	maRepo := data.NewMediaAssetRepo(bctx, entClient, data.NewMediaVariantRepo(bctx, entClient))
	fileRepo := data.NewFileRepoForTest(entClient)
	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	inboxRepo := data.NewSocialInboxRepo(bctx, entClient)
	svc := NewSocialService(bctx, acctRepo, distRepo, histRepo, maRepo, fileRepo, nil, postRepo, nil, nil, inboxRepo)
	ctx := enttest.NewSystemContext(context.Background())

	// Seed account directly via repo (CreateSocialAccount calls external Mastodon verify endpoint).
	acct, err := acctRepo.Create(ctx, &socialV1.CreateSocialAccountRequest{
		Data: &socialV1.SocialAccount{
			Platform:    socialV1.Platform_PLATFORM_MASTODON.Enum(),
			Name:        trans.Ptr("Bot Account"),
			Handle:      trans.Ptr("@bot@example.social"),
			Credentials: trans.Ptr(`{"base_url":"https://example.social","access_token":"tok"}`),
			IsEnabled:   trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	acctID := acct.GetId()
	require.NotZero(t, acctID)

	gotAcct, err := svc.GetSocialAccount(ctx, &socialV1.GetSocialAccountRequest{Id: acctID})
	require.NoError(t, err)
	require.Equal(t, "Bot Account", gotAcct.GetName())
	require.Empty(t, gotAcct.GetCredentials())

	accts, err := svc.ListSocialAccounts(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), accts.GetTotal())

	_, err = svc.UpdateSocialAccount(ctx, &socialV1.UpdateSocialAccountRequest{
		Id:         acctID,
		Data:       &socialV1.SocialAccount{Name: trans.Ptr("Bot Account v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	// Distribution CRUD & summary
	dist, err := svc.CreateSocialDistribution(ctx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{
			Platform:     socialV1.Platform_PLATFORM_MASTODON.Enum(),
			AccountId:    trans.Ptr(acctID),
			OverrideText: trans.Ptr("Hello Fediverse!"),
			Status:       socialV1.SocialDistribution_STATUS_DRAFT.Enum(),
		},
	})
	require.NoError(t, err)
	distID := dist.GetId()

	gotDist, err := svc.GetSocialDistribution(ctx, &socialV1.GetSocialDistributionRequest{Id: distID})
	require.NoError(t, err)
	require.Equal(t, "Hello Fediverse!", gotDist.GetOverrideText())

	dists, err := svc.ListSocialDistributions(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), dists.GetTotal())

	summary, err := svc.GetSocialDistributionSummary(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	require.NotNil(t, summary)

	_, err = svc.ListSocialDistributionStatsHistory(ctx, &socialV1.ListSocialDistributionStatsHistoryRequest{
		Id: distID,
	})
	require.NoError(t, err)

	_, err = svc.MoveSocialDistribution(ctx, &socialV1.MoveSocialDistributionRequest{
		Id:           distID,
		TargetStatus: socialV1.SocialDistribution_STATUS_SCHEDULED,
	})
	require.NoError(t, err)

	_, err = svc.UpdateSocialDistribution(ctx, &socialV1.UpdateSocialDistributionRequest{
		Id:         distID,
		Data:       &socialV1.SocialDistribution{OverrideText: trans.Ptr("Hello Fediverse v2!")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"override_text"}},
	})
	require.NoError(t, err)

	// Inbox
	_, err = svc.ListSocialInbox(ctx, &socialV1.ListSocialInboxRequest{
		Limit: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)

	// Delete distribution & account
	_, err = svc.DeleteSocialDistribution(ctx, &socialV1.DeleteSocialDistributionRequest{
		QueryBy: &socialV1.DeleteSocialDistributionRequest_Id{Id: distID},
	})
	require.NoError(t, err)

	_, err = svc.DeleteSocialAccount(ctx, &socialV1.DeleteSocialAccountRequest{
		QueryBy: &socialV1.DeleteSocialAccountRequest_Id{Id: acctID},
	})
	require.NoError(t, err)
}
