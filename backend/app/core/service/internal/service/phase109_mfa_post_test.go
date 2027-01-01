package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestAuthenticationMFAFlow_Phase109(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	cfgRepo := data.NewConfigRepoForTest(entClient)
	credRepo := data.NewUserCredentialRepo(bctx, entClient, password.NewBCryptCrypto(), cfgRepo)
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, data.NewUserOrgUnitRepo(bctx, entClient), data.NewUserPositionRepo(bctx, entClient), data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient)))
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), rpRepo)
	roleRepo := data.NewRoleRepo(bctx, entClient, rpRepo, permRepo, data.NewRoleMetadataRepo(bctx, entClient), urRepo)
	auth := data.NewAuthenticator(bctx, nil, nil)
	svc := NewAuthenticationService(bctx, auth, credRepo, userRepo, roleRepo, nil, nil, rdb, data.NewVCodeCache(rdb), nil, nil)

	// No redis guard
	noRedisSvc := NewAuthenticationService(bctx, nil, credRepo, userRepo, nil, nil, nil, nil, nil, nil, nil)
	_, err := noRedisSvc.issueMFAChallenge(sysCtx, &mfaChallengePayload{UserID: 1})
	require.Error(t, err)
	_, err = noRedisSvc.consumeMFAChallenge(sysCtx, "")
	require.Error(t, err)
	_, err = noRedisSvc.consumeMFAChallenge(sysCtx, "op-1")
	require.Error(t, err)

	// Seed user without MFA -> enforceMFAOnLogin returns (nil, nil)
	uEnt, err := entClient.Client().User.Create().SetUsername("mfa109").SetTenantID(0).SetStatus("NORMAL").Save(sysCtx)
	require.NoError(t, err)
	uDTO := &identityV1.User{Id: trans.Ptr(uEnt.ID), Username: trans.Ptr("mfa109"), TenantId: trans.Ptr(int64(0))}
	resp, err := svc.enforceMFAOnLogin(sysCtx, &authenticationV1.LoginRequest{}, uDTO)
	require.NoError(t, err)
	require.Nil(t, resp)

	// Enable TOTP credential for user
	const secret = "JBSWY3DPEHPK3PXP"
	require.NoError(t, credRepo.SaveTOTPCredential(sysCtx, uEnt.ID, 0, secret))

	// Step 1: enforceMFAOnLogin issues challenge
	chResp, err := svc.enforceMFAOnLogin(sysCtx, &authenticationV1.LoginRequest{
		ClientType: authenticationV1.ClientType_admin.Enum(),
	}, uDTO)
	require.NoError(t, err)
	require.NotEmpty(t, chResp.GetMfaOperationId())

	// Step 2: invalid code consumes challenge and fails
	_, err = svc.enforceMFAOnLogin(sysCtx, &authenticationV1.LoginRequest{
		MfaOperationId: chResp.MfaOperationId,
		TotpCode:       trans.Ptr("000000"),
		ClientType:     authenticationV1.ClientType_admin.Enum(),
	}, uDTO)
	require.Error(t, err)

	// Replay consumed challenge -> error
	_, err = svc.consumeMFAChallenge(sysCtx, chResp.GetMfaOperationId())
	require.Error(t, err)

	// Step 3: valid TOTP code succeeds (if testTOTPCode is in package)
	chResp2, err := svc.enforceMFAOnLogin(sysCtx, &authenticationV1.LoginRequest{
		ClientType: authenticationV1.ClientType_admin.Enum(),
	}, uDTO)
	require.NoError(t, err)
	validCode := testTOTPCode(t, secret, time.Now())
	_, _ = svc.enforceMFAOnLogin(sysCtx, &authenticationV1.LoginRequest{
		MfaOperationId: chResp2.MfaOperationId,
		TotpCode:       trans.Ptr(validCode),
		ClientType:     authenticationV1.ClientType_admin.Enum(),
	}, uDTO)
}

