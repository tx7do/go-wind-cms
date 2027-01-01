package service

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestSocialNotifyAndAgentPublish_Phase138(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	// SocialService.notifyPublishResult (success with URL, fail with empty account name, nil msgSvc)
	imrRepo := data.NewInternalMessageRecipientRepo(bctx, entClient)
	imRepo := data.NewInternalMessageRepo(bctx, entClient, imrRepo)
	imcRepo := data.NewInternalMessageCategoryRepo(bctx, entClient)
	uRepo := data.NewUserRepo(
		bctx, entClient,
		data.NewUserRoleRepo(bctx, entClient),
		data.NewUserOrgUnitRepo(bctx, entClient),
		data.NewUserPositionRepo(bctx, entClient),
		data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient)),
	)
	u, err := entClient.Client().User.Create().SetUsername("social138").Save(sysCtx)
	require.NoError(t, err)
	imSvc := NewInternalMessageService(bctx, imRepo, imcRepo, imrRepo, uRepo, nil, nil)
	sSvc := &SocialService{
		log:                bctx.NewLoggerHelper("social/test"),
		internalMessageSvc: imSvc,
	}

	d := &socialV1.SocialDistribution{
		Id:        trans.Ptr(int64(138)),
		AccountId: trans.Ptr(int64(5)),
		CreatedBy: trans.Ptr(u.ID),
	}
	sSvc.notifyPublishResult(d, "MyDevTo", true, "https://dev.to/post/1")
	sSvc.notifyPublishResult(d, "", false, "timeout")
	// CreatedBy == 0 -> early return
	sSvc.notifyPublishResult(&socialV1.SocialDistribution{CreatedBy: trans.Ptr(int64(0))}, "", true, "")
	// enqueuePublish with nil taskService (future & past)
	dFuture := &socialV1.SocialDistribution{Id: trans.Ptr(int64(1)), PublishTime: timestamppb.New(time.Now().Add(time.Hour))}
	require.NoError(t, sSvc.enqueuePublish(dFuture))

	// AiAgentService.publishAgentFrame with miniredis (happy path + closed redis warn path)
	mr, err := miniredis.Run()
	require.NoError(t, err)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer func() { _ = rdb.Close() }()

	aSvc := &AiAgentService{
		log: bctx.NewLoggerHelper("ai-agent/test"),
		rdb: rdb,
	}
	aSvc.publishAgentFrame(sysCtx, 1, &aiV1.AgentRunEvent{RunId: 10})

	// searchKnowledgeForAgent with no baseId configured
	fn := aSvc.searchKnowledgeForAgent(1, 0)
	_, _, err = fn(sysCtx, &agentGraphNode{ID: "k1", Data: map[string]any{}}, "hello")
	require.Error(t, err)

	// Closed redis -> publishAgentFrame logs warning and returns cleanly
	mr.Close()
	aSvc.publishAgentFrame(sysCtx, 1, &aiV1.AgentRunEvent{RunId: 11})
}
