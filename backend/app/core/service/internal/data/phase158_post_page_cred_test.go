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

func TestPostPageCredDeep_Phase158(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	sysCtx := enttest.NewSystemContext(context.Background())

	// PostRepo.UpdateTranslation (update existing + create new lang)
	postRepo := NewPostRepo(bctx, entClient, NewPostTranslationRepo(bctx, entClient), NewPostCategoryRepo(bctx, entClient), NewPostTagRepo(bctx, entClient))
	p, err := postRepo.Create(sysCtx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Code:       trans.Ptr("post-158"),
			Status:     contentV1.Post_POST_STATUS_DRAFT.Enum(),
			EditorType: contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("T1"), Slug: trans.Ptr("s-158")},
			},
		},
	})
	require.NoError(t, err)
	_, err = postRepo.UpdateTranslation(sysCtx, &contentV1.UpdatePostTranslationRequest{
		Id:   p.GetId(),
		Data: &contentV1.PostTranslation{PostId: trans.Ptr(p.GetId()), LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("T1-updated"), Slug: trans.Ptr("s-158")},
	})
	require.NoError(t, err)
	_, err = postRepo.UpdateTranslation(sysCtx, &contentV1.UpdatePostTranslationRequest{
		Id:   p.GetId(),
		Data: &contentV1.PostTranslation{PostId: trans.Ptr(p.GetId()), LanguageCode: trans.Ptr("en-US"), Title: trans.Ptr("T1-en"), Slug: trans.Ptr("s-158-en")},
	})
	require.Error(t, err)

	// PageRepo.UpdateTranslation (update existing + add new lang)
	pageRepo := NewPageRepo(bctx, entClient, NewPageTranslationRepo(bctx, entClient), NewSectionRepo(bctx, entClient, NewSectionTranslationRepo(bctx, entClient)))
	pg, err := pageRepo.Create(sysCtx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Slug:       trans.Ptr("pg-158"),
			Status:     contentV1.Page_PAGE_STATUS_DRAFT.Enum(),
			EditorType: contentV1.EditorType_EDITOR_TYPE_MARKDOWN.Enum(),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("P1"), Slug: trans.Ptr("pg-158")},
			},
		},
	})
	require.NoError(t, err)
	_, err = pageRepo.UpdateTranslation(sysCtx, &contentV1.UpdatePageTranslationRequest{
		Id:   pg.GetId(),
		Data: &contentV1.PageTranslation{PageId: trans.Ptr(pg.GetId()), LanguageCode: trans.Ptr("zh-CN"), Title: trans.Ptr("P1-updated"), Slug: trans.Ptr("pg-158")},
	})
	require.NoError(t, err)
	_, err = pageRepo.UpdateTranslation(sysCtx, &contentV1.UpdatePageTranslationRequest{
		Id:   pg.GetId(),
		Data: &contentV1.PageTranslation{PageId: trans.Ptr(pg.GetId()), LanguageCode: trans.Ptr("en-US"), Title: trans.Ptr("P1-en"), Slug: trans.Ptr("pg-158-en")},
	})
	require.Error(t, err)

	// UserCredentialRepo: Create + FindUserCredentialAcrossTenants + GetTOTPCredential + DeleteByIdentifier
	ucr := NewUserCredentialRepo(bctx, entClient, password.NewBCryptCrypto(), NewConfigRepo(bctx, entClient, nil))
	require.NoError(t, ucr.Create(sysCtx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(int64(158)),
			IdentityType:   authenticationV1.UserCredential_USERNAME.Enum(),
			Identifier:     trans.Ptr("user158"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.Ptr("Pass1234!"),
		},
	}))
	_, _, err = ucr.FindUserCredentialAcrossTenants(sysCtx, authenticationV1.UserCredential_USERNAME, "user158", "Pass1234!", false)
	require.NoError(t, err)
	_, err = ucr.GetTOTPCredential(sysCtx, 158)
	require.Error(t, err) // not bound
	require.NoError(t, ucr.DeleteByIdentifier(sysCtx, authenticationV1.UserCredential_USERNAME, "user158"))
	require.Error(t, ucr.DeleteByIdentifier(sysCtx, authenticationV1.UserCredential_USERNAME, ""))
}
