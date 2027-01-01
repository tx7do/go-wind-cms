package data

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestAuthenticatorStatsAndExp_Phase59(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// === Authenticator with miniredis ===
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	tokenCache := NewUserTokenCache(bctx, rdb)
	authOpt := &authenticationV1.AuthenticatorOption{
		Admin: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "phase59-authenticator-admin-secret-key-1234",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
		App: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "phase59-authenticator-app-secret-key-5678",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
	}
	_ = NewAuthenticatorConfig(bctx)
	a := NewAuthenticator(bctx, authOpt, tokenCache)
	require.Greater(t, a.GetAccessTokenExpires(authenticationV1.ClientType_admin), time.Duration(0))
	require.Greater(t, a.GetRefreshTokenExpires(authenticationV1.ClientType_admin), time.Duration(0))

	payload := &authenticationV1.UserTokenPayload{
		UserId:   10,
		TenantId: trans.Ptr(int64(1)),
		Username: trans.Ptr("u59"),
	}
	access, refresh, jti, err := a.CreateUserToken(ctx, authenticationV1.ClientType_admin, payload)
	require.NoError(t, err)
	require.NotEmpty(t, access)
	require.NotEmpty(t, refresh)
	require.NotEmpty(t, jti)

	valResp, err := a.Authenticate(ctx, &authenticationV1.ValidateTokenRequest{
		Token:         access,
		ClientType:    authenticationV1.ClientType_admin,
		TokenCategory: authenticationV1.TokenCategory_ACCESS,
	})
	require.NoError(t, err)
	require.True(t, valResp.GetIsValid())

	require.NoError(t, a.VerifyRefreshToken(ctx, authenticationV1.ClientType_admin, 10, jti, refresh))
	require.Error(t, a.VerifyRefreshToken(ctx, authenticationV1.ClientType_admin, 10, jti, "wrong"))

	_ = a.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		Target:     &authenticationV1.BlockTokenRequest_Jti{Jti: jti},
		UserId:     10,
		Duration:   durationpb.New(time.Minute),
	})
	_ = a.BlockToken(ctx, &authenticationV1.BlockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		Target:     &authenticationV1.BlockTokenRequest_Token{Token: access},
		UserId:     10,
		Duration:   durationpb.New(time.Minute),
	})
	_ = a.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		Target:     &authenticationV1.UnblockTokenRequest_Jti{Jti: jti},
	})
	_ = a.UnblockToken(ctx, &authenticationV1.UnblockTokenRequest{
		ClientType: authenticationV1.ClientType_admin,
		Target:     &authenticationV1.UnblockTokenRequest_Token{Token: access},
	})

	_, machTok, err := a.CreateMachineToken(ctx, payload)
	require.NoError(t, err)
	require.NotEmpty(t, machTok)

	require.NoError(t, a.RevokeTokenByJti(ctx, authenticationV1.ClientType_admin.Enum(), 10, jti))
	require.NoError(t, a.RevokeUserToken(ctx, authenticationV1.ClientType_admin, 10))

	// === ExperimentRepo enum helpers ===
	for _, s := range []string{"draft", "running", "paused", "completed", "UNKNOWN"} {
		st, ok := statusStringToEnt(s)
		if ok {
			_ = entStatusToProto(st)
		}
	}
	_ = statusToEntOrDefault(contentV1.Experiment_EXPERIMENT_STATUS_UNSPECIFIED)
	_ = assignmentTypeToEntOrDefault(0)
	_ = weightToInt32(nil)
	_ = weightToInt32(trans.Ptr(50))

	// === StatsRepo GetTopViewedPosts with seeded post ===
	postRepo := NewPostRepo(bctx, entClient, NewPostTranslationRepo(bctx, entClient), NewPostCategoryRepo(bctx, entClient), NewPostTagRepo(bctx, entClient))
	p, err := postRepo.Create(ctx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Status: contentV1.Post_POST_STATUS_PUBLISHED.Enum(),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Top Post 59"), Slug: trans.Ptr("top-post-59")},
			},
		},
	})
	require.NoError(t, err)
	_, err = entClient.Client().InteractionCounter.Create().
		SetTenantID(1).
		SetTargetType(1).
		SetTargetID(p.GetId()).
		SetMetric(1).
		SetCount(42).
		Save(ctx)
	require.NoError(t, err)

	statsRepo := NewStatsRepo(bctx, entClient)
	_, _ = statsRepo.GetTopViewedPosts(ctx, 5)

	// === UserRepo removeMembershipRelations ===
	mRepo := NewMembershipRepo(bctx, entClient, NewMembershipRoleRepo(bctx, entClient), NewMembershipPositionRepo(bctx, entClient), NewMembershipOrgUnitRepo(bctx, entClient))
	ur := NewUserRoleRepo(bctx, entClient)
	uRepo := NewUserRepo(bctx, entClient, ur, NewUserOrgUnitRepo(bctx, entClient), NewUserPositionRepo(bctx, entClient), mRepo)
	u, err := uRepo.Create(ctx, &identityV1.CreateUserRequest{
		Data: &identityV1.User{Username: trans.Ptr("u59_repo"), TenantId: trans.Ptr(int64(1)), Status: identityV1.User_NORMAL.Enum()},
	})
	require.NoError(t, err)
	tx, err := entClient.Client().Tx(ctx)
	require.NoError(t, err)
	_ = uRepo.(*userRepo).removeMembershipRelations(newTenantViewerContext(1, 1), tx, u.GetId())
	require.NoError(t, tx.Commit())
}
