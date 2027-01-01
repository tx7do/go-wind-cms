package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestUserCredentialTOTPAndCrossTenant_WaveS(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	cfgRepo := NewConfigRepoForTest(entClient)
	repo := NewUserCredentialRepo(bctx, entClient, password.NewBCryptCrypto(), cfgRepo)

	// No TOTP initially
	has, err := repo.HasTOTPCredential(ctx, 801)
	require.NoError(t, err)
	require.False(t, has)

	// Save TOTP credential
	err = repo.SaveTOTPCredential(ctx, 801, 0, "JBSWY3DPEHPK3PXP")
	require.NoError(t, err)

	has, err = repo.HasTOTPCredential(ctx, 801)
	require.NoError(t, err)
	require.True(t, has)

	secret, err := repo.GetTOTPCredential(ctx, 801)
	require.NoError(t, err)
	require.Equal(t, "JBSWY3DPEHPK3PXP", secret)

	// Overwrite existing TOTP secret
	err = repo.SaveTOTPCredential(ctx, 801, 0, "KRSXG5CTMVRXEZLU")
	require.NoError(t, err)

	secret, err = repo.GetTOTPCredential(ctx, 801)
	require.NoError(t, err)
	require.Equal(t, "KRSXG5CTMVRXEZLU", secret)

	// Delete TOTP credentials
	_, err = repo.DeleteTOTPCredentials(ctx, 801)
	require.NoError(t, err)

	has, err = repo.HasTOTPCredential(ctx, 801)
	require.NoError(t, err)
	require.False(t, has)

	// FindUserCredentialAcrossTenants
	err = repo.Create(ctx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(int64(802)),
			IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:     trans.Ptr("cross_tenant_user"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.Ptr("Str0ng!Pass802"),
			Status:         authenticationV1.UserCredential_ENABLED.Enum(),
		},
	})
	require.NoError(t, err)

	uid, tid, err := repo.FindUserCredentialAcrossTenants(ctx, authenticationV1.UserCredential_USERNAME, "cross_tenant_user", "Str0ng!Pass802", false)
	require.NoError(t, err)
	require.Equal(t, int64(802), uid)
	require.Equal(t, int64(0), tid)

	// Wrong password fails
	_, _, err = repo.FindUserCredentialAcrossTenants(ctx, authenticationV1.UserCredential_USERNAME, "cross_tenant_user", "wrong", false)
	require.Error(t, err)

	// Unknown user fails
	_, _, err = repo.FindUserCredentialAcrossTenants(ctx, authenticationV1.UserCredential_USERNAME, "nobody_at_all", "x", false)
	require.Error(t, err)
}

func TestPageTreeAndStatsRepos_WaveS(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	pageRepo := NewPageRepo(bctx, entClient, NewPageTranslationRepo(bctx, entClient), NewSectionRepo(bctx, entClient, NewSectionTranslationRepo(bctx, entClient)))

	root, err := pageRepo.Create(ctx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Slug:       trans.Ptr("root-s"),
			Status:     contentV1.Page_PAGE_STATUS_PUBLISHED.Enum(),
			Type:       contentV1.Page_PAGE_TYPE_CUSTOM.Enum(),
			EditorType: contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("根页"), Slug: trans.Ptr("root-s")},
			},
		},
	})
	require.NoError(t, err)

	child, err := pageRepo.Create(ctx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Slug:       trans.Ptr("child-s"),
			ParentId:   trans.Ptr(root.GetId()),
			Status:     contentV1.Page_PAGE_STATUS_PUBLISHED.Enum(),
			Type:       contentV1.Page_PAGE_TYPE_CUSTOM.Enum(),
			EditorType: contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("子页"), Slug: trans.Ptr("child-s")},
			},
		},
	})
	require.NoError(t, err)

	// buildPageTree
	tree := pageRepo.buildPageTree([]*contentV1.Page{root, child}, 0)
	require.Len(t, tree, 1)
	require.Len(t, tree[0].GetChildren(), 1)

	// CleanTranslations in tx
	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	require.NoError(t, pageRepo.CleanTranslations(ctx, tx, child.GetId()))
	require.NoError(t, tx.Commit())

	// StatsRepo
	sRepo := NewStatsRepo(bctx, entClient)
	top, err := sRepo.GetTopViewedPosts(ctx, 5)
	require.NoError(t, err)
	require.Empty(t, top)
}
