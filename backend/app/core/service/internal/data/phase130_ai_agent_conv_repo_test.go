package data

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestAiAgentRunAndConversation_Phase130(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testBootstrapContext()
	ctx := enttest.NewSystemContext(context.Background())

	// 1. AiAgentRunRepo.CreateRunning + SetPending + SettleResult
	runRepo := NewAiAgentRunRepo(bctx, entClient)
	runID, err := runRepo.CreateRunning(ctx, 1, `{"q":"hi"}`, 1, 0)
	require.NoError(t, err)
	require.NoError(t, runRepo.SetPending(ctx, runID, `[{"id":"n1"}]`, "n2", "waiting", AgentRunTokens{}, 100))
	gotRun, err := runRepo.GetStatusEntity(ctx, runID)
	require.NoError(t, err)
	require.NotNil(t, gotRun)

	// 2. AiConversationRepo.Update
	convRepo := NewAiConversationRepo(bctx, entClient)
	conv, err := convRepo.Create(ctx, &aiV1.AiConversation{
		UserId: trans.Ptr(int64(1)),
		Title:  trans.Ptr("Conv 130"),
	})
	require.NoError(t, err)
	require.Error(t, convRepo.Update(ctx, nil))
	require.NoError(t, convRepo.Update(ctx, &aiV1.UpdateAiConversationRequest{
		Id:         conv.ID,
		Data:       &aiV1.AiConversation{Title: trans.Ptr("Conv 130 U")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"title"}},
	}))
}
