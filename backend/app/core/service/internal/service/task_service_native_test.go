package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestTaskServiceNativeSqlite_CRUDAndTypeNames(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	ctx := enttest.NewSystemContext(context.Background())

	urRepo := data.NewUserRoleRepo(bctx, entClient)
	uouRepo := data.NewUserOrgUnitRepo(bctx, entClient)
	upRepo := data.NewUserPositionRepo(bctx, entClient)
	mRepo := data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient))
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, uouRepo, upRepo, mRepo)
	taskRepo := data.NewTaskRepo(bctx, entClient)
	backupRepo := data.NewBackupRepo(bctx, entClient)
	retRepo := data.NewAuditLogRetentionRepo(bctx, entClient)

	svc := NewTaskService(bctx, taskRepo, userRepo, backupRepo, retRepo, nil)

	_, err := svc.ListTaskTypeName(ctx, &emptypb.Empty{})
	require.Error(t, err, "no scheduler registered returns 503")

	_, err = svc.Create(ctx, &taskV1.CreateTaskRequest{
		Data: &taskV1.Task{
			Type:        taskV1.Task_PERIODIC.Enum(),
			TypeName:    trans.Ptr("backup"),
			CronSpec:    trans.Ptr("0 * * * *"),
			Enable:      trans.Ptr(false),
			Remark:   trans.Ptr("hourly backup"),
		},
	})
	require.NoError(t, err)

	listResp, err := svc.List(ctx, &paginationV1.PagingRequest{
		Page:     trans.Ptr(uint32(1)),
		PageSize: trans.Ptr(uint32(10)),
	})
	require.NoError(t, err)
	require.Equal(t, int64(1), listResp.GetTotal())
	taskID := listResp.GetItems()[0].GetId()

	got, err := svc.Get(ctx, &taskV1.GetTaskRequest{
		QueryBy: &taskV1.GetTaskRequest_Id{Id: taskID},
	})
	require.NoError(t, err)
	require.Equal(t, "backup", got.GetTypeName())

	_, err = svc.Update(ctx, &taskV1.UpdateTaskRequest{
		Id:         taskID,
		Data:       &taskV1.Task{Type: taskV1.Task_PERIODIC.Enum(), TypeName: trans.Ptr("backup"), CronSpec: trans.Ptr("0 * * * *"), Remark: trans.Ptr("hourly backup v2")},
		UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"remark"}},
	})
	require.NoError(t, err)

	_, err = svc.Delete(ctx, &taskV1.DeleteTaskRequest{
		QueryBy: &taskV1.DeleteTaskRequest_Id{Id: taskID},
	})
	require.NoError(t, err)
}
