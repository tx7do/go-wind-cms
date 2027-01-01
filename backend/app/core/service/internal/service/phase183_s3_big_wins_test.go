package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/task"
)

func TestTaskAsyncBackupFull_Phase183(t *testing.T) {
	_, mc := newMockS3BackupServer182(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)

	taskSvc := &TaskService{
		log:         bctx.NewLoggerHelper("task/test"),
		backupRepo:  data.NewBackupRepo(bctx, entClient),
		minioClient: mc,
	}

	require.NoError(t, taskSvc.AsyncBackup("backup", &task.BackupTaskData{Name: "phase183"}))
}

func TestSocialResolveMediaHappyS3_Phase183(t *testing.T) {
	_, mc := newMockS3BackupServer182(t)
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	mSP, err := entClient.Client().MediaAsset.Create().
		SetTenantID(1).
		SetTitle("sp183").
		SetMimeType("image/png").
		SetStoragePath("files/img/pic.png").
		SetURL("https://example.com/pic.png").
		Save(ctx)
	require.NoError(t, err)

	mSPNoSlash, err := entClient.Client().MediaAsset.Create().
		SetTenantID(1).
		SetTitle("sp183-flat").
		SetMimeType("image/png").
		SetStoragePath("flat.png").
		SetURL("https://example.com/flat.png").
		Save(ctx)
	require.NoError(t, err)

	svc := &SocialService{
		log:            bctx.NewLoggerHelper("social/test"),
		mediaAssetRepo: data.NewMediaAssetRepo(bctx, entClient, nil),
		fileRepo:       data.NewFileRepo(bctx, entClient),
		mc:             mc,
	}

	got := svc.resolveMedia(ctx, []int64{mSP.ID, mSPNoSlash.ID})
	require.Len(t, got, 2)
}
