package service

import (
	"context"
	"encoding/json"
	"io"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	sse "github.com/tx7do/kratos-transport/transport/sse"
	"google.golang.org/grpc"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	"go-wind-cms/pkg/middleware/auth"
	"go-wind-cms/pkg/sseevent"
)

type fakeAuthTokensCli133 struct {
	authenticationV1.AuthenticationServiceClient
	tokens []string
}

func (f fakeAuthTokensCli133) GetAccessTokens(context.Context, *authenticationV1.GetAccessTokensRequest, ...grpc.CallOption) (*authenticationV1.GetAccessTokensResponse, error) {
	return &authenticationV1.GetAccessTokensResponse{AccessTokens: f.tokens}, nil
}

type fakeChatStream133 struct {
	grpc.ClientStream
	frames []*aiV1.ChatStreamFrame
	idx    int
}

func (f *fakeChatStream133) Recv() (*aiV1.ChatStreamFrame, error) {
	if f.idx >= len(f.frames) {
		return nil, io.EOF
	}
	fr := f.frames[f.idx]
	f.idx++
	return fr, nil
}

type fakeChatCli133 struct {
	aiV1.AiChatServiceClient
	frames []*aiV1.ChatStreamFrame
}

func (f fakeChatCli133) Chat(context.Context, *aiV1.ChatRequest, ...grpc.CallOption) (grpc.ServerStreamingClient[aiV1.ChatStreamFrame], error) {
	return &fakeChatStream133{frames: f.frames}, nil
}

type recordingPub133 struct {
	events []*sse.Event
}

func (r *recordingPub133) Publish(_ context.Context, _ sse.StreamID, ev *sse.Event) {
	r.events = append(r.events, ev)
}

func TestAdminSSEAndChat_Phase133(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	authCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1})

	// 1. AiChatService.Chat
	pub := &recordingPub133{}
	chatSvc := NewAiChatService(bctx, fakeChatCli133{
		frames: []*aiV1.ChatStreamFrame{
			{Frame: &aiV1.ChatStreamFrame_Chunk{Chunk: &aiV1.ChatChunkEvent{Delta: "hi"}}},
			{Frame: &aiV1.ChatStreamFrame_Tool{Tool: &aiV1.ChatToolEvent{Name: "search"}}},
			{Frame: &aiV1.ChatStreamFrame_Done{Done: &aiV1.ChatResponse{Message: &aiV1.AiMessage{Content: trans.Ptr("hi there")}}}},
		},
	}, fakeAuthTokensCli133{tokens: []string{"s1"}})
	chatSvc.RegisterAiChatPublisher(nil)
	chatSvc.RegisterAiChatPublisher(pub)

	_, err := chatSvc.Chat(authCtx, nil)
	require.Error(t, err)
	_, err = chatSvc.Chat(context.Background(), &aiV1.ChatRequest{})
	require.Error(t, err)

	resp, err := chatSvc.Chat(authCtx, &aiV1.ChatRequest{Content: trans.Ptr("hello")})
	require.NoError(t, err)
	require.Equal(t, "hi there", resp.GetMessage().GetContent())
	require.Len(t, pub.events, 2)

	// EOF without done frame
	eofSvc := NewAiChatService(bctx, fakeChatCli133{}, fakeAuthTokensCli133{tokens: []string{"s1"}})
	_, err = eofSvc.Chat(authCtx, &aiV1.ChatRequest{Content: trans.Ptr("hello")})
	require.Error(t, err)

	// noop publisher
	(noopAiChatPublisher{}).Publish(context.Background(), "s1", &sse.Event{})

	// 2. AiAgentService.StartAgentRunSubscriber + pushAgentRunFrames
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	agentPub := &recordingPub133{}
	agentSvc := NewAiAgentService(bctx, nil)
	agentSvc.agentRunPublisher = agentPub
	agentSvc.StartAgentRunSubscriber(nil, fakeAuthTokensCli133{tokens: []string{"s1"}})
	agentSvc.StartAgentRunSubscriber(rdb, fakeAuthTokensCli133{tokens: []string{"s1"}})

	evBytes, _ := json.Marshal(sseevent.AgentRunEvent{UserID: 1, Frame: json.RawMessage(`{"step":1}`)})
	require.NoError(t, rdb.Publish(context.Background(), sseevent.RedisChannelAgentRun, evBytes).Err())
	time.Sleep(100 * time.Millisecond)

	// 3. InternalMessageService.StartNotifySubscriber / StopNotifySubscriber
	imPub := &recordingPub133{}
	imSvc := NewInternalMessageService(bctx, nil, nil, nil, fakeAuthTokensCli133{tokens: []string{"s1"}}, nil, authenticationV1.ClientType_admin)
	imSvc.RegisterInternalMessagePublisher(imPub)
	imSvc.StartNotifySubscriber(nil)
	imSvc.StartNotifySubscriber(rdb)
	nevBytes, _ := json.Marshal(sseevent.NotifyEvent{UserID: 1, Title: "hi", Content: "body"})
	require.NoError(t, rdb.Publish(context.Background(), sseevent.RedisChannelNotify, nevBytes).Err())
	time.Sleep(100 * time.Millisecond)
	imSvc.StopNotifySubscriber()
	_ = trans.Ptr("ok")
}
