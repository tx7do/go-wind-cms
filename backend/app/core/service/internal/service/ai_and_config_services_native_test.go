package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	configV1 "go-wind-cms/api/gen/go/config/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestAiConfigAndLoginPolicyServicesNativeSqlite(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. AiProviderService
	provRepo := data.NewAiProviderRepo(bctx, entClient)
	provSvc := NewAiProviderService(bctx, provRepo)
	_, err := provSvc.Create(ctx, &aiV1.CreateAiProviderRequest{
		Data: &aiV1.AiProvider{
			Name:      trans.Ptr("Mock OpenAI"),
			ModelName: trans.Ptr("gpt-4o-mini"),
			BaseUrl:   trans.Ptr("https://api.example.com/v1"),
			ApiKey:    trans.Ptr("sk-test"),
			IsEnabled: trans.Ptr(true),
		},
	})
	require.NoError(t, err)

	pList, err := provSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), pList.GetTotal())
	provID := pList.GetItems()[0].GetId()

	gotProv, err := provSvc.Get(ctx, &aiV1.GetAiProviderRequest{QueryBy: &aiV1.GetAiProviderRequest_Id{Id: provID}})
	require.NoError(t, err)
	require.Equal(t, "Mock OpenAI", gotProv.GetName())

	_, err = provSvc.Update(ctx, &aiV1.UpdateAiProviderRequest{
		Id:         provID,
		Data:       &aiV1.AiProvider{Name: trans.Ptr("Mock OpenAI v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"name"}},
	})
	require.NoError(t, err)

	// 2. AiConversationService & AiMessageService (List)
	convRepo := data.NewAiConversationRepo(bctx, entClient)
	convSvc := NewAiConversationService(bctx, convRepo)
	cList, err := convSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(0), cList.GetTotal())

	msgRepo := data.NewAiMessageRepo(bctx, entClient)
	msgSvc := NewAiMessageService(bctx, msgRepo)
	mList, err := msgSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(0), mList.GetTotal())

	// 3. AiUsageLogService
	usageRepo := data.NewAiUsageLogRepo(bctx, entClient)
	usageSvc := NewAiUsageLogService(bctx, usageRepo, provRepo)
	uList, err := usageSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(0), uList.GetTotal())

	// 4. ConfigService (seeds built-in keys on construction!)
	cfgRepo := data.NewConfigRepoForTest(entClient)
	cfgSvc := NewConfigService(bctx, cfgRepo)
	_, err = cfgSvc.Create(ctx, &configV1.CreateConfigRequest{
		Data: &configV1.Config{
			Key:   trans.Ptr("custom.test.key"),
			Value: trans.Ptr("hello"),
			Name:  trans.Ptr("Test Key"),
		},
	})
	require.NoError(t, err)

	cfgList, err := cfgSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(50))})
	require.NoError(t, err)
	require.GreaterOrEqual(t, cfgList.GetTotal(), int64(1))
	var cfgID int64
	for _, item := range cfgList.GetItems() {
		if item.GetKey() == "custom.test.key" {
			cfgID = item.GetId()
			break
		}
	}
	require.NotZero(t, cfgID)

	_, err = cfgSvc.Get(ctx, &configV1.GetConfigRequest{QueryBy: &configV1.GetConfigRequest_Id{Id: cfgID}})
	require.NoError(t, err)

	_, err = cfgSvc.Update(ctx, &configV1.UpdateConfigRequest{
		Id:         cfgID,
		Data:       &configV1.Config{Value: trans.Ptr("world")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"value"}},
	})
	require.NoError(t, err)

	_, err = cfgSvc.Delete(ctx, &configV1.DeleteConfigRequest{QueryBy: &configV1.DeleteConfigRequest_Id{Id: cfgID}})
	require.NoError(t, err)

	// 5. LoginPolicyService
	lpRepo := data.NewLoginPolicyRepo(bctx, entClient)
	lpSvc := NewLoginPolicyService(bctx, lpRepo)
	_, err = lpSvc.Create(ctx, &authenticationV1.CreateLoginPolicyRequest{
		Data: &authenticationV1.LoginPolicy{
			Type:   authenticationV1.LoginPolicy_BLACKLIST.Enum(),
			Method: authenticationV1.LoginPolicy_IP.Enum(),
			Value:  trans.Ptr("10.0.0.1"),
		},
	})
	require.NoError(t, err)

	lpList, err := lpSvc.List(ctx, &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))})
	require.NoError(t, err)
	require.Equal(t, int64(1), lpList.GetTotal())
	lpID := lpList.GetItems()[0].GetId()

	_, err = lpSvc.Get(ctx, &authenticationV1.GetLoginPolicyRequest{QueryBy: &authenticationV1.GetLoginPolicyRequest_Id{Id: lpID}})
	require.NoError(t, err)

	_, err = lpSvc.Update(ctx, &authenticationV1.UpdateLoginPolicyRequest{
		Id:         lpID,
		Data:       &authenticationV1.LoginPolicy{Value: trans.Ptr("10.0.0.2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"value"}},
	})
	require.NoError(t, err)

	_, err = lpSvc.Delete(ctx, &authenticationV1.DeleteLoginPolicyRequest{QueryBy: &authenticationV1.DeleteLoginPolicyRequest_Id{Id: lpID}})
	require.NoError(t, err)

	// Cleanup AI
	_, err = provSvc.Delete(ctx, &aiV1.DeleteAiProviderRequest{QueryBy: &aiV1.DeleteAiProviderRequest_Id{Id: provID}})
	require.NoError(t, err)
}
