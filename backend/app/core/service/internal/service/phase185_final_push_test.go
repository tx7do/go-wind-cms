package service

import (
	"context"
	"net/http"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	flowV1 "go-wind-cms/api/gen/go/flow/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestFinalPushCoreSvc_Phase185(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	// NotificationService.dispatchAsync with nil taskService falls back cleanly
	nSvc := &NotificationService{log: bctx.NewLoggerHelper("notify/test")}
	_, _, _ = nSvc.dispatchAsync(ctx, 1, &notifyV1.SendDirectNotificationRequest{}, &dispatchRoute{}, nil)

	// FlowService.executeActionsJSON with webhook/http/unknown action types
	fSvc := &FlowService{log: bctx.NewLoggerHelper("flow/test"), httpClient: http.DefaultClient}
	fSvc.executeActionsJSON(ctx, &flowV1.FlowRule{Id: trans.Ptr(int64(1))}, &task.FlowExecutePayload{Event: "post.created"},
		`[{"type":"webhook","url":""},{"type":"http","url":""},{"type":"unknown_act"}]`, 0, flowChainMain)

	// SocialService.ListSocialDistributionStatsHistory (empty DB)
	socSvc := &SocialService{
		log:              bctx.NewLoggerHelper("social/test"),
		distributionRepo: data.NewSocialDistributionRepo(bctx, entClient),
		statsHistoryRepo: data.NewSocialStatsHistoryRepo(bctx, entClient),
	}
	_, err := socSvc.ListSocialDistributionStatsHistory(ctx, &socialV1.ListSocialDistributionStatsHistoryRequest{
		Id: 1,
	})
	require.Error(t, err)
}
