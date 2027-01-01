package service

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/aiprovider"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func TestChatAndTenantDeep_Phase90(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())
	uCtx := viewer.WithContext(ctx, appViewer.NewUserViewer(1, 0, 0, "", 0))

	// 1. AiChatService streaming SSE happy path
	sseSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		_, _ = fmt.Fprint(w, "data: {\"id\":\"c90\",\"object\":\"chat.completion.chunk\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"Hello \"}}]}\n\n")
		_, _ = fmt.Fprint(w, "data: {\"id\":\"c90\",\"object\":\"chat.completion.chunk\",\"choices\":[{\"index\":0,\"delta\":{\"content\":\"world!\"},\"finish_reason\":\"stop\"}],\"usage\":{\"prompt_tokens\":4,\"completion_tokens\":2,\"total_tokens\":6}}\n\n")
		_, _ = fmt.Fprint(w, "data: [DONE]\n\n")
		if flusher != nil {
			flusher.Flush()
		}
	}))
	defer sseSrv.Close()

	_, err := entClient.Client().AiProvider.Create().
		SetName("sse-prov-90").
		SetBaseURL(sseSrv.URL + "/v1").
		SetAPIKey("sk-sse-90").
		SetModelName("gpt-4o-mini").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetIsDefault(true).
		SetIsEnabled(true).
		Save(ctx)
	require.NoError(t, err)

	chatSvc := NewAiChatService(
		bctx,
		data.NewAiConversationRepo(bctx, entClient),
		data.NewAiMessageRepo(bctx, entClient),
		data.NewAiProviderRepo(bctx, entClient),
		data.NewAiUsageLogRepo(bctx, entClient),
		data.NewAiKnowledgeRepo(bctx, entClient),
		entClient,
	)
	stream := &fakeChatStream89{ctx: uCtx}
	err = chatSvc.Chat(&aiV1.ChatRequest{
		Content:        trans.Ptr("Say hello"),
		OperatorUserId: trans.Ptr(int64(1)),
	}, stream)
	require.NoError(t, err)
	require.NotEmpty(t, stream.frames)

	// 2. TenantService full CRUD + CreateTenantWithAdminUser
	tRepo := data.NewTenantRepo(bctx, entClient)
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uouRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	mRepo := data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), rpRepo)
	roleRepo := data.NewRoleRepo(bctx, entClient, rpRepo, permRepo, data.NewRoleMetadataRepo(bctx, entClient), urRepo)
	cfgRepo := data.NewConfigRepoForTest(entClient)
	credRepo := data.NewUserCredentialRepo(bctx, entClient, password.NewBCryptCrypto(), cfgRepo)

	tSvc := NewTenantService(bctx, tRepo, userRepo, credRepo, roleRepo)
	ten, err := tSvc.Create(ctx, &identityV1.CreateTenantRequest{
		Data: &identityV1.Tenant{
			Name:   trans.Ptr("Tenant90"),
			Code:   trans.Ptr("t90"),
			Domain: trans.Ptr("t90.example.com"),
			Status: identityV1.Tenant_ON.Enum(),
		},
	})
	require.NoError(t, err)
	require.NotNil(t, ten)

	_, err = tSvc.Get(ctx, &identityV1.GetTenantRequest{QueryBy: &identityV1.GetTenantRequest_Id{Id: ten.GetId()}})
	require.NoError(t, err)
	_, err = tSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	cnt, err := tSvc.Count(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.GreaterOrEqual(t, cnt.GetCount(), int64(1))
	resDom, err := tSvc.ResolveTenantByDomain(ctx, &identityV1.ResolveTenantByDomainRequest{Domain: "t90.example.com"})
	require.NoError(t, err)
	require.Equal(t, ten.GetId(), resDom.GetTenantId())
	ex, err := tSvc.TenantExists(ctx, &identityV1.TenantExistsRequest{Code: "t90"})
	require.NoError(t, err)
	require.NotNil(t, ex)
	_, err = tSvc.Update(ctx, &identityV1.UpdateTenantRequest{
		Id:         ten.GetId(),
		Data:       &identityV1.Tenant{Name: trans.Ptr("Tenant90-U")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)
	_, err = tSvc.Delete(ctx, &identityV1.DeleteTenantRequest{QueryBy: &identityV1.DeleteTenantRequest_Id{Id: ten.GetId()}})
	require.NoError(t, err)

	// CreateTenantWithAdminUser
	_, _ = tSvc.CreateTenantWithAdminUser(ctx, &identityV1.CreateTenantWithAdminUserRequest{
		Tenant: &identityV1.Tenant{
			Name:   trans.Ptr("TenantAdmin90"),
			Code:   trans.Ptr("ta90"),
			Status: identityV1.Tenant_ON.Enum(),
		},
		User: &identityV1.User{
			Username: trans.Ptr("ta90_admin"),
			Nickname: trans.Ptr("Admin 90"),
		},
		Password: "InitPass123!",
	})
}
