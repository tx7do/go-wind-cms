package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	accesskeyV1 "go-wind-cms/api/gen/go/access_key/service/v1"
	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/accesskey"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestAccessKeyService_Phase104(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	repo := data.NewAccessKeyRepo(bctx, entClient)
	auth := data.NewAuthenticator(bctx, nil, nil)
	rl := data.NewAccessKeyRateLimiter(bctx, rdb)
	svc := NewAccessKeyService(bctx, repo, auth, rl)

	ctx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(10, 0, 0, "", identityV1.DataScope_ALL))

	// Guards
	_, err := svc.Create(ctx, nil)
	require.Error(t, err)
	_, err = svc.Update(ctx, nil)
	require.Error(t, err)
	_, err = svc.Update(ctx, &accesskeyV1.UpdateAccessKeyRequest{Data: &accesskeyV1.AccessKey{}})
	require.Error(t, err)
	_, err = svc.Delete(ctx, nil)
	require.Error(t, err)
	_, err = svc.IssueToken(ctx, nil)
	require.Error(t, err)
	_, err = svc.ResetSecret(ctx, nil)
	require.Error(t, err)

	// Helpers
	off := accesskey.StatusOff
	on := accesskey.StatusOn
	require.Nil(t, statusProto(nil))
	require.Equal(t, accesskeyV1.AccessKey_OFF, *statusProto(&off))
	require.Equal(t, accesskeyV1.AccessKey_ON, *statusProto(&on))
	require.Nil(t, timestampOf(nil))
	zero := time.Time{}
	require.Nil(t, timestampOf(&zero))
	now := time.Now()
	require.NotNil(t, timestampOf(&now))

	// Create
	created, err := svc.Create(ctx, &accesskeyV1.CreateAccessKeyRequest{
		Data: &accesskeyV1.AccessKey{
			Name: trans.Ptr("ak-104"),
		},
	})
	require.NoError(t, err)
	require.NotEmpty(t, created.GetSecret())
	ak := created.GetData().GetAccessKey()
	sk := created.GetSecret()
	id := created.GetData().GetId()

	// List & Get
	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, listResp.GetTotal(), int64(1))
	got, err := svc.Get(ctx, &accesskeyV1.GetAccessKeyRequest{QueryBy: &accesskeyV1.GetAccessKeyRequest_Id{Id: id}})
	require.NoError(t, err)
	require.Equal(t, "ak-104", got.GetName())

	// IssueToken bad secret + unknown AK
	_, err = svc.IssueToken(ctx, &accesskeyV1.IssueTokenRequest{AccessKey: "ak-unknown", Secret: "sk-x", ClientIp: trans.Ptr("1.1.1.1")})
	require.Error(t, err)
	_, err = svc.IssueToken(ctx, &accesskeyV1.IssueTokenRequest{AccessKey: ak, Secret: "sk-wrong", ClientIp: trans.Ptr("1.1.1.2")})
	require.Error(t, err)

	// IssueToken disabled
	_, err = svc.Update(ctx, &accesskeyV1.UpdateAccessKeyRequest{
		Id:         id,
		Data:       &accesskeyV1.AccessKey{Status: accesskeyV1.AccessKey_OFF.Enum()},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status"}},
	})
	require.NoError(t, err)
	_, err = svc.IssueToken(ctx, &accesskeyV1.IssueTokenRequest{AccessKey: ak, Secret: sk, ClientIp: trans.Ptr("1.1.1.3")})
	require.Error(t, err)

	// IssueToken expired
	past := timestamppb.New(time.Now().Add(-1 * time.Hour))
	_, err = svc.Update(ctx, &accesskeyV1.UpdateAccessKeyRequest{
		Id: id,
		Data: &accesskeyV1.AccessKey{
			Status:    accesskeyV1.AccessKey_ON.Enum(),
			ExpiresAt: past,
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status", "expires_at"}},
	})
	require.NoError(t, err)
	_, err = svc.IssueToken(ctx, &accesskeyV1.IssueTokenRequest{AccessKey: ak, Secret: sk, ClientIp: trans.Ptr("1.1.1.4")})
	require.Error(t, err)

	// Re-enable & ResetSecret
	future := timestamppb.New(time.Now().Add(24 * time.Hour))
	_, err = svc.Update(ctx, &accesskeyV1.UpdateAccessKeyRequest{
		Id: id,
		Data: &accesskeyV1.AccessKey{
			Status:    accesskeyV1.AccessKey_ON.Enum(),
			ExpiresAt: future,
		},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"status", "expires_at"}},
	})
	require.NoError(t, err)

	resetResp, err := svc.ResetSecret(ctx, &accesskeyV1.ResetAccessKeySecretRequest{Id: id})
	require.NoError(t, err)
	require.NotEmpty(t, resetResp.GetSecret())
	require.NotEqual(t, sk, resetResp.GetSecret())

	// Old secret now fails
	_, err = svc.IssueToken(ctx, &accesskeyV1.IssueTokenRequest{AccessKey: ak, Secret: sk, ClientIp: trans.Ptr("1.1.1.5")})
	require.Error(t, err)

	// Delete
	_, err = svc.Delete(ctx, &accesskeyV1.DeleteAccessKeyRequest{Id: id})
	require.NoError(t, err)
}

