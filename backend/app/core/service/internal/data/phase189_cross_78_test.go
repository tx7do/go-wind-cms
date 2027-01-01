package data

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestAllowMissingAndTxErrPaths_Phase189(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	allowMissing := trans.Ptr(true)

	// 1. InternalMessageRecipientRepo AllowMissing
	imrRepo := NewInternalMessageRecipientRepo(bctx, entClient)
	_ = imrRepo.Update(ctx, &internalMessageV1.UpdateInternalMessageRecipientRequest{
		Id:           999189,
		AllowMissing: allowMissing,
		Data: &internalMessageV1.InternalMessageRecipient{
			Id:        trans.Ptr(int64(999189)),
			MessageId: trans.Ptr(int64(1)),
			UpdatedBy: trans.Ptr(int64(1)),
		},
	})

	// 2. InternalMessageCategoryRepo AllowMissing
	imcRepo := NewInternalMessageCategoryRepo(bctx, entClient)
	_ = imcRepo.Update(ctx, &internalMessageV1.UpdateInternalMessageCategoryRequest{
		Id:           999189,
		AllowMissing: allowMissing,
		Data: &internalMessageV1.InternalMessageCategory{
			Id:        trans.Ptr(int64(999189)),
			Name:      trans.Ptr("cat189"),
			Code:      trans.Ptr("cat189"),
			UpdatedBy: trans.Ptr(int64(1)),
		},
	})

	// 3. NavigationItemRepo AllowMissing
	navRepo := NewNavigationItemRepo(bctx, entClient)
	_, _ = navRepo.Update(ctx, &siteV1.UpdateNavigationItemRequest{
		Id:           999189,
		AllowMissing: allowMissing,
		Data: &siteV1.NavigationItem{
			Id:           trans.Ptr(int64(999189)),
			NavigationId: trans.Ptr(int64(1)),
			Title:        trans.Ptr("nav189"),
			UpdatedBy:    trans.Ptr(int64(1)),
		},
	})

	// 4. ApiRepo AllowMissing
	apiRepo := NewApiRepo(bctx, entClient)
	_ = apiRepo.Update(ctx, &permissionV1.UpdateApiRequest{
		Id:           999189,
		AllowMissing: allowMissing,
		Data: &permissionV1.Api{
			Id:        trans.Ptr(int64(999189)),
			Path:      trans.Ptr("/phase189"),
			Method:    trans.Ptr("GET"),
			UpdatedBy: trans.Ptr(int64(1)),
		},
	})

	// 5. OrgUnitRepo AllowMissing
	orgRepo := NewOrgUnitRepo(bctx, entClient)
	_ = orgRepo.Update(ctx, &identityV1.UpdateOrgUnitRequest{
		Id:           999189,
		AllowMissing: allowMissing,
		Data: &identityV1.OrgUnit{
			Id:        trans.Ptr(int64(999189)),
			Name:      trans.Ptr("org189"),
			UpdatedBy: trans.Ptr(int64(1)),
		},
	})

	// 6. SocialAccountRepo AllowMissing
	saRepo := NewSocialAccountRepo(bctx, entClient)
	_, _ = saRepo.Update(ctx, &socialV1.UpdateSocialAccountRequest{
		Id:           999189,
		AllowMissing: allowMissing,
		Data: &socialV1.SocialAccount{
			Id:        trans.Ptr(int64(999189)),
			Platform:  socialV1.Platform_PLATFORM_BLUESKY.Enum(),
			Name:      trans.Ptr("sa189"),
			Handle:    trans.Ptr("h189"),
			UpdatedBy: trans.Ptr(int64(1)),
		},
	})

	// 7. SiteSettingRepo AllowMissing
	ssRepo := NewSiteSettingRepo(bctx, entClient)
	_, _ = ssRepo.Update(ctx, &siteV1.UpdateSiteSettingRequest{
		Id:           999189,
		AllowMissing: allowMissing,
		Data: &siteV1.SiteSetting{
			Id:        trans.Ptr(int64(999189)),
			SiteId:    trans.Ptr(int64(1)),
			Key:       trans.Ptr("k189"),
			Value:     trans.Ptr("v189"),
			UpdatedBy: trans.Ptr(int64(1)),
		},
	})

	// 8. SocialDistributionRepo AllowMissing
	sdRepo := NewSocialDistributionRepo(bctx, entClient)
	_, _ = sdRepo.Update(ctx, &socialV1.UpdateSocialDistributionRequest{
		Id:           999189,
		AllowMissing: allowMissing,
		Data: &socialV1.SocialDistribution{
			Id:        trans.Ptr(int64(999189)),
			PostId:    trans.Ptr(int64(1)),
			AccountId: trans.Ptr(int64(1)),
			Platform:  socialV1.Platform_PLATFORM_BLUESKY.Enum(),
			UpdatedBy: trans.Ptr(int64(1)),
		},
	})

	// 9. PermissionRepo AllowMissing
	rpRepo := NewRolePermissionRepo(bctx, entClient)
	permRepo := NewPermissionRepo(bctx, entClient, NewPermissionApiRepo(bctx, entClient), NewPermissionMenuRepo(bctx, entClient), rpRepo)
	_ = permRepo.Update(ctx, &permissionV1.UpdatePermissionRequest{
		Id:           999189,
		AllowMissing: allowMissing,
		Data: &permissionV1.Permission{
			Id:        trans.Ptr(int64(999189)),
			Name:      trans.Ptr("perm189"),
			Code:      trans.Ptr("perm189"),
			UpdatedBy: trans.Ptr(int64(1)),
		},
	})

	// 10. SiteRepo AllowMissing
	siteRepo := NewSiteRepo(bctx, entClient)
	_, _ = siteRepo.Update(ctx, &siteV1.UpdateSiteRequest{
		Id:           999189,
		AllowMissing: allowMissing,
		Data: &siteV1.Site{
			Id:        trans.Ptr(int64(999189)),
			Name:      trans.Ptr("site189"),
			Domain:    trans.Ptr("p189.example.com"),
			UpdatedBy: trans.Ptr(int64(1)),
		},
	})

	// 11. Tx start failure paths on Delete using errClient
	errClient := newErrEntClient152(t, "phase189_tx")
	roleErrRepo := NewRoleRepo(bctx, errClient, NewRolePermissionRepo(bctx, errClient), nil, nil, NewUserRoleRepo(bctx, errClient))
	require.Error(t, roleErrRepo.Delete(ctx, &permissionV1.DeleteRoleRequest{
		QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: 1},
	}))

	userErrRepo := NewUserRepo(bctx, errClient, nil, nil, nil, nil)
	require.Error(t, userErrRepo.Delete(ctx, &identityV1.DeleteUserRequest{
		QueryBy: &identityV1.DeleteUserRequest_Id{Id: 1},
	}))

	pageErrRepo := NewPageRepo(bctx, errClient, nil, nil)
	_, err := pageErrRepo.Update(ctx, &contentV1.UpdatePageRequest{
		Id:   1,
		Data: &contentV1.Page{Id: trans.Ptr(int64(1))},
	})
	require.Error(t, err)

	postErrRepo := NewPostRepo(bctx, errClient, nil, nil, nil)
	_, err = postErrRepo.Update(ctx, &contentV1.UpdatePostRequest{
		Id:   1,
		Data: &contentV1.Post{Id: trans.Ptr(int64(1))},
	})
	require.Error(t, err)
}
