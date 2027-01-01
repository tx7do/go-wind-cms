package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"github.com/tx7do/kratos-transport/transport/sse"
	"google.golang.org/grpc"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	"go-wind-cms/pkg/middleware/auth"
	"go-wind-cms/pkg/sseevent"
)

type fakeIMPub77 struct{ published int }

func (p *fakeIMPub77) Publish(context.Context, sse.StreamID, *sse.Event) { p.published++ }

type fakeIMCli77 struct{ internalMessageV1.InternalMessageServiceClient }

func (f *fakeIMCli77) CreateMessage(context.Context, *internalMessageV1.CreateInternalMessageRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessage, error) {
	return &internalMessageV1.InternalMessage{Id: trans.Ptr(int64(10)), Title: trans.Ptr("Hi"), Content: trans.Ptr("Body")}, nil
}

type fakeIMRCli77 struct{ internalMessageV1.InternalMessageRecipientServiceClient }

func (f *fakeIMRCli77) Create(context.Context, *internalMessageV1.CreateInternalMessageRecipientRequest, ...grpc.CallOption) (*internalMessageV1.InternalMessageRecipient, error) {
	return &internalMessageV1.InternalMessageRecipient{Id: trans.Ptr(int64(20))}, nil
}

type fakeUserCli77 struct{ identityV1.UserServiceClient }

func (f *fakeUserCli77) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*identityV1.ListUserResponse, error) {
	return &identityV1.ListUserResponse{
		Items: []*identityV1.User{
			{Id: trans.Ptr(int64(1)), TenantId: trans.Ptr(int64(5))},
			{Id: trans.Ptr(int64(2)), TenantId: trans.Ptr(int64(99))},
		},
	}, nil
}
func (f *fakeUserCli77) Get(_ context.Context, req *identityV1.GetUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	if req.GetId() == 2 {
		return &identityV1.User{Id: trans.Ptr(int64(2)), TenantId: trans.Ptr(int64(99))}, nil
	}
	return &identityV1.User{Id: trans.Ptr(req.GetId()), TenantId: trans.Ptr(int64(5))}, nil
}

type fakeAuthTokCli77 struct{ authenticationV1.AuthenticationServiceClient }

func (f *fakeAuthTokCli77) GetAccessTokens(context.Context, *authenticationV1.GetAccessTokensRequest, ...grpc.CallOption) (*authenticationV1.GetAccessTokensResponse, error) {
	return &authenticationV1.GetAccessTokensResponse{AccessTokens: []string{"tok-1"}}, nil
}

func TestAdminInternalMsgSweep_Phase77(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)
	pub := &fakeIMPub77{}
	svc := NewInternalMessageService(bctx, &fakeIMCli77{}, nil, &fakeIMRCli77{}, &fakeAuthTokCli77{}, &fakeUserCli77{}, authenticationV1.ClientType_admin)
	svc.internalMessagePublisher = pub

	tenantCtx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:   10,
		TenantId: trans.Ptr(int64(5)),
	})

	// TargetAll skips user 2 (tenant 99 != 5)
	resp, err := svc.SendMessage(tenantCtx, &internalMessageV1.SendMessageRequest{
		Title:     trans.Ptr("T"),
		Content:   "C",
		TargetAll: trans.Ptr(true),
	})
	require.NoError(t, err)
	require.Equal(t, int64(10), resp.GetMessageId())
	require.Equal(t, 1, pub.published)

	// Single recipient allowed vs blocked cross-tenant
	require.True(t, svc.isRecipientAllowed(tenantCtx, 1, 5))
	require.False(t, svc.isRecipientAllowed(tenantCtx, 2, 5))
	_, err = svc.SendMessage(tenantCtx, &internalMessageV1.SendMessageRequest{
		Title:           trans.Ptr("T2"),
		Content:         "C2",
		RecipientUserId: trans.Ptr(int64(1)),
	})
	require.NoError(t, err)

	// TargetUserIds list
	_, err = svc.SendMessage(tenantCtx, &internalMessageV1.SendMessageRequest{
		Title:         trans.Ptr("T3"),
		Content:       "C3",
		TargetUserIds: []int64{1, 2},
	})
	require.NoError(t, err)

	// pushRealtimeNotify
	svc.pushRealtimeNotify(tenantCtx, sseevent.NotifyEvent{UserID: 1, Title: "N", Content: "B"})
}
