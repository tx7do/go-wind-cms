package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/social"
)

type fakeBlueskyProvider148 struct{}

func (fakeBlueskyProvider148) ValidateCredentials(context.Context, social.Credentials) error {
	return nil
}
func (fakeBlueskyProvider148) Publish(context.Context, social.Credentials, *social.PublishInput) (*social.PublishResult, error) {
	return &social.PublishResult{ExternalID: "ext-148", ExternalURI: "https://bsky.app/148"}, nil
}
func (fakeBlueskyProvider148) FetchStats(context.Context, social.Credentials, string, string) (*social.Stats, error) {
	return &social.Stats{Likes: 1}, nil
}

func TestSocialUpdateAndUserEnrich_Phase148(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	// Register fake provider for Bluesky (safe idempotent override in test)
	social.Register(socialV1.Platform_PLATFORM_BLUESKY.String(), fakeBlueskyProvider148{})

	accRepo := data.NewSocialAccountRepo(bctx, entClient)
	distRepo := data.NewSocialDistributionRepo(bctx, entClient)
	sSvc := NewSocialService(bctx, accRepo, distRepo, nil, nil, nil, nil, nil, nil, nil, nil)

	// CreateSocialAccount -> UpdateSocialAccount with credentials merge -> UpdateSocialAccount with handle only
	acc, err := sSvc.CreateSocialAccount(sysCtx, &socialV1.CreateSocialAccountRequest{
		Data: &socialV1.SocialAccount{
			Name:        trans.Ptr("bsky148"),
			Platform:    socialV1.Platform_PLATFORM_BLUESKY.Enum(),
			Handle:      trans.Ptr("alice.bsky.social"),
			Credentials: trans.Ptr(`{"handle":"alice.bsky.social","password":"secret"}`),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, acc)

	// Merge new credential key & update handle
	_, err = sSvc.UpdateSocialAccount(sysCtx, &socialV1.UpdateSocialAccountRequest{
		Id: acc.GetId(),
		Data: &socialV1.SocialAccount{
			Handle:      trans.Ptr("alice2.bsky.social"),
			Credentials: trans.Ptr(`{"password":"new-secret"}`),
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"handle", "credentials"}},
	})
	require.NoError(t, err)

	// Only handle in update_mask (no credentials field)
	_, err = sSvc.UpdateSocialAccount(sysCtx, &socialV1.UpdateSocialAccountRequest{
		Id:         acc.GetId(),
		Data:       &socialV1.SocialAccount{Handle: trans.Ptr("alice3.bsky.social")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"handle"}},
	})
	require.NoError(t, err)

	// DeleteSocialAccount conflict guard (create unfinished distribution)
	_, err = distRepo.Create(sysCtx, &socialV1.CreateSocialDistributionRequest{
		Data: &socialV1.SocialDistribution{
			AccountId: trans.Ptr(acc.GetId()),
			Platform:  socialV1.Platform_PLATFORM_BLUESKY.Enum(),
			Status:    socialV1.SocialDistribution_STATUS_DRAFT.Enum(),
		},
	})
	require.NoError(t, err)
	_, err = sSvc.DeleteSocialAccount(sysCtx, &socialV1.DeleteSocialAccountRequest{QueryBy: &socialV1.DeleteSocialAccountRequest_Id{Id: acc.GetId()}})
	require.Error(t, err)

	// UserService.enrichRelations / fetchRelationInfo / bindRelations with real rows
	roleRepo := data.NewRoleRepo(bctx, entClient, data.NewRolePermissionRepo(bctx, entClient), data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), data.NewRolePermissionRepo(bctx, entClient)), data.NewRoleMetadataRepo(bctx, entClient), data.NewUserRoleRepo(bctx, entClient))
	tenantRepo := data.NewTenantRepo(bctx, entClient)
	orgRepo := data.NewOrgUnitRepo(bctx, entClient)
	posRepo := data.NewPositionRepo(bctx, entClient)
	uRepo := data.NewUserRepo(bctx, entClient, data.NewUserRoleRepo(bctx, entClient), data.NewUserOrgUnitRepo(bctx, entClient), data.NewUserPositionRepo(bctx, entClient), data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient)))

	role, err := roleRepo.Create(sysCtx, &permissionV1.CreateRoleRequest{
		Data: &permissionV1.Role{Name: trans.Ptr("Editor148"), Code: trans.Ptr("editor:148"), Status: permissionV1.Role_ON.Enum()},
	})
	require.NoError(t, err)
	ten, err := tenantRepo.Create(sysCtx, &identityV1.Tenant{Name: trans.Ptr("Tenant148"), Code: trans.Ptr("t148"), Status: identityV1.Tenant_ON.Enum()})
	require.NoError(t, err)
	require.NoError(t, orgRepo.Create(sysCtx, &identityV1.CreateOrgUnitRequest{
		Data: &identityV1.OrgUnit{Name: trans.Ptr("Org148"), Status: identityV1.OrgUnit_ON.Enum()},
	}))
	orgs, err := orgRepo.List(sysCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, orgs.GetItems())
	oid := orgs.GetItems()[0].GetId()

	require.NoError(t, posRepo.Create(sysCtx, &identityV1.CreatePositionRequest{
		Data: &identityV1.Position{Name: trans.Ptr("Pos148"), Code: trans.Ptr("pos:148"), Status: identityV1.Position_ON.Enum()},
	}))
	positions, err := posRepo.List(sysCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, positions.GetItems())
	pid := positions.GetItems()[0].GetId()

	uSvc := &UserService{
		log:          bctx.NewLoggerHelper("user/test"),
		userRepo:     uRepo,
		roleRepo:     roleRepo,
		positionRepo: posRepo,
		orgUnitRepo:  orgRepo,
		tenantRepo:   tenantRepo,
	}
	users := []*identityV1.User{
		{
			RoleId:      trans.Ptr(role.GetId()),
			RoleIds:     []int64{role.GetId()},
			TenantId:    trans.Ptr(ten.GetId()),
			OrgUnitId:   trans.Ptr(oid),
			OrgUnitIds:  []int64{oid},
			PositionId:  trans.Ptr(pid),
			PositionIds: []int64{pid},
		},
	}
	require.NoError(t, uSvc.enrichRelations(sysCtx, users))
	require.Equal(t, "Tenant148", users[0].GetTenantName())
	require.Contains(t, users[0].GetRoleNames(), "Editor148")
}