func TestEditLockService_Phase104(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	userRepo := data.NewUserRepo(
		bctx,
		entClient,
		data.NewUserRoleRepo(bctx, entClient),
		data.NewUserOrgUnitRepo(bctx, entClient),
		data.NewUserPositionRepo(bctx, entClient),
		data.NewMembershipRepo(
			bctx,
			entClient,
			data.NewMembershipRoleRepo(bctx, entClient),
			data.NewMembershipPositionRepo(bctx, entClient),
			data.NewMembershipOrgUnitRepo(bctx, entClient),
		),
	)
	svc := NewEditLockService(bctx, rdb, userRepo)

	sysCtx := enttest.NewSystemContext(context.Background())
	u1, err := entClient.Client().User.Create().SetUsername("lock-u1").SetNickname("Alice").Save(sysCtx)
	require.NoError(t, err)
	u2, err := entClient.Client().User.Create().SetUsername("lock-u2").SetNickname("Bob").Save(sysCtx)
	require.NoError(t, err)

	ctx1 := viewer.WithContext(context.Background(), appViewer.NewUserViewer(u1.ID, 0, 0, "", identityV1.DataScope_ALL))
	ctx2 := viewer.WithContext(context.Background(), appViewer.NewUserViewer(u2.ID, 0, 0, "", identityV1.DataScope_ALL))

	// Guards
	_, err = svc.Acquire(ctx1, nil)
	require.Error(t, err)
	_, err = svc.Acquire(ctx1, &contentV1.AcquireEditLockRequest{TargetType: "bad", TargetId: 1})
	require.Error(t, err)
	_, err = svc.Acquire(context.Background(), &contentV1.AcquireEditLockRequest{TargetType: "post", TargetId: 1})
	require.Error(t, err)
	_, err = svc.Release(ctx1, nil)
	require.Error(t, err)
	_, err = svc.Release(context.Background(), &contentV1.ReleaseEditLockRequest{TargetType: "post", TargetId: 1})
	require.Error(t, err)

	// Acquire by u1
	l1, err := svc.Acquire(ctx1, &contentV1.AcquireEditLockRequest{TargetType: "post", TargetId: 42})
	require.NoError(t, err)
	require.True(t, l1.GetAcquired())
	require.Equal(t, u1.ID, l1.GetHolderId())
	require.Equal(t, "Alice", l1.GetHolderName())

	// Renew by u1
	l1b, err := svc.Acquire(ctx1, &contentV1.AcquireEditLockRequest{TargetType: "post", TargetId: 42})
	require.NoError(t, err)
	require.True(t, l1b.GetAcquired())

	// Attempt by u2 -> held by u1
	l2, err := svc.Acquire(ctx2, &contentV1.AcquireEditLockRequest{TargetType: "post", TargetId: 42})
	require.NoError(t, err)
	require.False(t, l2.GetAcquired())
	require.Equal(t, u1.ID, l2.GetHolderId())

	// Release by u2 does not drop u1's lock
	_, err = svc.Release(ctx2, &contentV1.ReleaseEditLockRequest{TargetType: "post", TargetId: 42})
	require.NoError(t, err)

	// Release by u1 drops lock
	_, err = svc.Release(ctx1, &contentV1.ReleaseEditLockRequest{TargetType: "post", TargetId: 42})
	require.NoError(t, err)

	// Helpers
	require.Equal(t, "a", firstNonEmpty("", "a", "b"))
	require.Equal(t, "", firstNonEmpty("", ""))
}

