package data

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/password"
	"github.com/tx7do/go-utils/trans"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	monitorAlertV1 "go-wind-cms/api/gen/go/monitor_alert/service/v1"
	notifyV1 "go-wind-cms/api/gen/go/notify/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
	"go-wind-cms/app/core/service/internal/data/enttest"
)

func TestRemainingCoreDataErrorPaths_Phase155(t *testing.T) {
	bctx := testBootstrapContext()
	sysCtx := enttest.NewSystemContext(context.Background())
	ec := newErrEntClient152(t, "simulated db failure 155")
	pg := &paginationV1.PagingRequest{Page: trans.Ptr(uint32(1)), PageSize: trans.Ptr(uint32(10))}

	// MembershipRepo
	mr := NewMembershipRepo(bctx, ec, NewMembershipRoleRepo(bctx, ec), NewMembershipPositionRepo(bctx, ec), NewMembershipOrgUnitRepo(bctx, ec))
	require.Error(t, mr.SetUserOrgUnitID(sysCtx, 1, 2))
	require.Error(t, mr.SetUserRoleID(sysCtx, 1, 2))
	require.Error(t, mr.SetUserPositionID(sysCtx, 1, 2))
	require.Error(t, mr.SetUserStatus(sysCtx, 1, identityV1.Membership_ACTIVE.Enum()))
	now := time.Now()
	require.Error(t, mr.SetUserEndAt(sysCtx, 1, &now))
	_, err := mr.GetMembershipID(sysCtx, 1)
	require.Error(t, err)
	_, err = mr.GetMembershipByUserTenant(sysCtx, 1)
	require.Error(t, err)
	_, err = mr.GetUserActiveMemberships(sysCtx, 1)
	require.Error(t, err)
	_, err = mr.ListMembershipRoleIDs(sysCtx, 1)
	require.Error(t, err)
	_, err = mr.ListMembershipOrgUnitIDs(sysCtx, 1)
	require.Error(t, err)
	_, err = mr.ListMembershipPositionIDs(sysCtx, 1)
	require.Error(t, err)
	_, err = mr.GetMembershipIDByUserID(sysCtx, 1)
	require.Error(t, err)
	_, _, _, err = mr.ListMembershipRelationIDs(sysCtx, 1)
	require.Error(t, err)
	_, err = mr.ListUserIDs(sysCtx, 1, true)
	require.Error(t, err)
	_, err = mr.ListUserIDsByOrgUnitID(sysCtx, 1, true)
	require.Error(t, err)
	_, err = mr.ListUserIDsByPositionID(sysCtx, 1, true)
	require.Error(t, err)
	_, err = mr.ListUserIDsByRoleID(sysCtx, 1, true)
	require.Error(t, err)

	// ExperimentRepo
	er := NewExperimentRepo(bctx, ec)
	_, _, err = er.List(sysCtx, pg)
	require.Error(t, err)
	_, err = er.ListRunningByPage(sysCtx, 1)
	require.Error(t, err)
	_, err = er.Get(sysCtx, 1)
	require.Error(t, err)
	_, err = er.Create(sysCtx, &contentV1.Experiment{Name: trans.Ptr("e")})
	require.Error(t, err)
	_, err = er.Update(sysCtx, 1, &contentV1.Experiment{Name: trans.Ptr("e")}, false)
	require.Error(t, err)
	require.Error(t, er.Delete(sysCtx, 1))
	require.Error(t, er.RecordParticipant(sysCtx, 1, "h", "A"))
	require.Error(t, er.RecordConversion(sysCtx, 1, "h"))
	_, err = er.GetVariantStats(sysCtx, 1)
	require.Error(t, err)

	// NavigationItemRepo
	nir := NewNavigationItemRepo(bctx, ec)
	_, err = nir.List(sysCtx, pg)
	require.Error(t, err)
	_, err = nir.Get(sysCtx, &siteV1.GetNavigationItemRequest{QueryBy: &siteV1.GetNavigationItemRequest_Id{Id: 1}})
	require.Error(t, err)
	require.Error(t, nir.Delete(sysCtx, &siteV1.DeleteNavigationItemRequest{QueryBy: &siteV1.DeleteNavigationItemRequest_Id{Id: 1}}))

	// SocialAccountRepo & SocialDistributionRepo
	sar := NewSocialAccountRepo(bctx, ec)
	_, err = sar.List(sysCtx, pg)
	require.Error(t, err)
	_, err = sar.Get(sysCtx, &socialV1.GetSocialAccountRequest{Id: 1})
	require.Error(t, err)
	_, err = sar.Create(sysCtx, &socialV1.CreateSocialAccountRequest{Data: &socialV1.SocialAccount{Name: trans.Ptr("s")}})
	require.Error(t, err)
	require.Error(t, sar.Delete(sysCtx, &socialV1.DeleteSocialAccountRequest{QueryBy: &socialV1.DeleteSocialAccountRequest_Id{Id: 1}}))

	sdr := NewSocialDistributionRepo(bctx, ec)
	_, err = sdr.List(sysCtx, pg)
	require.Error(t, err)
	_, err = sdr.Get(sysCtx, &socialV1.GetSocialDistributionRequest{Id: 1})
	require.Error(t, err)
	_, err = sdr.CountUnfinishedByAccount(sysCtx, 1)
	require.Error(t, err)
	require.Error(t, sdr.Delete(sysCtx, &socialV1.DeleteSocialDistributionRequest{QueryBy: &socialV1.DeleteSocialDistributionRequest_Id{Id: 1}}))

	// MonitorAlertRuleRepo, NotificationRuleRepo, NotificationTemplateRepo
	mar := NewMonitorAlertRuleRepo(bctx, ec)
	_, err = mar.ListEnabled(sysCtx)
	require.Error(t, err)
	_, err = mar.Get(sysCtx, 1)
	require.Error(t, err)
	_, err = mar.Create(sysCtx, &monitorAlertV1.MonitorAlertRule{Name: trans.Ptr("m")}, 0)
	require.Error(t, err)
	require.Error(t, mar.Delete(sysCtx, 1))

	nrr := NewNotificationRuleRepo(bctx, ec)
	_, err = nrr.List(sysCtx, pg, 0)
	require.Error(t, err)
	_, err = nrr.Get(sysCtx, 1, 0)
	require.Error(t, err)
	require.Error(t, nrr.Delete(sysCtx, 1))

	ntr := NewNotificationTemplateRepo(bctx, ec)
	_, err = ntr.List(sysCtx, pg)
	require.Error(t, err)
	_, err = ntr.Get(sysCtx, 1)
	require.Error(t, err)
	require.Error(t, ntr.Delete(sysCtx, 1))

	// AccessKeyRepo, TenantQuotaRepo, MediaAssetRepo
	_ = notifyV1.Channel_EMAIL

	// UserCredentialRepo extra error paths
	ucr := NewUserCredentialRepo(bctx, ec, password.NewBCryptCrypto(), NewConfigRepo(bctx, ec, nil))
	_, err = ucr.Get(sysCtx, &authenticationV1.GetUserCredentialRequest{QueryBy: &authenticationV1.GetUserCredentialRequest_Id{Id: 1}})
	require.Error(t, err)
	require.Error(t, ucr.Delete(sysCtx, 1))
	require.Error(t, ucr.ChangeCredential(sysCtx, &authenticationV1.ChangeCredentialRequest{
		Identifier:    "u",
		OldCredential: "old",
		NewCredential: "NewPass123!",
		NeedDecrypt:   false,
	}))
	require.Error(t, ucr.ResetCredential(sysCtx, &authenticationV1.ResetCredentialRequest{
		Identifier:    "u",
		NewCredential: "NewPass123!",
		NeedDecrypt:   false,
	}))
}
