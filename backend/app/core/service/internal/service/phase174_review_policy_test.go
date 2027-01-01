package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	configV1 "go-wind-cms/api/gen/go/config/service/v1"
	"go-wind-cms/app/core/service/internal/data"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestReviewPolicyAndBackupCleanup_Phase174(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	entClient := enttest.NewEntClientForTest(t)
	ctx := enttest.NewSystemContext(context.Background())

	// nil policy guards
	var nilPolicy *ReviewPolicy
	require.Equal(t, 1, nilPolicy.Levels(ctx, 1))
	require.Nil(t, nilPolicy.levelRoles(ctx, 1, 1))
	require.NoError(t, nilPolicy.CheckApprover(ctx, 1, 1, 1))

	cfgRepo := data.NewConfigRepo(bctx, entClient, nil)
	policy := NewReviewPolicy(bctx, cfgRepo, func(_ context.Context, userID int64) []string {
		if userID == 10 {
			return []string{"chief_editor"}
		}
		return []string{"viewer"}
	})

	// Seed level & role config
	err := cfgRepo.Create(ctx, &configV1.CreateConfigRequest{
		Data: &configV1.Config{
			Key:   trans.Ptr("review.post.levels"),
			Value: trans.Ptr("2"),
			ValueType: configV1.Config_INT.Enum(),
		},
	})
	require.NoError(t, err)
	err = cfgRepo.Create(ctx, &configV1.CreateConfigRequest{
		Data: &configV1.Config{Key: trans.Ptr("review.post.levelRoles"), Value: trans.Ptr("editor|reviewer,chief_editor")},
	})
	require.NoError(t, err)

	require.Equal(t, 2, policy.Levels(ctx, 1))
	require.Equal(t, []string{"editor", "reviewer"}, policy.levelRoles(ctx, 1, 0))
	require.Equal(t, []string{"chief_editor"}, policy.levelRoles(ctx, 1, 5))

	require.NoError(t, policy.CheckApprover(ctx, 1, 10, 2))
	require.Error(t, policy.CheckApprover(ctx, 1, 99, 2))

	// operatorTenantUserID
	_, _, ok := operatorTenantUserID(context.Background())
	require.False(t, ok)

	// newMinioBackupCleaner nil guard
	require.Nil(t, newMinioBackupCleaner(nil))
}
