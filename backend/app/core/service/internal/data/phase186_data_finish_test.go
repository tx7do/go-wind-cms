package data

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestDataFinishErrPaths_Phase186(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	errClient := newErrEntClient152(t, "phase186")
	ctx := enttest.NewSystemContext(context.Background())

	// ContentModelRepo error paths
	cmRepo := NewContentModelRepo(bctx, errClient)
	_, err := cmRepo.Create(ctx, &contentV1.CreateContentModelRequest{
		Data: &contentV1.ContentModel{Code: trans.Ptr("m186")},
	})
	require.Error(t, err)
	_, err = cmRepo.Update(ctx, &contentV1.UpdateContentModelRequest{
		Id:   1,
		Data: &contentV1.ContentModel{Code: trans.Ptr("m186-u")},
	})
	require.Error(t, err)
	_, err = cmRepo.SaveComponentFieldDefinitions(ctx, 1, []*contentV1.FieldDefinition{
		{Name: trans.Ptr("f1")},
	})
	require.Error(t, err)

	// NotificationChannelRepo error paths
	chRepo := NewNotificationChannelRepo(bctx, errClient)
	_, _, err = chRepo.GetFirstEnabledSettingsRaw(ctx, []string{"EXT_DINGTALK"})
	require.Error(t, err)
	_, _, _, err = chRepo.GetSettingsRaw(ctx, 1)
	require.Error(t, err)
	_, err = chRepo.GetDecryptedSmsAccount(ctx, 1)
	require.Error(t, err)
	_, err = chRepo.GetFirstEnabledSmsChannel(ctx)
	require.Error(t, err)

	// NavigationItemRepo error paths
	navRepo := NewNavigationItemRepo(bctx, errClient)
	_, err = navRepo.Create(ctx, &siteV1.NavigationItem{NavigationId: trans.Ptr(int64(1))})
	require.Error(t, err)
	_, err = navRepo.Update(ctx, &siteV1.UpdateNavigationItemRequest{
		Id:   1,
		Data: &siteV1.NavigationItem{},
	})
	require.Error(t, err)
	require.Error(t, navRepo.Delete(ctx, &siteV1.DeleteNavigationItemRequest{QueryBy: &siteV1.DeleteNavigationItemRequest_Id{Id: 1}}))
}
