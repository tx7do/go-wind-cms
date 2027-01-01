package service

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/hibiken/asynq"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	taskV1 "go-wind-cms/api/gen/go/task/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

type stubTaskScheduler179 struct {
	fail bool
}

func (s stubTaskScheduler179) NewPeriodicTask(string, string, any, ...asynq.Option) (string, error) {
	if s.fail {
		return "", errors.New("periodic fail")
	}
	return "entry-1", nil
}
func (s stubTaskScheduler179) RemovePeriodicTask(string) error { return nil }
func (s stubTaskScheduler179) NewTask(string, any, ...asynq.Option) error {
	if s.fail {
		return errors.New("delay fail")
	}
	return nil
}
func (s stubTaskScheduler179) NewWaitResultTask(string, any, ...asynq.Option) error {
	if s.fail {
		return errors.New("wait fail")
	}
	return nil
}
func (s stubTaskScheduler179) TaskTypeExists(string) bool         { return true }
func (s stubTaskScheduler179) GetRegisteredTaskTypes() []string   { return nil }
func (s stubTaskScheduler179) RemoveAllPeriodicTask()             {}

func TestMFAServiceDeep_Phase179(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	pwCrypto, err := password.CreateCrypto("bcrypt")
	require.NoError(t, err)
	credRepo := data.NewUserCredentialRepo(bctx, entClient, pwCrypto, nil)
	authSvc := &AuthenticationService{
		log:                bctx.NewLoggerHelper("auth/test"),
		userCredentialRepo: credRepo,
	}
	mfaSvc := NewMFAService(bctx, authSvc)

	// parseUint32
	require.Equal(t, int64(42), parseUint32(" 42 "))
	require.Equal(t, int64(0), parseUint32("12a"))
	require.Equal(t, int64(0), parseUint32("99999999999999"))

	// DisableMFA guards
	_, err = mfaSvc.DisableMFA(ctx, &authenticationV1.DisableMFARequest{})
	require.Error(t, err)
	_, err = mfaSvc.DisableMFA(ctx, &authenticationV1.DisableMFARequest{
		Verifier: &authenticationV1.DisableMFARequest_Password{Password: "pw"},
	})
	require.Error(t, err)
	_, err = mfaSvc.DisableMFA(ctx, &authenticationV1.DisableMFARequest{
		Verifier: &authenticationV1.DisableMFARequest_TotpCode{TotpCode: "123456"},
	})
	require.Error(t, err)
	_, err = mfaSvc.DisableMFA(ctx, &authenticationV1.DisableMFARequest{
		UserId:   trans.Ptr(int64(999999)),
		Verifier: &authenticationV1.DisableMFARequest_TotpCode{TotpCode: "123456"},
	})
	require.Error(t, err)

	// VerifyMFAChallenge empty code
	_, err = mfaSvc.VerifyMFAChallenge(ctx, &authenticationV1.VerifyMFAChallengeRequest{})
	require.Error(t, err)

	// ResetUserMFA guards & happy path
	_, err = mfaSvc.ResetUserMFA(ctx, &authenticationV1.ResetUserMFARequest{})
	require.Error(t, err)
	_, err = mfaSvc.ResetUserMFA(ctx, &authenticationV1.ResetUserMFARequest{UserId: 999999})
	require.NoError(t, err)
}

func TestSocialResolveMediaDeep_Phase179(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	mediaRepo := data.NewMediaAssetRepo(bctx, entClient, nil)
	fileRepo := data.NewFileRepo(bctx, entClient)
	svc := &SocialService{
		log:            bctx.NewLoggerHelper("social/test"),
		mediaAssetRepo: mediaRepo,
		fileRepo:       fileRepo,
	}

	require.Nil(t, svc.resolveMedia(ctx, nil))

	// Non-image MIME skipped
	mPdf, err := entClient.Client().MediaAsset.Create().SetTenantID(1).SetTitle("doc").SetMimeType("application/pdf").SetURL("https://example.com/a.pdf").Save(ctx)
	require.NoError(t, err)
	// No file reference skipped
	mNoRef, err := entClient.Client().MediaAsset.Create().SetTenantID(1).SetTitle("empty").SetMimeType("image/png").SetURL("https://example.com/e.png").Save(ctx)
	require.NoError(t, err)
	// Missing file record skipped
	mBadFile, err := entClient.Client().MediaAsset.Create().SetTenantID(1).SetTitle("bf").SetMimeType("image/png").SetFileID(999999).SetURL("https://example.com/b.png").Save(ctx)
	require.NoError(t, err)

	got := svc.resolveMedia(ctx, []int64{999999, mPdf.ID, mNoRef.ID, mBadFile.ID})
	require.Empty(t, got)
}

func TestTaskStartAllTypes_Phase179(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	svc := &TaskService{
		log:           bctx.NewLoggerHelper("task/test"),
		taskScheduler: stubTaskScheduler179{fail: false},
	}

	// Disabled task
	require.Error(t, svc.startTask(&taskV1.Task{Enable: trans.Ptr(false)}))

	// All 3 types succeed
	for _, tp := range []taskV1.Task_Type{taskV1.Task_PERIODIC, taskV1.Task_DELAY, taskV1.Task_WAIT_RESULT} {
		require.NoError(t, svc.startTask(&taskV1.Task{
			Enable:   trans.Ptr(true),
			Type:     tp.Enum(),
			TypeName: trans.Ptr("test.task"),
			CronSpec: trans.Ptr("* * * * *"),
		}))
	}

	// All 3 types propagate scheduler error
	svc.taskScheduler = stubTaskScheduler179{fail: true}
	for _, tp := range []taskV1.Task_Type{taskV1.Task_PERIODIC, taskV1.Task_DELAY, taskV1.Task_WAIT_RESULT} {
		require.Error(t, svc.startTask(&taskV1.Task{
			Enable:   trans.Ptr(true),
			Type:     tp.Enum(),
			TypeName: trans.Ptr("test.task"),
			CronSpec: trans.Ptr("* * * * *"),
		}))
	}
}
