package data

import (
	"context"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestMoreCoreRepoErrPaths_Phase166(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	errClient := newErrEntClient152(t, "phase166")
	ctx := enttest.NewSystemContext(context.Background())

	// RoleRepo
	rpRepo := NewRolePermissionRepo(bctx, errClient)
	urRepo := NewUserRoleRepo(bctx, errClient)
	roleRepo := NewRoleRepo(bctx, errClient, rpRepo, nil, nil, urRepo)
	_, err := roleRepo.Get(ctx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Id{Id: 1}})
	require.Error(t, err)
	require.Error(t, roleRepo.Delete(ctx, &permissionV1.DeleteRoleRequest{QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: 1}}))
	_, err = roleRepo.CanAssignRole(ctx, 1)
	require.Error(t, err)
	_, err = roleRepo.Count(ctx, nil)
	require.Error(t, err)

	// NotificationChannelRepo
	chRepo := NewNotificationChannelRepo(bctx, errClient)
	_, err = chRepo.Create(ctx, &notifyV1.CreateNotificationChannelRequest{
		Data: &notifyV1.NotificationChannel{
			Name:    trans.Ptr("ch166"),
			Type:    notifyV1.NotificationChannel_WEBHOOK.Enum(),
			Enabled: trans.Ptr(true),
		},
	}, 1)
	require.Error(t, err)
	_, err = chRepo.Update(ctx, &notifyV1.UpdateNotificationChannelRequest{
		Id:   1,
		Data: &notifyV1.NotificationChannel{Name: trans.Ptr("ch166-u")},
	})
	require.Error(t, err)

	// PostRepo
	postRepo := NewPostRepo(bctx, errClient, nil, nil, nil)
	_, err = postRepo.IsExist(ctx, 1)
	require.Error(t, err)
	_, err = postRepo.ListDueScheduledPostIDs(ctx, time.Now())
	require.Error(t, err)
	_, err = postRepo.UpdateTranslation(ctx, &contentV1.UpdatePostTranslationRequest{
		Id:   1,
		Data: &contentV1.PostTranslation{Title: trans.Ptr("t")},
	})
	require.Error(t, err)

	// PageRepo
	pageRepo := NewPageRepo(bctx, errClient, nil, nil)
	_, err = pageRepo.IsExist(ctx, 1)
	require.Error(t, err)
	_, err = pageRepo.UpdateTranslation(ctx, &contentV1.UpdatePageTranslationRequest{
		Id:   1,
		Data: &contentV1.PageTranslation{Title: trans.Ptr("t")},
	})
	require.Error(t, err)
}
