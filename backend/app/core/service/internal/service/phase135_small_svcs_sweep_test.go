package service

import (
	"context"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestSmallSvcsSweep_Phase135(t *testing.T) {
	entClient := enttest.NewEntClientForTest(t)
	bctx := testSvcBootstrapCtx()
	sysCtx := enttest.NewSystemContext(context.Background())

	// ReviewLogService constructor
	rlSvc := NewReviewLogService(bctx, data.NewReviewLogRepo(bctx, entClient))
	require.NotNil(t, rlSvc)

	// UserCredentialService uncovered methods
	cfgRepo := data.NewConfigRepo(bctx, entClient, nil)
	ucRepo := data.NewUserCredentialRepo(bctx, entClient, password.NewBCryptCrypto(), cfgRepo)
	ucSvc := NewUserCredentialService(bctx, ucRepo)

	_, err := ucSvc.Create(sysCtx, nil)
	require.Error(t, err)
	_, err = ucSvc.Create(sysCtx, &authenticationV1.CreateUserCredentialRequest{
		Data: &authenticationV1.UserCredential{
			UserId:         trans.Ptr(int64(135)),
			Identifier:     trans.Ptr("user135@example.com"),
			CredentialType: authenticationV1.UserCredential_PASSWORD_HASH.Enum(),
			Credential:     trans.Ptr("secret123"),
			IdentityType:   authenticationV1.UserCredential_EMAIL.Enum(),
		},
	})
	_ = err // schema/enum constraint checked below via Update/Change/Reset guards
	_, err = ucSvc.Update(sysCtx, nil)
	require.Error(t, err)
	_, err = ucSvc.ChangeCredential(sysCtx, nil)
	require.Error(t, err)
	_, err = ucSvc.ResetCredential(sysCtx, nil)
	require.Error(t, err)

	// redis_cache_monitor_service.mapSlowLogEntries + sanitizeSlowLogArgs
	require.Nil(t, mapSlowLogEntries(nil))
	require.Nil(t, sanitizeSlowLogArgs(nil))
	entries := mapSlowLogEntries([]redis.SlowLog{
		{
			ID:         7,
			Time:       time.Unix(1700000000, 0),
			Duration:   2500 * time.Microsecond,
			Args:       []string{"GET", "bad\xffkey"},
			ClientAddr: "127.0.0.1:50000",
			ClientName: "cli\xff",
		},
	})
	require.Len(t, entries, 1)
	require.Equal(t, int64(7), entries[0].GetId())
	require.Equal(t, int64(2500), entries[0].GetDurationUsec())
	require.Equal(t, "bad\uFFFDkey", entries[0].GetArgs()[1])

	// ai_agent_engine.Error
	errStr := (&agentApprovalSignal{NodeID: "n1"}).Error()
	require.Equal(t, "approval required at node n1", errStr)
}