func TestFormSubmissionService_Phase104(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	ptRepo := data.NewPageTranslationRepo(bctx, entClient)
	secTrRepo := data.NewSectionTranslationRepo(bctx, entClient)
	secRepo := data.NewSectionRepo(bctx, entClient, secTrRepo)
	pageRepo := data.NewPageRepo(bctx, entClient, ptRepo, secRepo)
	formRepo := data.NewFormSubmissionRepo(bctx, entClient)
	svc := NewFormSubmissionService(bctx, formRepo, pageRepo)

	// Guards
	_, err := svc.Submit(ctx, nil)
	require.Error(t, err)
	_, err = svc.Submit(ctx, &contentV1.SubmitFormSubmissionRequest{PageId: 99999, SectionId: 1})
	require.Error(t, err)
	_, err = svc.Get(ctx, nil)
	require.Error(t, err)
	_, err = svc.Delete(ctx, nil)
	require.Error(t, err)

	// Validate helpers
	_, err = parseFormFields(map[string]string{"fields": "{bad"})
	require.Error(t, err)
	_, err = parseFormFields(map[string]string{"fields": `[{"type":"text"}]`})
	require.Error(t, err)
	require.Error(t, validateFormData([]formField{{Name: "a", Required: true}}, map[string]string{}))
	require.Error(t, validateFormData([]formField{{Name: "a"}}, map[string]string{"b": "x"}))
	require.Error(t, validateFormData([]formField{{Name: "a"}}, map[string]string{"a": strings.Repeat("x", formMaxValueBytes+1)}))
	tooMany := make(map[string]string, formMaxFields+1)
	for i := 0; i <= formMaxFields; i++ {
		tooMany[string(rune('a'+i))] = "x"
	}
	require.Error(t, validateFormData(nil, tooMany))

	// Draft page rejected
	draft, err := pageRepo.Create(ctx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Status: contentV1.Page_PAGE_STATUS_DRAFT.Enum(),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Draft")},
			},
		},
	})
	require.NoError(t, err)
	_, err = svc.Submit(ctx, &contentV1.SubmitFormSubmissionRequest{PageId: draft.GetId(), SectionId: 1})
	require.Error(t, err)

	// Published page with FORM section
	pub, err := pageRepo.Create(ctx, &contentV1.CreatePageRequest{
		Data: &contentV1.Page{
			Status: contentV1.Page_PAGE_STATUS_PUBLISHED.Enum(),
			Translations: []*contentV1.PageTranslation{
				{LanguageCode: trans.Ptr("en"), Title: trans.Ptr("Contact")},
			},
			Sections: []*contentV1.Section{
				{
					Type:   contentV1.SectionType_SECTION_TYPE_FORM.Enum(),
					Config: map[string]string{"fields": `[{"name":"email","type":"email","required":true}]`},
				},
			},
		},
	})
	require.NoError(t, err)
	secEnt, err := entClient.Client().Section.Query().First(ctx)
	require.NoError(t, err)

	// Submit valid
	sub, err := svc.Submit(ctx, &contentV1.SubmitFormSubmissionRequest{
		PageId:    pub.GetId(),
		SectionId: secEnt.ID,
		Data:      map[string]string{"email": "a@b.com"},
	})
	require.NoError(t, err)
	require.NotNil(t, sub)

	// List / Get / Delete
	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, listResp.GetTotal(), int64(1))
	got, err := svc.Get(ctx, &contentV1.GetFormSubmissionRequest{Id: sub.GetId()})
	require.NoError(t, err)
	require.Equal(t, sub.GetId(), got.GetId())
	_, err = svc.Delete(ctx, &contentV1.DeleteFormSubmissionRequest{Id: sub.GetId()})
	require.NoError(t, err)
}

