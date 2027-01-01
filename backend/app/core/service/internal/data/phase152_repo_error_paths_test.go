package data

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	entCrud "github.com/tx7do/go-crud/entgo"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	interactionV1 "go-wind-cms/api/gen/go/interaction/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/app/core/service/internal/data/ent"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

func newErrEntClient152(t *testing.T, errMsg string) *entCrud.EntClient[*ent.Client] {
	t.Helper()
	dbErr := errors.New(errMsg)
	db := sql.OpenDB(&stubConn147{
		queryFn: func(string, []driver.NamedValue) (driver.Rows, error) { return nil, dbErr },
		execFn:  func(string, []driver.NamedValue) (driver.Result, error) { return nil, dbErr },
	})
	t.Cleanup(func() { _ = db.Close() })
	drv := entsql.OpenDB(dialect.Postgres, db)
	return entCrud.NewEntClient(ent.NewClient(ent.Driver(drv)), drv)
}

func TestCoreDataErrorPaths_Phase152(t *testing.T) {
	bctx := testBootstrapContext()
	sysCtx := enttest.NewSystemContext(context.Background())
	t5Ctx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(1, 5, 0, "", identityV1.DataScope_ALL))
	ec := newErrEntClient152(t, "simulated db failure")
	pg := &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))}

	// ContentModelRepo
	cm := NewContentModelRepo(bctx, ec)
	_, err := cm.List(t5Ctx, pg)
	require.Error(t, err)
	_, err = cm.Count(t5Ctx, pg)
	require.Error(t, err)
	_, err = cm.Get(t5Ctx, &contentV1.GetContentModelRequest{QueryBy: &contentV1.GetContentModelRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = cm.Get(t5Ctx, &contentV1.GetContentModelRequest{QueryBy: &contentV1.GetContentModelRequest_Code{Code: "x"}})
	require.Error(t, err)
	_, err = cm.Create(t5Ctx, &contentV1.CreateContentModelRequest{Data: &contentV1.ContentModel{Name: trans.Ptr("m"), Code: trans.Ptr("m")}})
	require.Error(t, err)
	_, err = cm.Update(t5Ctx, &contentV1.UpdateContentModelRequest{Id: 1, Data: &contentV1.ContentModel{Name: trans.Ptr("m")}})
	require.Error(t, err)
	require.Error(t, cm.Delete(t5Ctx, &contentV1.DeleteContentModelRequest{QueryBy: &contentV1.DeleteContentModelRequest_Id{Id: 1}}))
	_, err = cm.GetComponentDefinition(t5Ctx, 1)
	require.Error(t, err)
	_, err = cm.ListComponentDefinitions(t5Ctx, pg)
	require.Error(t, err)
	_, err = cm.CreateComponentDefinition(t5Ctx, &contentV1.ComponentDefinition{Code: trans.Ptr("c"), Name: trans.Ptr("c")})
	require.Error(t, err)
	_, err = cm.UpdateComponentDefinition(t5Ctx, 1, &contentV1.ComponentDefinition{Name: trans.Ptr("c")})
	require.Error(t, err)
	require.Error(t, cm.DeleteComponentDefinition(t5Ctx, 1))
	_, err = cm.SaveComponentFieldDefinitions(t5Ctx, 1, nil)
	require.Error(t, err)

	// StatsRepo
	sr := NewStatsRepo(bctx, ec)
	_, err = sr.GetOverview(t5Ctx)
	require.Error(t, err)
	_, _, _, err = sr.GetDailyTrend(t5Ctx, 7)
	require.Error(t, err)
	_, _, _, err = sr.GetInteractionTotals(t5Ctx)
	require.Error(t, err)
	_, err = sr.GetTopViewedPosts(t5Ctx, 5)
	require.Error(t, err)
	_, err = sr.GetTopLikedPosts(t5Ctx, 5)
	require.Error(t, err)
	_, _, _, err = sr.GetLoginActivity(t5Ctx, 7)
	require.Error(t, err)
	_, _, err = sr.GetAiUsageTrend(t5Ctx, 7)
	require.Error(t, err)
	_, err = sr.GetApiCallTrend(t5Ctx, 7)
	require.Error(t, err)
	_, err = sr.GetPostStatusDistribution(t5Ctx)
	require.Error(t, err)
	_, err = sr.GetCommentStatusDistribution(t5Ctx)
	require.Error(t, err)
	_, err = sr.GetMediaAssetTypeDistribution(t5Ctx)
	require.Error(t, err)

	// InteractionRepo
	ir := NewInteractionRepo(bctx, ec)
	_, _, err = ir.Like(t5Ctx, 1, interactionV1.TargetType_TARGET_TYPE_POST, 1)
	require.Error(t, err)
	_, _, err = ir.Unlike(t5Ctx, 1, interactionV1.TargetType_TARGET_TYPE_POST, 1)
	require.Error(t, err)
	_, _, err = ir.Like(t5Ctx, 1, interactionV1.TargetType_TARGET_TYPE_COMMENT, 1)
	require.Error(t, err)
	_, _, err = ir.Unlike(t5Ctx, 1, interactionV1.TargetType_TARGET_TYPE_COMMENT, 1)
	require.Error(t, err)
	_, _, err = ir.Watch(t5Ctx, 1, 1)
	require.Error(t, err)
	_, _, err = ir.Unwatch(t5Ctx, 1, 1)
	require.Error(t, err)
	_, err = ir.RecordView(t5Ctx, 5, 1, interactionV1.TargetType_TARGET_TYPE_POST)
	require.Error(t, err)
	_, err = ir.GetCounts(t5Ctx, interactionV1.TargetType_TARGET_TYPE_POST, []int64{1}, []interactionV1.CounterMetric{interactionV1.CounterMetric_COUNTER_METRIC_LIKE})
	require.Error(t, err)
	_, err = ir.GetInteractionStatus(t5Ctx, 1, interactionV1.TargetType_TARGET_TYPE_POST, []int64{1})
	require.Error(t, err)
	_, err = ir.PurgeTargetInteractions(t5Ctx, interactionV1.TargetType_TARGET_TYPE_POST, 1)
	require.Error(t, err)
	_, err = ir.PurgeUserInteractions(t5Ctx, 1)
	require.Error(t, err)
	_, err = ir.ResetCounter(t5Ctx, interactionV1.TargetType_TARGET_TYPE_POST, 1, interactionV1.CounterMetric_COUNTER_METRIC_LIKE)
	require.Error(t, err)
	_, err = ir.ResetCounter(t5Ctx, interactionV1.TargetType_TARGET_TYPE_COMMENT, 1, interactionV1.CounterMetric_COUNTER_METRIC_LIKE)
	require.Error(t, err)
	_, err = ir.ResetCounter(t5Ctx, interactionV1.TargetType_TARGET_TYPE_POST, 1, interactionV1.CounterMetric_COUNTER_METRIC_WATCH)
	require.Error(t, err)

	// PostRepo & PageRepo
	pr := NewPostRepo(bctx, ec, NewPostTranslationRepo(bctx, ec), NewPostCategoryRepo(bctx, ec), NewPostTagRepo(bctx, ec))
	_, err = pr.Get(t5Ctx, &contentV1.GetPostRequest{QueryBy: &contentV1.GetPostRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = pr.GetTenantID(t5Ctx, 1)
	require.Error(t, err)
	_, err = pr.Create(t5Ctx, &contentV1.CreatePostRequest{Data: &contentV1.Post{}})
	require.Error(t, err)
	_, err = pr.Update(t5Ctx, &contentV1.UpdatePostRequest{Id: 1, Data: &contentV1.Post{}})
	require.Error(t, err)
	require.Error(t, pr.Delete(t5Ctx, &contentV1.DeletePostRequest{QueryBy: &contentV1.DeletePostRequest_Id{Id: 1}}))
	_, err = pr.ListPublishedPostIDs(sysCtx)
	require.Error(t, err)

	pgr := NewPageRepo(bctx, ec, NewPageTranslationRepo(bctx, ec), NewSectionRepo(bctx, ec, NewSectionTranslationRepo(bctx, ec)))
	_, err = pgr.Get(t5Ctx, &contentV1.GetPageRequest{QueryBy: &contentV1.GetPageRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = pgr.GetTenantID(t5Ctx, 1)
	require.Error(t, err)
	_, err = pgr.Create(t5Ctx, &contentV1.CreatePageRequest{Data: &contentV1.Page{}})
	require.Error(t, err)
	_, err = pgr.Update(t5Ctx, &contentV1.UpdatePageRequest{Id: 1, Data: &contentV1.Page{}})
	require.Error(t, err)
	require.Error(t, pgr.Delete(t5Ctx, &contentV1.DeletePageRequest{QueryBy: &contentV1.DeletePageRequest_Id{Id: 1}}))

	// PermissionRepo & RoleRepo
	rpRepo := NewRolePermissionRepo(bctx, ec)
	pm := NewPermissionRepo(bctx, ec, NewPermissionApiRepo(bctx, ec), NewPermissionMenuRepo(bctx, ec), rpRepo)
	_, err = pm.List(sysCtx, pg, nil)
	require.Error(t, err)
	_, err = pm.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = pm.Get(sysCtx, &permissionV1.GetPermissionRequest{QueryBy: &permissionV1.GetPermissionRequest_Id{Id: 1}})
	require.Error(t, err)
	require.Error(t, pm.Create(sysCtx, &permissionV1.CreatePermissionRequest{Data: &permissionV1.Permission{Name: trans.Ptr("p"), Code: trans.Ptr("p")}}))
	require.Error(t, pm.Update(sysCtx, &permissionV1.UpdatePermissionRequest{Id: 1, Data: &permissionV1.Permission{Name: trans.Ptr("p")}}))
	require.Error(t, pm.Delete(sysCtx, &permissionV1.DeletePermissionRequest{QueryBy: &permissionV1.DeletePermissionRequest_Id{Id: 1}}))
	_, err = pm.IsExist(sysCtx, 1)
	require.Error(t, err)
	_, err = pm.GetPermissionCodesByIDs(sysCtx, []int64{1})
	require.Error(t, err)

	rr := NewRoleRepo(bctx, ec, rpRepo, pm, NewRoleMetadataRepo(bctx, ec), NewUserRoleRepo(bctx, ec))
	_, err = rr.List(sysCtx, pg)
	require.Error(t, err)
	_, err = rr.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = rr.Get(sysCtx, &permissionV1.GetRoleRequest{QueryBy: &permissionV1.GetRoleRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = rr.Create(sysCtx, &permissionV1.CreateRoleRequest{Data: &permissionV1.Role{Name: trans.Ptr("r"), Code: trans.Ptr("r")}})
	require.Error(t, err)
	require.Error(t, rr.Update(sysCtx, &permissionV1.UpdateRoleRequest{Id: 1, Data: &permissionV1.Role{Name: trans.Ptr("r")}}))
	require.Error(t, rr.Delete(sysCtx, &permissionV1.DeleteRoleRequest{QueryBy: &permissionV1.DeleteRoleRequest_Id{Id: 1}}))
	_, err = rr.IsExist(sysCtx, 1)
	require.Error(t, err)
	_, err = rr.GetTenantRoleByCode(sysCtx, 5, "r")
	require.Error(t, err)

	// UserRepo & UserCredentialRepo & MembershipRepo & NotificationChannelRepo
	mr := NewMembershipRepo(bctx, ec, NewMembershipRoleRepo(bctx, ec), NewMembershipPositionRepo(bctx, ec), NewMembershipOrgUnitRepo(bctx, ec))
	ur := NewUserRepo(bctx, ec, NewUserRoleRepo(bctx, ec), NewUserOrgUnitRepo(bctx, ec), NewUserPositionRepo(bctx, ec), mr)
	_, err = ur.List(sysCtx, pg)
	require.Error(t, err)
	_, err = ur.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = ur.Get(sysCtx, &identityV1.GetUserRequest{QueryBy: &identityV1.GetUserRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = ur.Create(sysCtx, &identityV1.CreateUserRequest{Data: &identityV1.User{Username: trans.Ptr("u")}})
	require.Error(t, err)
	require.Error(t, ur.Update(sysCtx, &identityV1.UpdateUserRequest{Id: 1, Data: &identityV1.User{Username: trans.Ptr("u")}})) // Bug #24+#25 regression: nil UpdateMask must not panic, DB error must not be swallowed
	require.Error(t, ur.Update(sysCtx, &identityV1.UpdateUserRequest{Id: 1, Data: &identityV1.User{Nickname: trans.Ptr("n")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"nickname"}}}))
	require.Error(t, ur.Delete(sysCtx, &identityV1.DeleteUserRequest{QueryBy: &identityV1.DeleteUserRequest_Id{Id: 1}}))
	_, err = ur.UserExists(t5Ctx, &identityV1.UserExistsRequest{QueryBy: &identityV1.UserExistsRequest_Id{Id: 1}})
	require.Error(t, err)
	_, err = ur.ListUsersByIds(sysCtx, []int64{1})
	require.Error(t, err)

	ucr := NewUserCredentialRepo(bctx, ec, password.NewBCryptCrypto(), NewConfigRepo(bctx, ec, nil))
	_, err = ucr.List(sysCtx, pg)
	require.Error(t, err)
	_, err = ucr.Count(sysCtx, nil)
	require.Error(t, err)
	_, err = ucr.GetByIdentifier(sysCtx, nil)
	require.Error(t, err)

	ncr := NewNotificationChannelRepo(bctx, ec)
	_, err = ncr.List(sysCtx, pg, 0)
	require.Error(t, err)
	_, err = ncr.Get(sysCtx, 1)
	require.Error(t, err)
	_, err = ncr.Create(sysCtx, &notifyV1.CreateNotificationChannelRequest{Data: &notifyV1.NotificationChannel{Name: trans.Ptr("n")}}, 0)
	require.Error(t, err)
	_, err = ncr.Update(sysCtx, &notifyV1.UpdateNotificationChannelRequest{Id: 1, Data: &notifyV1.NotificationChannel{Name: trans.Ptr("n")}})
	require.Error(t, err)
	require.Error(t, ncr.Delete(sysCtx, 1))

	// AiKnowledgeRepo
	akr := NewAiKnowledgeRepo(bctx, ec)
	_, _, err = akr.List(sysCtx, pg)
	require.Error(t, err)
	_, err = akr.Count(sysCtx, pg)
	require.Error(t, err)
	_, err = akr.GetEntityByID(sysCtx, 1)
	require.Error(t, err)
	_, err = akr.GetDocByID(sysCtx, 1)
	require.Error(t, err)
	_, err = akr.ListChunkRefsByBase(sysCtx, 1)
	require.Error(t, err)
}
