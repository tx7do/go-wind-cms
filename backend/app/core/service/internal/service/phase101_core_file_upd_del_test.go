package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestCoreFileUpdateDelete_Phase101(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	fileRepo := data.NewFileRepo(bctx, entClient)
	svc := NewFileService(bctx, fileRepo, nil)

	fEnt, err := entClient.Client().File.Create().
		SetBucketName("media").
		SetSaveFileName("f101.png").
		SetFileName("f101.png").
		SetExtension("png").
		SetSize(123).
		Save(ctx)
	require.NoError(t, err)

	// Update guards & happy path
	_, err = svc.Update(ctx, nil)
	require.Error(t, err)
	_, err = svc.Update(ctx, &storageV1.UpdateFileRequest{
		Id:         fEnt.ID,
		Data:       &storageV1.File{FileName: trans.Ptr("f101-upd.png")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"file_name"}},
	})
	require.NoError(t, err)

	// Delete guards & happy path
	_, err = svc.Delete(ctx, nil)
	require.Error(t, err)
	_, err = svc.Delete(ctx, &storageV1.DeleteFileRequest{
		QueryBy: &storageV1.DeleteFileRequest_Id{Id: fEnt.ID},
	})
	require.NoError(t, err)
}
