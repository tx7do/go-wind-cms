package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	configV1 "go-wind-cms/api/gen/go/config/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/aiprovider"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/constants"
)

func TestCommentModerationAI_Phase175(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	cfgRepo := data.NewConfigRepo(bctx, entClient, nil)
	provRepo := data.NewAiProviderRepo(bctx, entClient)
	usageRepo := data.NewAiUsageLogRepo(bctx, entClient)

	svc := &CommentService{
		log:        bctx.NewLoggerHelper("comment/test"),
		configRepo: cfgRepo,
		aiDeps: &CommentAIModerationDeps{
			ProviderRepo: provRepo,
			UsageLogRepo: usageRepo,
		},
	}

	// Config disabled -> nil
	require.NoError(t, svc.moderateCommentAI(ctx, "hello"))

	// Enable moderation config
	require.NoError(t, cfgRepo.Create(ctx, &configV1.CreateConfigRequest{
		Data: &configV1.Config{
			Key:       trans.Ptr(constants.ConfigKeyCommentAIModeration),
			Value:     trans.Ptr("true"),
			ValueType: configV1.Config_BOOL.Enum(),
		},
	}))

	// Empty content -> nil
	require.NoError(t, svc.moderateCommentAI(ctx, "   "))

	// No enabled provider -> fail-open (nil)
	require.NoError(t, svc.moderateCommentAI(ctx, "normal comment"))

	// Mock OpenAI chat completion returning spam=true
	verdictJSON := `{"id":"chatcmpl-1","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"{\"spam\":true,\"reason\":\"buy crypto\"}"}}],"usage":{"prompt_tokens":10,"completion_tokens":5,"total_tokens":15}}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(verdictJSON))
	}))
	defer srv.Close()

	_, err := entClient.Client().AiProvider.Create().
		SetName("mock175").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetBaseURL(srv.URL + "/v1").
		SetAPIKey("sk-test-175").
		SetModelName("gpt-mock").
		SetIsDefault(true).
		SetIsEnabled(true).
		Save(ctx)
	require.NoError(t, err)

	// Spam rejected
	require.Error(t, svc.moderateCommentAI(ctx, "buy crypto now!!!"))

	// Clean comment accepted
	verdictJSON = `{"id":"chatcmpl-2","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"{\"spam\":false,\"reason\":\"ok\"}"}}],"usage":{"prompt_tokens":8,"completion_tokens":4,"total_tokens":12}}`
	require.NoError(t, svc.moderateCommentAI(ctx, "great post, thanks!"))

	// Empty choices -> fail-open
	verdictJSON = `{"id":"chatcmpl-3","object":"chat.completion","choices":[],"usage":{"total_tokens":0}}`
	require.NoError(t, svc.moderateCommentAI(ctx, "hello again"))
}

func TestReviewLogAndSearchHelpers_Phase175(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	rlSvc := NewReviewLogService(bctx, data.NewReviewLogRepo(bctx, entClient))
	_, err := rlSvc.List(ctx, &contentV1.ListReviewLogsRequest{})
	require.Error(t, err)
	listResp, err := rlSvc.List(ctx, &contentV1.ListReviewLogsRequest{EntityType: "post", EntityId: 1})
	require.NoError(t, err)
	require.NotNil(t, listResp)

	cntResp, err := rlSvc.Count(ctx, &contentV1.CountReviewLogsRequest{EntityType: "post", EntityId: 1})
	require.NoError(t, err)
	require.Equal(t, int64(0), cntResp.GetCount())

	// tenantIDFromGlobalMetadata with empty ctx
	require.Equal(t, int64(0), tenantIDFromGlobalMetadata(context.Background()))
}
