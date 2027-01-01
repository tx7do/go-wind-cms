package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/social"
)

func TestSocialServiceCRUD_Phase78(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	acctRepo := data.NewSocialAccountRepo(bctx, entClient)
	distRepo := data.NewSocialDistributionRepo(bctx, entClient)
	inboxRepo := data.NewSocialInboxRepo(bctx, entClient)
	histRepo := data.NewSocialStatsHistoryRepo(bctx, entClient)

	postRepo := data.NewPostRepo(bctx, entClient, data.NewPostTranslationRepo(bctx, entClient), data.NewPostCategoryRepo(bctx, entClient), data.NewPostTagRepo(bctx, entClient))
	mediaRepo := data.NewMediaAssetRepo(bctx, entClient, data.NewMediaVariantRepo(bctx, entClient))
	svc := NewSocialService(bctx, acctRepo, distRepo, histRepo, mediaRepo, nil, nil, postRepo, nil, nil, inboxRepo)
	social.Register(socialV1.Platform_PLATFORM_DEVTO.String(), &fakeSocialProvider{
		pubRes:   &social.PublishResult{ExternalID: "ext-78", ExternalURI: "https://example.com/78"},
		statsRes: &social.Stats{Likes: 1},
	})

	// CreateSocialAccount guards
	_, err := svc.CreateSocialAccount(ctx, nil)
	require.Error(t, err)
	_, err = svc.CreateSocialAccount(ctx, &socialV1.CreateSocialAccountRequest{
		Data: &socialV1.SocialAccount{Platform: socialV1.Platform_PLATFORM_UNSPECIFIED.Enum()},
	})
	require.Error(t, err)

	// CreateSocialAccount happy path
	acct, err := svc.CreateSocialAccount(ctx, &socialV1.CreateSocialAccountRequest{
		Data: &socialV1.SocialAccount{
			Name:        trans.Ptr("DevTo78"),
			Platform:    socialV1.Platform_PLATFORM_DEVTO.Enum(),
			IsEnabled:   trans.Ptr(true),
			Credentials: trans.Ptr(`{"api_key":"secret-78"}`),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, acct)

	// UpdateSocialAccount guards & happy path
	_, err = svc.UpdateSocialAccount(ctx, nil)
	require.Error(t, err)
	_, err = svc.UpdateSocialAccount(ctx, &socialV1.UpdateSocialAccountRequest{
		Id: 999999,
		Data: &socialV1.SocialAccount{
			Name: trans.Ptr("Ghost"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.Error(t, err)
	updAcct, err := svc.UpdateSocialAccount(ctx, &socialV1.UpdateSocialAccountRequest{
		Id: acct.GetId(),
		Data: &socialV1.SocialAccount{
			Name:        trans.Ptr("DevTo78-Upd"),
			IsEnabled:   trans.Ptr(true),
			Credentials: trans.Ptr(`{"api_key":"secret-78-new"}`),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name", "is_enabled", "credentials"}},
	})
	require.NoError(t, err)
	require.Equal(t, "DevTo78-Upd", updAcct.GetName())

	// CreateSocialDistribution guards & happy path
	_, err = svc.CreateSocialDistribution(ctx, nil)
	require.Error(t, err)
	_, err = svc.CreateSocialDistribution(ctx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{AccountId: trans.Ptr(int64(999999)), OverrideText: trans.Ptr("hi")},
	})
	require.Error(t, err)

	postEnt, err := entClient.Client().Post.Create().Save(ctx)
	require.NoError(t, err)
	dist, err := svc.CreateSocialDistribution(ctx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{
			Platform:     socialV1.Platform_PLATFORM_DEVTO.Enum(),
			AccountId:    trans.Ptr(acct.GetId()),
			PostId:       trans.Ptr(postEnt.ID),
			OverrideText: trans.Ptr("Hello world 78"),
			Status:       socialV1.SocialDistribution_STATUS_DRAFT.Enum(),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, dist)

	// UpdateSocialDistribution guards & happy path
	_, err = svc.UpdateSocialDistribution(ctx, nil)
	require.Error(t, err)
	updDist, err := svc.UpdateSocialDistribution(ctx, &socialV1.UpdateSocialDistributionRequest{
		Id: dist.GetId(),
		Data: &socialV1.SocialDistribution{
			OverrideText: trans.Ptr("Hello world 78 updated"),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"override_text"}},
	})
	require.NoError(t, err)
	require.Equal(t, "Hello world 78 updated", updDist.GetOverrideText())

	// notifyPublishResult (success + failure, no notifier = no-op safe)
	svc.notifyPublishResult(dist, "DevTo78", true, "")
	svc.notifyPublishResult(dist, "DevTo78", false, "timeout")

	// resolveMedia (empty & non-empty without media repo)
	require.Empty(t, svc.resolveMedia(ctx, nil))
	_ = svc.resolveMedia(ctx, []int64{1, 2})

	// ensureMaskPath
	req := &socialV1.UpdateSocialAccountRequest{UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}}}
	ensureMaskPath(req, "is_enabled")
	ensureMaskPath(req, "name")
	require.Len(t, req.UpdateMask.Paths, 2)

	// mapProviderError
	require.NotNil(t, svc.mapProviderError(errors.New("boom"), "devto"))
	require.NotNil(t, svc.mapProviderError(social.ErrRateLimited, "devto"))
	require.NotNil(t, svc.mapProviderError(social.ErrInvalidCredentials, "devto"))

	// Delete distribution & account
	_, err = svc.DeleteSocialDistribution(ctx, &socialV1.DeleteSocialDistributionRequest{
		QueryBy: &socialV1.DeleteSocialDistributionRequest_Id{Id: dist.GetId()},
	})
	require.NoError(t, err)
	_, err = svc.DeleteSocialAccount(ctx, &socialV1.DeleteSocialAccountRequest{
		QueryBy: &socialV1.DeleteSocialAccountRequest_Id{Id: acct.GetId()},
	})
	require.NoError(t, err)
}
