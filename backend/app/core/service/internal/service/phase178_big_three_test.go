package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/usercredential"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestReferenceTrackingSyncWithTargets_Phase178(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	mediaRepo := data.NewMediaAssetRepo(bctx, entClient, nil)
	refRepo := data.NewContentReferenceRepo(bctx, entClient)
	svc := NewReferenceTrackingService(bctx, mediaRepo, refRepo)

	// Empty targets on empty DB
	svc.syncWithTargets(ctx, "post", 1, nil)

	// Create two media assets and reference them
	m1, err := entClient.Client().MediaAsset.Create().SetTenantID(1).SetTitle("m1").SetURL("https://example.com/1.png").Save(ctx)
	require.NoError(t, err)
	m2, err := entClient.Client().MediaAsset.Create().SetTenantID(1).SetTitle("m2").SetURL("https://example.com/2.png").Save(ctx)
	require.NoError(t, err)

	svc.syncWithTargets(ctx, "post", 10, []data.RefTarget{
		{TargetType: "media_asset", TargetID: m1.ID, Field: "thumbnail"},
		{TargetType: "media_asset", TargetID: m2.ID, Field: "content"},
	})
	got1, err := entClient.Client().MediaAsset.Get(ctx, m1.ID)
	require.NoError(t, err)
	require.NotNil(t, got1.ReferenceCount)
	require.Equal(t, uint32(1), *got1.ReferenceCount)

	// Replace with only m1 -> m2 drops back to 0
	svc.syncWithTargets(ctx, "post", 10, []data.RefTarget{
		{TargetType: "media_asset", TargetID: m1.ID, Field: "thumbnail"},
	})
	got2, err := entClient.Client().MediaAsset.Get(ctx, m2.ID)
	require.NoError(t, err)
	require.NotNil(t, got2.ReferenceCount)
	require.Equal(t, uint32(0), *got2.ReferenceCount)
}

func TestResetPasswordByCode_Phase178(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer func() { _ = rdb.Close() }()

	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	pwCrypto, err := password.CreateCrypto("bcrypt")
	require.NoError(t, err)
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uoRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	memRepo := data.NewMembershipRepo(bctx, entClient, nil, nil, nil)
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uoRepo, upRepo, memRepo)
	credRepo := data.NewUserCredentialRepo(bctx, entClient, pwCrypto, nil)
	vcCache := data.NewVCodeCache(rdb)

	svc := &AuthenticationService{
		log:                bctx.NewLoggerHelper("auth/test"),
		userRepo:           userRepo,
		userCredentialRepo: credRepo,
		vcodeCache:         vcCache,
	}

	// passwordResetCodeText both locales
	subjEn, bodyEn := passwordResetCodeText(alertLocaleEnUS, "123456")
	require.Contains(t, subjEn, "123456")
	require.Contains(t, bodyEn, "123456")
	subjZh, bodyZh := passwordResetCodeText(alertLocaleZhCN, "654321")
	require.Contains(t, subjZh, "654321")
	require.Contains(t, bodyZh, "654321")

	// Empty params rejected
	_, err = svc.ResetPasswordByCode(ctx, &authenticationV1.ResetPasswordByCodeRequest{})
	require.Error(t, err)

	// Invalid code rejected
	_, err = svc.ResetPasswordByCode(ctx, &authenticationV1.ResetPasswordByCodeRequest{
		Identifier:  trans.Ptr("a@example.com"),
		Code:        trans.Ptr("000000"),
		NewPassword: trans.Ptr("NewPass123!"),
	})
	require.Error(t, err)

	// Valid code, missing credential -> rejected
	require.NoError(t, vcCache.Save(ctx, "reset_password", "13800138000", "111222", time.Minute))
	_, err = svc.ResetPasswordByCode(ctx, &authenticationV1.ResetPasswordByCodeRequest{
		Identifier:  trans.Ptr("13800138000"),
		Code:        trans.Ptr("111222"),
		NewPassword: trans.Ptr("NewPass123!"),
	})
	require.Error(t, err)

	// Valid code + email credential + user
	u, err := entClient.Client().User.Create().SetUsername("resetuser178").SetTenantID(0).Save(ctx)
	require.NoError(t, err)
	_, err = entClient.Client().UserCredential.Create().
		SetTenantID(0).
		SetUserID(u.ID).
		SetIdentityType(usercredential.IdentityTypeEmail).
		SetIdentifier("reset178@example.com").
		SetCredentialType(usercredential.CredentialTypePasswordHash).
		SetCredential("oldhash").
		SetStatus(usercredential.StatusEnabled).
		Save(ctx)
	require.NoError(t, err)
	require.NoError(t, vcCache.Save(ctx, "reset_password", "reset178@example.com", "333444", time.Minute))
	_, err = svc.ResetPasswordByCode(ctx, &authenticationV1.ResetPasswordByCodeRequest{
		Identifier:  trans.Ptr("reset178@example.com"),
		Code:        trans.Ptr("333444"),
		NewPassword: trans.Ptr("not-base64-aes"),
	})
	require.Error(t, err) // ResetCredential rejects invalid encrypted format after verifying user lookup
}

func TestAiKnowledgeReindexBase_Phase178(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	svc := &AiKnowledgeService{
		log:  bctx.NewLoggerHelper("kb/test"),
		repo: data.NewAiKnowledgeRepo(bctx, entClient),
	}

	// Missing base
	_, err := svc.reindexBase(ctx, 999999)
	require.Error(t, err)

	// Existing base with no chunks
	kb, err := entClient.Client().AiKnowledgeBase.Create().SetName("kb178").SetTenantID(1).Save(ctx)
	require.NoError(t, err)
	updated, err := svc.reindexBase(ctx, kb.ID)
	require.NoError(t, err)
	require.Equal(t, 0, updated)
}
