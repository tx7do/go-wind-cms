package service

import (
	"context"
	"testing"
	"time"

	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-crud/viewer"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/protobuf/types/known/timestamppb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	appViewer "go-wind-cms/pkg/entgo/viewer"
)

type fakeTaskScheduler128 struct {
	enqueued []string
}

func (f *fakeTaskScheduler128) TaskTypeExists(string) bool                        { return true }
func (f *fakeTaskScheduler128) GetRegisteredTaskTypes() []string                  { return []string{"t1"} }
func (f *fakeTaskScheduler128) NewTask(t string, _ any, _ ...asynq.Option) error  { f.enqueued = append(f.enqueued, t); return nil }
func (f *fakeTaskScheduler128) NewWaitResultTask(t string, _ any, _ ...asynq.Option) error { f.enqueued = append(f.enqueued, t); return nil }
func (f *fakeTaskScheduler128) NewPeriodicTask(_, t string, _ any, _ ...asynq.Option) (string, error) { return "id", nil }
func (f *fakeTaskScheduler128) RemovePeriodicTask(string) error                   { return nil }
func (f *fakeTaskScheduler128) RemoveAllPeriodicTask()                            {}

func TestPostEnqueueAndAiContentVisibleMenus_Phase128(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	// 1. PostService enqueuePostReindex & enqueueScheduledPublish with fake scheduler
	sched := &fakeTaskScheduler128{}
	taskSvc := NewTaskService(bctx, data.NewTaskRepo(bctx, entClient), nil, nil, nil, nil)
	taskSvc.RegisterTaskScheduler(sched)

	postSvc := NewPostService(bctx, nil, nil, taskSvc, nil, nil, nil, nil, nil, nil, nil, nil, nil)
	postSvc.enqueuePostReindex(sysCtx, 0, "index")
	require.Empty(t, sched.enqueued)
	postSvc.enqueuePostReindex(sysCtx, 42, "index")
	require.Len(t, sched.enqueued, 2)

	require.NoError(t, postSvc.enqueueScheduledPublish(nil))
	require.NoError(t, postSvc.enqueueScheduledPublish(&contentV1.Post{Status: contentV1.Post_POST_STATUS_DRAFT.Enum()}))
	require.NoError(t, postSvc.enqueueScheduledPublish(&contentV1.Post{
		Id:          trans.Ptr(int64(42)),
		Status:      contentV1.Post_POST_STATUS_SCHEDULED.Enum(),
		PublishTime: timestamppb.New(time.Now().Add(time.Hour)),
	}))
	require.NoError(t, postSvc.enqueueScheduledPublish(&contentV1.Post{
		Id:          trans.Ptr(int64(43)),
		Status:      contentV1.Post_POST_STATUS_SCHEDULED.Enum(),
		PublishTime: timestamppb.New(time.Now().Add(-time.Hour)),
	}))

	// 2. AiContentService visibleMenuIDs & SemanticSearch (empty query + tenant user with no menus)
	urRepo := data.NewUserRoleRepo(bctx, entClient)
	userRepo := data.NewUserRepo(bctx, entClient, urRepo, data.NewUserOrgUnitRepo(bctx, entClient), data.NewUserPositionRepo(bctx, entClient), data.NewMembershipRepo(bctx, entClient, data.NewMembershipRoleRepo(bctx, entClient), data.NewMembershipPositionRepo(bctx, entClient), data.NewMembershipOrgUnitRepo(bctx, entClient)))
	rpRepo := data.NewRolePermissionRepo(bctx, entClient)
	permRepo := data.NewPermissionRepo(bctx, entClient, data.NewPermissionApiRepo(bctx, entClient), data.NewPermissionMenuRepo(bctx, entClient), rpRepo)
	roleRepo := data.NewRoleRepo(bctx, entClient, rpRepo, permRepo, data.NewRoleMetadataRepo(bctx, entClient), urRepo)
	provRepo := data.NewAiProviderRepo(bctx, entClient)
	usageRepo := data.NewAiUsageLogRepo(bctx, entClient)
	aiSvc := NewAiContentService(bctx, provRepo, usageRepo, nil, entClient, nil, roleRepo, userRepo)

	// Empty query
	emptyResp, err := aiSvc.SemanticSearch(sysCtx, &aiV1.SemanticSearchRequest{Query: "   "})
	require.NoError(t, err)
	require.Empty(t, emptyResp.GetItems())

	// Platform visibleMenuIDs -> nil
	mids, err := aiSvc.visibleMenuIDs(sysCtx, 1, 0)
	require.NoError(t, err)
	require.Nil(t, mids)

	// Tenant user with no roles -> empty slice -> SemanticSearch returns empty without calling LLM
	uEnt, err := entClient.Client().User.Create().SetUsername("sem128").SetTenantID(9).Save(sysCtx)
	require.NoError(t, err)
	tCtx := viewer.WithContext(context.Background(), appViewer.NewUserViewer(uEnt.ID, 9, 0, "", identityV1.DataScope_ALL))
	tResp, err := aiSvc.SemanticSearch(tCtx, &aiV1.SemanticSearchRequest{Query: "dashboard"})
	require.NoError(t, err)
	require.Empty(t, tResp.GetItems())
}