func TestAiConversationAndMessageServices_Phase104(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	convRepo := data.NewAiConversationRepo(bctx, entClient)
	msgRepo := data.NewAiMessageRepo(bctx, entClient)
	convSvc := NewAiConversationService(bctx, convRepo)
	msgSvc := NewAiMessageService(bctx, msgRepo)

	ctxU1 := viewer.WithContext(context.Background(), appViewer.NewUserViewer(101, 0, 0, "", identityV1.DataScope_ALL))
	ctxU2 := viewer.WithContext(context.Background(), appViewer.NewUserViewer(202, 0, 0, "", identityV1.DataScope_ALL))

	// Guards
	_, err := convSvc.Get(ctxU1, nil)
	require.Error(t, err)
	_, err = convSvc.Get(context.Background(), &aiV1.GetAiConversationRequest{QueryBy: &aiV1.GetAiConversationRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = convSvc.Update(ctxU1, nil)
	require.Error(t, err)
	_, err = convSvc.Update(context.Background(), &aiV1.UpdateAiConversationRequest{Id: 1, Data: &aiV1.AiConversation{}})
	require.Error(t, err)
	_, err = convSvc.Delete(ctxU1, nil)
	require.Error(t, err)
	_, err = convSvc.Delete(context.Background(), &aiV1.DeleteAiConversationRequest{QueryBy: &aiV1.DeleteAiConversationRequest_Id{Id: 1}})
	require.Error(t, err)

	// Create conv owned by u1
	conv, err := convRepo.Create(sysCtx, &aiV1.AiConversation{
		UserId: trans.Ptr(int64(101)),
		Title:  trans.Ptr("conv-104"),
	})
	require.NoError(t, err)

	// Non-owner blocked
	_, err = convSvc.Get(ctxU2, &aiV1.GetAiConversationRequest{QueryBy: &aiV1.GetAiConversationRequest_Id{Id: conv.ID}})
	require.Error(t, err)
	_, err = convSvc.Update(ctxU2, &aiV1.UpdateAiConversationRequest{Id: conv.ID, Data: &aiV1.AiConversation{Title: trans.Ptr("hack")}})
	require.Error(t, err)
	_, err = convSvc.Delete(ctxU2, &aiV1.DeleteAiConversationRequest{QueryBy: &aiV1.DeleteAiConversationRequest_Id{Id: conv.ID}})
	require.Error(t, err)

	// Owner happy path
	got, err := convSvc.Get(ctxU1, &aiV1.GetAiConversationRequest{QueryBy: &aiV1.GetAiConversationRequest_Id{Id: conv.ID}})
	require.NoError(t, err)
	require.Equal(t, "conv-104", got.GetTitle())
	_, err = convSvc.Update(ctxU1, &aiV1.UpdateAiConversationRequest{
		Id:         conv.ID,
		Data:       &aiV1.AiConversation{Title: trans.Ptr("conv-104-upd")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	})
	require.NoError(t, err)

	// Message owned by u1
	msg, err := msgRepo.Create(sysCtx, &aiV1.AiMessage{
		ConversationId: trans.Ptr(conv.ID),
		UserId:         trans.Ptr(int64(101)),
		Role:           aiV1.AiRole_USER.Enum(),
		Content:        trans.Ptr("hello"),
	})
	require.NoError(t, err)

	_, err = msgSvc.Delete(ctxU2, &aiV1.DeleteAiMessageRequest{QueryBy: &aiV1.DeleteAiMessageRequest_Id{Id: msg.ID}})
	require.Error(t, err)
	_, err = msgSvc.Delete(ctxU1, &aiV1.DeleteAiMessageRequest{QueryBy: &aiV1.DeleteAiMessageRequest_Id{Id: msg.ID}})
	require.NoError(t, err)
	_, err = convSvc.Delete(ctxU1, &aiV1.DeleteAiConversationRequest{QueryBy: &aiV1.DeleteAiConversationRequest_Id{Id: conv.ID}})
	require.NoError(t, err)
}