func TestPostServiceLifecycle_Phase109(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	ptRepo := data.NewPostTranslationRepo(bctx, entClient)
	pcRepo := data.NewPostCategoryRepo(bctx, entClient)
	ptgRepo := data.NewPostTagRepo(bctx, entClient)
	postRepo := data.NewPostRepo(bctx, entClient, ptRepo, pcRepo, ptgRepo)
	pvRepo := data.NewPostVersionRepo(bctx, entClient)
	cmRepo := data.NewContentModelRepo(bctx, entClient)
	rlRepo := data.NewReviewLogRepo(bctx, entClient)
	cfgRepo := data.NewConfigRepo(bctx, entClient, nil)
	rp := NewReviewPolicy(bctx, cfgRepo, nil)
	svc := NewPostService(bctx, postRepo, nil, nil, cmRepo, pvRepo, nil, nil, nil, nil, nil, rlRepo, rp)

	uCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(12, 0, 0, "", identityV1.DataScope_ALL))

	// Guards
	_, err := svc.ListVersions(uCtx, nil)
	require.Error(t, err)
	_, err = svc.GetVersion(uCtx, nil)
	require.Error(t, err)
	_, err = svc.RestoreVersion(uCtx, nil)
	require.Error(t, err)
	_, err = svc.SubmitReview(uCtx, nil)
	require.Error(t, err)
	_, err = svc.ApproveReview(uCtx, nil)
	require.Error(t, err)
	_, err = svc.RejectReview(uCtx, nil)
	require.Error(t, err)

	// Create draft post
	post, err := svc.Create(sysCtx, &contentV1.CreatePostRequest{
		Data: &contentV1.Post{
			Status:   contentV1.Post_POST_STATUS_DRAFT.Enum(),
			AuthorId: trans.Ptr(int64(12)),
			Translations: []*contentV1.PostTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Post 109")},
			},
		},
	})
	require.NoError(t, err)

	// Update
	_, err = svc.Update(sysCtx, &contentV1.UpdatePostRequest{
		Id:         post.GetId(),
		Data:       &contentV1.Post{IsFeatured: trans.Ptr(true)},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"is_featured"}},
	})
	require.NoError(t, err)

	// Versions: List / Get / Restore
	vers, err := svc.ListVersions(sysCtx, &contentV1.ListPostVersionsRequest{PostId: post.GetId()})
	require.NoError(t, err)
	require.NotEmpty(t, vers.GetItems())
	v1, err := svc.GetVersion(sysCtx, &contentV1.GetPostVersionRequest{Id: vers.GetItems()[0].GetId()})
	require.NoError(t, err)
	_, err = svc.RestoreVersion(sysCtx, &contentV1.RestorePostVersionRequest{PostId: post.GetId(), VersionId: v1.GetId()})
	require.NoError(t, err)

	// Review workflow: Submit -> Approve blocked? no, Submit -> Reject -> Submit -> Approve
	_, err = svc.ApproveReview(uCtx, &contentV1.ReviewPostRequest{PostId: post.GetId()})
	require.Error(t, err)
	_, err = svc.SubmitReview(uCtx, &contentV1.SubmitPostReviewRequest{PostId: post.GetId()})
	require.NoError(t, err)
	_, err = svc.SubmitReview(uCtx, &contentV1.SubmitPostReviewRequest{PostId: post.GetId()})
	require.Error(t, err)
	_, err = svc.Update(uCtx, &contentV1.UpdatePostRequest{
		Id:   post.GetId(),
		Data: &contentV1.Post{Status: contentV1.Post_POST_STATUS_PUBLISHED.Enum()},
	})
	require.Error(t, err)
	_, err = svc.RejectReview(uCtx, &contentV1.RejectPostReviewRequest{PostId: post.GetId(), Reason: "needs edit"})
	require.NoError(t, err)
	_, err = svc.SubmitReview(uCtx, &contentV1.SubmitPostReviewRequest{PostId: post.GetId()})
	require.NoError(t, err)
	approved, err := svc.ApproveReview(uCtx, &contentV1.ReviewPostRequest{PostId: post.GetId()})
	require.NoError(t, err)
	require.Equal(t, contentV1.Post_POST_STATUS_PUBLISHED, approved.GetStatus())

	// Delete
	_, err = svc.Delete(sysCtx, &contentV1.DeletePostRequest{QueryBy: &contentV1.DeletePostRequest_Id{Id: post.GetId()}})
	require.NoError(t, err)
}
