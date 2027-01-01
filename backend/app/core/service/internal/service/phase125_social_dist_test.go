package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestSocialDistUpdateAndPublish_Phase125(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	acctRepo := data.NewSocialAccountRepo(bctx, entClient)
	distRepo := data.NewSocialDistributionRepo(bctx, entClient)
	svc := NewSocialService(bctx, acctRepo, distRepo, nil, nil, nil, nil, nil, nil, nil, nil)

	// Seed disabled account & enabled account
	disabledAcct, err := acctRepo.Create(sysCtx, &socialV1.CreateSocialAccountRequest{Data: &socialV1.SocialAccount{
		Name:        trans.Ptr("dis-125"),
		Platform:    socialV1.Platform_PLATFORM_BLUESKY.Enum(),
		IsEnabled:   trans.Ptr(false),
		Credentials: trans.Ptr(`{}`),
	}})
	require.NoError(t, err)
	enabledAcct, err := acctRepo.Create(sysCtx, &socialV1.CreateSocialAccountRequest{Data: &socialV1.SocialAccount{
		Name:        trans.Ptr("en-125"),
		Platform:    socialV1.Platform_PLATFORM_BLUESKY.Enum(),
		IsEnabled:   trans.Ptr(true),
		Credentials: trans.Ptr(`{}`),
	}})
	require.NoError(t, err)
	otherPlatAcct, err := acctRepo.Create(sysCtx, &socialV1.CreateSocialAccountRequest{Data: &socialV1.SocialAccount{
		Name:        trans.Ptr("devto-125"),
		Platform:    socialV1.Platform_PLATFORM_DEVTO.Enum(),
		IsEnabled:   trans.Ptr(true),
		Credentials: trans.Ptr(`{}`),
	}})
	require.NoError(t, err)

	// Create draft distribution
	dist, err := distRepo.Create(sysCtx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{
			AccountId:    trans.Ptr(enabledAcct.GetId()),
			Platform:     socialV1.Platform_PLATFORM_BLUESKY.Enum(),
			OverrideText: trans.Ptr("hello 125"),
			Status:       socialV1.SocialDistribution_STATUS_DRAFT.Enum(),
		},
	})
	require.NoError(t, err)

	// Update guards
	_, err = svc.UpdateSocialDistribution(sysCtx, nil)
	require.Error(t, err)

	// Rebind to missing / mismatched / disabled account
	_, err = svc.UpdateSocialDistribution(sysCtx, &socialV1.UpdateSocialDistributionRequest{
		Id:         dist.GetId(),
		Data:       &socialV1.SocialDistribution{AccountId: trans.Ptr(int64(99999))},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"account_id"}},
	})
	require.Error(t, err)
	_, err = svc.UpdateSocialDistribution(sysCtx, &socialV1.UpdateSocialDistributionRequest{
		Id:         dist.GetId(),
		Data:       &socialV1.SocialDistribution{AccountId: trans.Ptr(otherPlatAcct.GetId())},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"account_id"}},
	})
	require.Error(t, err)
	_, err = svc.UpdateSocialDistribution(sysCtx, &socialV1.UpdateSocialDistributionRequest{
		Id:         dist.GetId(),
		Data:       &socialV1.SocialDistribution{AccountId: trans.Ptr(disabledAcct.GetId())},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"account_id"}},
	})
	require.Error(t, err)

	// Valid update
	upd, err := svc.UpdateSocialDistribution(sysCtx, &socialV1.UpdateSocialDistributionRequest{
		Id:         dist.GetId(),
		Data:       &socialV1.SocialDistribution{OverrideText: trans.Ptr("hello 125 upd")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"override_text"}},
	})
	require.NoError(t, err)
	require.Equal(t, "hello 125 upd", upd.GetOverrideText())

	// PublishSocialDistribution guards & enqueue failure (taskService == nil)
	_, err = svc.PublishSocialDistribution(sysCtx, nil)
	require.Error(t, err)
	_, err = svc.PublishSocialDistribution(sysCtx, &socialV1.PublishSocialDistributionRequest{Id: dist.GetId()})
	require.NoError(t, err) // enqueuePublish is a graceful no-op when taskService is nil

	// Publish with disabled account
	distDis, err := distRepo.Create(sysCtx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{
			AccountId:    trans.Ptr(disabledAcct.GetId()),
			Platform:     socialV1.Platform_PLATFORM_BLUESKY.Enum(),
			OverrideText: trans.Ptr("dis"),
			Status:       socialV1.SocialDistribution_STATUS_DRAFT.Enum(),
		},
	})
	require.NoError(t, err)
	_, err = svc.PublishSocialDistribution(sysCtx, &socialV1.PublishSocialDistributionRequest{Id: distDis.GetId()})
	require.Error(t, err)

	// DeleteSocialDistribution
	_, err = svc.DeleteSocialDistribution(sysCtx, &socialV1.DeleteSocialDistributionRequest{QueryBy: &socialV1.DeleteSocialDistributionRequest_Id{Id: distDis.GetId()}})
	require.NoError(t, err)
}
