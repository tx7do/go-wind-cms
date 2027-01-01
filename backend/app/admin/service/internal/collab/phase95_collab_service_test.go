package collab

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/reearth/ygo/crdt"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
)

type fakeCollabPostCli95 struct{ contentV1.PostServiceClient }

func (f *fakeCollabPostCli95) Get(context.Context, *contentV1.GetPostRequest, ...grpc.CallOption) (*contentV1.Post, error) {
	return &contentV1.Post{
		Id: trans.Ptr(int64(1)),
		Translations: []*contentV1.PostTranslation{
			{LanguageCode: trans.Ptr("en"), Content: trans.Ptr("<p>Hello collab 95</p>")},
		},
	}, nil
}

func TestCollabService_Phase95(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)

	// New with nil persistence (memory-only)
	svc := New(bctx, nil, nil, &fakeCollabPostCli95{}, nil, []string{"http://localhost:15999"})
	require.NotNil(t, svc)
	require.NotNil(t, svc.Handler())

	// trackRoom & CloseRoomsByPrefix
	svc.trackRoom("post:1:en", true)
	svc.trackRoom("post:2:en", true)
	svc.CloseRoomsByPrefix("post:1:")
	svc.trackRoom("post:2:en", false)

	// seedRoom skip page, skip invalid, seed post HTML
	doc := crdt.New()
	svc.seedRoom("page:1:en", doc)
	svc.seedRoom("invalid-room", doc)
	svc.seedRoom("post:1:en", doc)

	// Shutdown
	require.NoError(t, svc.Shutdown(context.Background()))
}
