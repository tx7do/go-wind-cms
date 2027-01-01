package service

import (
	"context"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/timestamppb"

	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
	"go-wind-cms/pkg/social"
	"go-wind-cms/pkg/task"
)

func TestSocialHelpersAndDecrypt_Phase164(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	svc := &SocialService{log: bctx.NewLoggerHelper("social/test")}

	// firstPostTitle
	require.Equal(t, "", firstPostTitle(nil))
	require.Equal(t, "", firstPostTitle(&contentV1.Post{Translations: []*contentV1.PostTranslation{{Title: trans.Ptr("")}}}))
	require.Equal(t, "Hello", firstPostTitle(&contentV1.Post{Translations: []*contentV1.PostTranslation{{Title: trans.Ptr("")}, {Title: trans.Ptr("Hello")}}}))

	// buildCredentialHint
	require.Equal(t, "credentials ***", buildCredentialHint(social.Credentials{}))
	require.Equal(t, "credentials ***", buildCredentialHint(social.Credentials{"api_key": "12"}))
	require.Equal(t, "app_password ***7890", buildCredentialHint(social.Credentials{"app_password": "1234567890"}))
	require.Equal(t, "api_key ***cdef", buildCredentialHint(social.Credentials{"api_key": "abcdef"}))
	require.Equal(t, "access_token ***wxyz", buildCredentialHint(social.Credentials{"access_token": "vwxyz"}))

	// decryptCredentials branches
	_, err := svc.decryptCredentials(&socialV1.SocialAccount{})
	require.Error(t, err)
	_, err = svc.decryptCredentials(&socialV1.SocialAccount{Credentials: trans.Ptr("not-json")})
	require.Error(t, err)
	creds, err := svc.decryptCredentials(&socialV1.SocialAccount{Credentials: trans.Ptr(`{"api_key":"k1234"}`)})
	require.NoError(t, err)
	require.Equal(t, "k1234", creds.Get("api_key"))

	// enqueuePublish with nil taskService
	require.NoError(t, svc.enqueuePublish(&socialV1.SocialDistribution{
		Id:          trans.Ptr(int64(1)),
		PublishTime: timestamppb.New(time.Now().Add(-time.Minute)),
	}))
}

func TestTaskServiceHelpersAndStart_Phase164(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	svc := &TaskService{log: bctx.NewLoggerHelper("task/test")}

	// startTask guards
	require.Error(t, svc.startTask(nil))
	require.Error(t, svc.startTask(&taskV1.Task{Enable: trans.Ptr(true)}))

	// AsyncBackup guards (nil taskData & unconfigured deps)
	require.Error(t, svc.AsyncBackup("backup", nil))
	require.Error(t, svc.AsyncBackup("backup", &task.BackupTaskData{Name: "manual-164"}))

	// tableNamesOf & gzipBytes
	names := tableNamesOf(map[string]any{"a": 1, "b": 2})
	require.ElementsMatch(t, []string{"a", "b"}, names)
	gz, err := gzipBytes([]byte("hello backup 164"))
	require.NoError(t, err)
	require.NotEmpty(t, gz)
}

func TestPostServiceSyncReferences_Phase164(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	svc := &PostService{
		log:      bctx.NewLoggerHelper("post/test"),
		postRepo: data.NewPostRepo(bctx, entClient, nil, nil, nil),
	}
	// nil referenceTracker -> no-op
	svc.syncPostReferences(ctx, 1)

	// non-nil tracker with missing post -> error logged, no panic
	svc.referenceTracker = &ReferenceTrackingService{}
	svc.syncPostReferences(ctx, 999999)
}
