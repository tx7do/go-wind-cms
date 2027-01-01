package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	kratosMetadata "github.com/go-kratos/kratos/v2/metadata"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/durationpb"

	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	interactionV1 "go-wind-cms/api/gen/go/interaction/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	webhookV1 "go-wind-cms/api/gen/go/webhook/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
	"go-wind-cms/pkg/task"
)

func testTOTPCode(t *testing.T, secret string, at time.Time) string {
	t.Helper()
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(strings.TrimSpace(secret)))
	require.NoError(t, err)
	counter := uint64(at.Unix() / 30)
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], counter)
	mac := hmac.New(sha1.New, key)
	mac.Write(buf[:])
	sum := mac.Sum(nil)
	off := sum[len(sum)-1] & 0x0f
	code := (uint32(sum[off]&0x7f)<<24 | uint32(sum[off+1])<<16 | uint32(sum[off+2])<<8 | uint32(sum[off+3])) % 1000000
	return fmt.Sprintf("%06d", code)
}

func TestCoreServiceSweep_Phase66(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))

	// 1. MFAService full lifecycle with miniredis
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	tokenCache := data.NewUserTokenCache(bctx, rdb)
	authOpt := &authenticationV1.AuthenticatorOption{
		Admin: &authenticationV1.AuthenticatorOption_Auth{
			Method:              "HS256",
			Key:                 "test-auth-svc-secret-key-for-admin-phase66",
			AccessTokenExpires:  durationpb.New(time.Hour),
			RefreshTokenExpires: durationpb.New(24 * time.Hour),
		},
	}
	authenticator := data.NewAuthenticator(bctx, authOpt, tokenCache)
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uouRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	mRepo := data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), rpRepo)
	roleRepo := data.NewRoleRepo(bctx, entClient, rpRepo, permRepo, data.NewRoleMetadataRepo(bctx, entClient), urRepo)
	tenantRepo := data.NewTenantRepo(bctx, entClient)
	cfgRepo := data.NewConfigRepoForTest(entClient)
	credRepo := data.NewUserCredentialRepo(bctx, entClient, password.NewBCryptCrypto(), cfgRepo)
	lpRepo := data.NewLoginPolicyRepo(bctx, entClient)
	authSvc := NewAuthenticationService(bctx, authenticator, credRepo, userRepo, roleRepo, tenantRepo, permRepo, rdb, data.NewVCodeCache(rdb), lpRepo, nil)
	mfaSvc := NewMFAService(bctx, authSvc)

	require.Equal(t, int64(123), parseUint32(" 123 "))
	require.Equal(t, int64(0), parseUint32("abc"))

	seededUser, err := entClient.Client().User.Create().
		SetUsername("mfa_user_66").
		SetTenantID(0).
		Save(ctx)
	require.NoError(t, err)
	uid := seededUser.ID
	uidStr := fmt.Sprintf("%d", uid)

	_, err = mfaSvc.GetMFAStatus(ctx, &authenticationV1.GetMFAStatusRequest{UserId: trans.Ptr("0")})
	require.Error(t, err)
	st, err := mfaSvc.GetMFAStatus(ctx, &authenticationV1.GetMFAStatusRequest{UserId: trans.Ptr(uidStr)})
	require.NoError(t, err)
	require.False(t, st.GetEnabled())

	_, err = mfaSvc.StartEnrollMethod(ctx, &authenticationV1.StartEnrollMethodRequest{Method: authenticationV1.MFAMethod_MFA_METHOD_UNSPECIFIED})
	require.Error(t, err)
	_, err = mfaSvc.StartEnrollMethod(ctx, &authenticationV1.StartEnrollMethodRequest{Method: authenticationV1.MFAMethod_TOTP, UserId: trans.Ptr(int64(0))})
	require.Error(t, err)

	startResp, err := mfaSvc.StartEnrollMethod(ctx, &authenticationV1.StartEnrollMethodRequest{
		Method: authenticationV1.MFAMethod_TOTP,
		UserId: trans.Ptr(uid),
	})
	require.NoError(t, err)
	require.NotEmpty(t, startResp.GetOperationId())
	secret := startResp.GetTotp().GetSecret()
	require.NotEmpty(t, secret)

	code := testTOTPCode(t, secret, time.Now())
	_, err = mfaSvc.ConfirmEnrollMethod(ctx, &authenticationV1.ConfirmEnrollMethodRequest{
		Method:      authenticationV1.MFAMethod_TOTP,
		OperationId: startResp.GetOperationId(),
		Credential:  &authenticationV1.ConfirmEnrollMethodRequest_TotpCode{TotpCode: code},
	})
	require.NoError(t, err)

	st2, err := mfaSvc.GetMFAStatus(ctx, &authenticationV1.GetMFAStatusRequest{UserId: trans.Ptr(uidStr)})
	require.NoError(t, err)
	require.True(t, st2.GetEnabled())
	listResp, err := mfaSvc.ListEnrolledMethods(ctx, &authenticationV1.ListEnrolledMethodsRequest{UserId: trans.Ptr(uidStr)})
	require.NoError(t, err)
	require.Len(t, listResp.GetItems(), 1)

	_, err = mfaSvc.VerifyMFAChallenge(ctx, &authenticationV1.VerifyMFAChallengeRequest{})
	require.Error(t, err)

	_, err = mfaSvc.DisableMFA(ctx, &authenticationV1.DisableMFARequest{UserId: trans.Ptr(uid), Verifier: &authenticationV1.DisableMFARequest_Password{Password: "x"}})
	require.Error(t, err)
	code2 := testTOTPCode(t, secret, time.Now())
	_, err = mfaSvc.DisableMFA(ctx, &authenticationV1.DisableMFARequest{UserId: trans.Ptr(uid), Verifier: &authenticationV1.DisableMFARequest_TotpCode{TotpCode: code2}})
	require.NoError(t, err)

	_, err = mfaSvc.ResetUserMFA(ctx, &authenticationV1.ResetUserMFARequest{UserId: 0})
	require.Error(t, err)
	_, err = mfaSvc.ResetUserMFA(ctx, &authenticationV1.ResetUserMFARequest{UserId: uid})
	require.NoError(t, err)

	// 2. ApiAuditLogService
	apiRepo := data.NewApiRepo(bctx, entClient)
	_ = apiRepo.Create(ctx, &permissionV1.CreateApiRequest{Data: &permissionV1.Api{Path: trans.Ptr("/api/v1/test"), Method: trans.Ptr("GET"), Operation: trans.Ptr("TestOp")}})
	apiAuditSvc := NewApiAuditLogService(bctx, data.NewApiAuditLogRepo(bctx, entClient), apiRepo)
	_, _ = apiAuditSvc.Create(ctx, &auditV1.CreateApiAuditLogRequest{Data: &auditV1.ApiAuditLog{Path: trans.Ptr("/api/v1/test"), HttpMethod: trans.Ptr("GET")}})
	_, err = apiAuditSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, err = apiAuditSvc.Get(ctx, &auditV1.GetApiAuditLogRequest{QueryBy: &auditV1.GetApiAuditLogRequest_Id{Id: 999999}})
	require.Error(t, err)

	// 3. DataAccessAuditLogService
	daSvc := NewDataAccessAuditLogService(bctx, data.NewDataAccessAuditLogRepo(bctx, entClient))
	_, err = daSvc.Create(ctx, &auditV1.CreateDataAccessAuditLogRequest{Data: &auditV1.DataAccessAuditLog{TableName: trans.Ptr("posts")}})
	require.NoError(t, err)
	daList, err := daSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.NotEmpty(t, daList.GetItems())
	_, err = daSvc.Get(ctx, &auditV1.GetDataAccessAuditLogRequest{QueryBy: &auditV1.GetDataAccessAuditLogRequest_Id{Id: daList.GetItems()[0].GetId()}})
	require.NoError(t, err)

	// 4. InteractionService
	postRepo := data.NewPostRepo(bctx, entClient, nil, nil, nil)
	intSvc := NewInteractionService(bctx, data.NewInteractionRepo(bctx, entClient), postRepo)
	_, err = intSvc.Like(ctx, &interactionV1.LikeRequest{})
	require.Error(t, err)
	_, err = intSvc.Unlike(ctx, &interactionV1.LikeRequest{})
	require.Error(t, err)
	_, err = intSvc.Watch(ctx, &interactionV1.WatchRequest{})
	require.Error(t, err)
	_, err = intSvc.Unwatch(ctx, &interactionV1.WatchRequest{})
	require.Error(t, err)
	_, err = intSvc.GetInteractionStatus(ctx, &interactionV1.GetInteractionStatusRequest{})
	require.Error(t, err)
	_, err = intSvc.ListWatchedPosts(ctx, &paginationV1.PagingRequest{})
	require.Error(t, err)

	mdCtx := kratosMetadata.NewServerContext(ctx, kratosMetadata.New(map[string][]string{"x-md-global-tenant-id": {"42"}}))
	require.Equal(t, int64(42), tenantIDFromInternalMetadata(mdCtx))
	_, _ = intSvc.GetInteractionStatus(uCtx, &interactionV1.GetInteractionStatusRequest{TargetType: interactionV1.TargetType_TARGET_TYPE_POST, TargetIds: []int64{999}})
	_, _ = intSvc.ListWatchedPosts(uCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	_, _ = intSvc.RecordView(ctx, &interactionV1.RecordViewRequest{TargetType: interactionV1.TargetType_TARGET_TYPE_POST, TargetId: 999})

	// 5. InternalMessageRecipientService
	imrRepo := data.NewInternalMessageRecipientRepo(bctx, entClient)
	imrSvc := NewInternalMessageRecipientService(bctx, data.NewInternalMessageRepo(bctx, entClient, imrRepo), imrRepo)
	_, err = imrSvc.ListUserInbox(uCtx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	_, _ = imrSvc.DeleteNotificationFromInbox(uCtx, &internalMessageV1.DeleteNotificationFromInboxRequest{RecipientIds: []int64{999999}})
	_, _ = imrSvc.MarkNotificationAsRead(uCtx, &internalMessageV1.MarkNotificationAsReadRequest{RecipientIds: []int64{999999}})
	_, _ = imrSvc.MarkNotificationsStatus(uCtx, &internalMessageV1.MarkNotificationsStatusRequest{RecipientIds: []int64{999999}})

	// 6. ReviewPolicy
	rp := NewReviewPolicy(bctx, cfgRepo, func(_ context.Context, _ int64) []string { return []string{"editor"} })
	require.Equal(t, 1, rp.Levels(ctx, 0))
	require.NoError(t, rp.CheckApprover(ctx, 0, 1, 1))
	require.Empty(t, rp.levelRoles(ctx, 0, 1))
	_, _, _ = operatorTenantUserID(uCtx)

	// 7. WebhookService
	t.Setenv("WEBHOOK_ALLOW_PRIVATE", "1")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	whRepo := data.NewWebhookRepo(bctx, entClient)
	whSvc := NewWebhookService(bctx, whRepo, nil)
	created, err := whSvc.Create(uCtx, &webhookV1.CreateWebhookRequest{
		Data: &webhookV1.Webhook{
			Url:     trans.Ptr(srv.URL),
			Events:  []string{"post.published"},
			Enabled: trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	deliv, err := whSvc.TestPing(uCtx, &webhookV1.TestWebhookPingRequest{Id: created.GetId()})
	require.NoError(t, err)
	require.NotNil(t, deliv)
	whSvc.DispatchEvent(uCtx, "post.published", 1)
	_ = whSvc.FanoutWorker("webhook.fanout", &task.WebhookFanoutPayload{Event: "post.published", EntityID: 1, TenantID: 0})
	_ = whSvc.DeliverWorker("webhook.deliver", &task.WebhookDeliverPayload{
		WebhookID: created.GetId(), Event: "post.published", EntityID: 1, TenantID: 0,
	})
}
