package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/ent/aiprovider"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestAiAgentServiceAndEngine_DeepWaveH(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	srv := newMockOpenAIServer(t, func(_ map[string]any) string {
		return "Agent LLM answer"
	})

	_, err := entClient.Client().AiProvider.Create().
		SetName("MockAgentOpenAI").
		SetModelType(aiprovider.ModelTypeCLOUD).
		SetModelName("gpt-4o-mini").
		SetBaseURL(srv.URL + "/v1").
		SetAPIKey("sk-test-plain").
		SetIsEnabled(true).
		SetIsDefault(true).
		Save(ctx)
	require.NoError(t, err)

	provRepo := data.NewAiProviderRepo(bctx, entClient)
	usageRepo := data.NewAiUsageLogRepo(bctx, entClient)
	appRepo := data.NewAiAgentAppRepo(bctx, entClient)
	runRepo := data.NewAiAgentRunRepo(bctx, entClient)
	svc := NewAiAgentService(bctx, appRepo, runRepo, provRepo, nil, usageRepo, nil)

	// Helpers
	u := int64(9)
	s := "hi"
	require.Equal(t, int64(9), derefAgentUint(&u))
	require.Equal(t, int64(0), derefAgentUint(nil))
	require.Equal(t, int64(9), derefAgentUint32(&u))
	require.Equal(t, int64(0), derefAgentUint32(nil))
	require.Equal(t, "hi", derefAgentStr(&s))
	require.Equal(t, "", derefAgentStr(nil))
	require.Equal(t, "v", agentDataString(map[string]any{"k": "v"}, "k"))
	require.Equal(t, "", agentDataString(nil, "k"))
	require.Len(t, agentDataSlice(map[string]any{"arr": []any{"a", "b"}}, "arr"), 2)
	require.Nil(t, agentDataSlice(nil, "arr"))

	// Build LLM executor & invoke directly via mock OpenAI
	llmFn := svc.runLLMForAgent(0, 0)
	require.NotNil(t, llmFn)
	_, _, _ = llmFn(ctx, &agentGraphNode{ID: "llm1", Type: "llm"}, "Be concise", "Say hello")

	// Create app with start -> end graph and run it (verifies Create/Run/Delete end-to-end)
	graphJSON := `{
		"nodes": [
			{"id":"start","type":"start","data":{"inputs":["question"]}},
			{"id":"end","type":"end","data":{"output":"Echo: {{start.question}}"}}
		],
		"edges": [
			{"id":"e1","source":"start","target":"end"}
		]
	}`
	app, err := svc.Create(ctx, &aiV1.CreateAiAgentAppRequest{
		Data: &aiV1.AiAgentApp{
			Name:      trans.Ptr("WaveH Agent"),
			Graph:     trans.Ptr(graphJSON),
			Enabled: trans.Ptr(true),
		},
	})
	require.NoError(t, err)
	appID := app.GetId()

	run, err := svc.Run(ctx, &aiV1.RunAiAgentAppRequest{
		Id:    appID,
		Input: map[string]string{"question": "What is GoWind CMS?"},
	})
	require.NoError(t, err)
	require.Contains(t, run.GetOutput(), "What is GoWind CMS?")

	// Invalid graph tests
	require.Error(t, svc.validateGraphOrBadRequest("not json"))
	require.Error(t, svc.validateGraphOrBadRequest(`{"nodes":[],"edges":[]}`))

	// Cleanup
	_, err = svc.Delete(ctx, &aiV1.DeleteAiAgentAppRequest{Id: appID})
	require.NoError(t, err)
}
