package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	dictV1 "go-wind-cms/api/gen/go/dict/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	socialV1 "go-wind-cms/api/gen/go/social/service/v1"
)

// ─── Fake gRPC clients for Wave A ──────────────────────────────────

type fTenantCli struct{ identityV1.TenantServiceClient }

func (f *fTenantCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.ListTenantResponse, error) {
	return &identityV1.ListTenantResponse{Total: 1}, nil
}
func (f *fTenantCli) Count(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.CountTenantResponse, error) {
	return &identityV1.CountTenantResponse{Count: 1}, nil
}
func (f *fTenantCli) Get(_ context.Context, _ *identityV1.GetTenantRequest, _ ...grpc.CallOption) (*identityV1.Tenant, error) {
	return &identityV1.Tenant{Id: trans.Ptr(int64(1))}, nil
}
func (f *fTenantCli) Create(_ context.Context, _ *identityV1.CreateTenantRequest, _ ...grpc.CallOption) (*identityV1.Tenant, error) {
	return &identityV1.Tenant{Id: trans.Ptr(int64(2))}, nil
}
func (f *fTenantCli) Update(_ context.Context, _ *identityV1.UpdateTenantRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fTenantCli) Delete(_ context.Context, _ *identityV1.DeleteTenantRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fTenantCli) TenantExists(_ context.Context, _ *identityV1.TenantExistsRequest, _ ...grpc.CallOption) (*identityV1.TenantExistsResponse, error) {
	return &identityV1.TenantExistsResponse{Exist: true}, nil
}

type fRoleCli struct{ permissionV1.RoleServiceClient }

func (f *fRoleCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListRoleResponse, error) {
	return &permissionV1.ListRoleResponse{Total: 1}, nil
}
func (f *fRoleCli) Count(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.CountRoleResponse, error) {
	return &permissionV1.CountRoleResponse{Count: 1}, nil
}
func (f *fRoleCli) Get(_ context.Context, _ *permissionV1.GetRoleRequest, _ ...grpc.CallOption) (*permissionV1.Role, error) {
	return &permissionV1.Role{Id: trans.Ptr(int64(1))}, nil
}
func (f *fRoleCli) Create(_ context.Context, _ *permissionV1.CreateRoleRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fRoleCli) Update(_ context.Context, _ *permissionV1.UpdateRoleRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fRoleCli) Delete(_ context.Context, _ *permissionV1.DeleteRoleRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fUserCli struct{ identityV1.UserServiceClient }

func (f *fUserCli) Get(_ context.Context, _ *identityV1.GetUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	return &identityV1.User{Id: trans.Ptr(int64(1)), Username: trans.Ptr("admin")}, nil
}
func (f *fUserCli) Create(_ context.Context, _ *identityV1.CreateUserRequest, _ ...grpc.CallOption) (*identityV1.User, error) {
	return &identityV1.User{Id: trans.Ptr(int64(2))}, nil
}

type fOrgCli struct{ identityV1.OrgUnitServiceClient }

func (f *fOrgCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.ListOrgUnitResponse, error) {
	return &identityV1.ListOrgUnitResponse{Total: 1}, nil
}
func (f *fOrgCli) Count(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.CountOrgUnitResponse, error) {
	return &identityV1.CountOrgUnitResponse{Count: 1}, nil
}
func (f *fOrgCli) Get(_ context.Context, _ *identityV1.GetOrgUnitRequest, _ ...grpc.CallOption) (*identityV1.OrgUnit, error) {
	return &identityV1.OrgUnit{Id: trans.Ptr(int64(1))}, nil
}
func (f *fOrgCli) Create(_ context.Context, _ *identityV1.CreateOrgUnitRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fOrgCli) Update(_ context.Context, _ *identityV1.UpdateOrgUnitRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fOrgCli) Delete(_ context.Context, _ *identityV1.DeleteOrgUnitRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fPosCli struct{ identityV1.PositionServiceClient }

func (f *fPosCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.ListPositionResponse, error) {
	return &identityV1.ListPositionResponse{Total: 1}, nil
}
func (f *fPosCli) Count(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*identityV1.CountPositionResponse, error) {
	return &identityV1.CountPositionResponse{Count: 1}, nil
}
func (f *fPosCli) Get(_ context.Context, _ *identityV1.GetPositionRequest, _ ...grpc.CallOption) (*identityV1.Position, error) {
	return &identityV1.Position{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPosCli) Create(_ context.Context, _ *identityV1.CreatePositionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fPosCli) Update(_ context.Context, _ *identityV1.UpdatePositionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fPosCli) Delete(_ context.Context, _ *identityV1.DeletePositionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fLangCli struct{ dictV1.LanguageServiceClient }

func (f *fLangCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*dictV1.ListLanguageResponse, error) {
	return &dictV1.ListLanguageResponse{Total: 1}, nil
}
func (f *fLangCli) Get(_ context.Context, _ *dictV1.GetLanguageRequest, _ ...grpc.CallOption) (*dictV1.Language, error) {
	return &dictV1.Language{Id: trans.Ptr(int64(1))}, nil
}
func (f *fLangCli) Create(_ context.Context, _ *dictV1.CreateLanguageRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fLangCli) Update(_ context.Context, _ *dictV1.UpdateLanguageRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fLangCli) Delete(_ context.Context, _ *dictV1.DeleteLanguageRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fDictTypeCli struct{ dictV1.DictTypeServiceClient }

func (f *fDictTypeCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*dictV1.ListDictTypeResponse, error) {
	return &dictV1.ListDictTypeResponse{Total: 1}, nil
}
func (f *fDictTypeCli) Get(_ context.Context, _ *dictV1.GetDictTypeRequest, _ ...grpc.CallOption) (*dictV1.DictType, error) {
	return &dictV1.DictType{Id: trans.Ptr(int64(1))}, nil
}
func (f *fDictTypeCli) Create(_ context.Context, _ *dictV1.CreateDictTypeRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fDictTypeCli) Update(_ context.Context, _ *dictV1.UpdateDictTypeRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fDictTypeCli) Delete(_ context.Context, _ *dictV1.DeleteDictTypeRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fDictEntryCli struct{ dictV1.DictEntryServiceClient }

func (f *fDictEntryCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*dictV1.ListDictEntryResponse, error) {
	return &dictV1.ListDictEntryResponse{Total: 1}, nil
}
func (f *fDictEntryCli) Create(_ context.Context, _ *dictV1.CreateDictEntryRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fDictEntryCli) Update(_ context.Context, _ *dictV1.UpdateDictEntryRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fDictEntryCli) Delete(_ context.Context, _ *dictV1.DeleteDictEntryRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fDictEntryCli) ListByTypeCode(_ context.Context, _ *dictV1.ListDictEntryByTypeCodeRequest, _ ...grpc.CallOption) (*dictV1.ListDictEntryByTypeCodeResponse, error) {
	return &dictV1.ListDictEntryByTypeCodeResponse{}, nil
}

type fLoginPolicyCli struct{ authenticationV1.LoginPolicyServiceClient }

func (f *fLoginPolicyCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*authenticationV1.ListLoginPolicyResponse, error) {
	return &authenticationV1.ListLoginPolicyResponse{Total: 1}, nil
}
func (f *fLoginPolicyCli) Get(_ context.Context, _ *authenticationV1.GetLoginPolicyRequest, _ ...grpc.CallOption) (*authenticationV1.LoginPolicy, error) {
	return &authenticationV1.LoginPolicy{Id: trans.Ptr(int64(1))}, nil
}
func (f *fLoginPolicyCli) Create(_ context.Context, _ *authenticationV1.CreateLoginPolicyRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fLoginPolicyCli) Update(_ context.Context, _ *authenticationV1.UpdateLoginPolicyRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fLoginPolicyCli) Delete(_ context.Context, _ *authenticationV1.DeleteLoginPolicyRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fSocialCli struct{ socialV1.SocialServiceClient }

func (f *fSocialCli) ListSocialAccounts(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*socialV1.ListSocialAccountsResponse, error) {
	return &socialV1.ListSocialAccountsResponse{Total: 1}, nil
}
func (f *fSocialCli) GetSocialAccount(_ context.Context, _ *socialV1.GetSocialAccountRequest, _ ...grpc.CallOption) (*socialV1.SocialAccount, error) {
	return &socialV1.SocialAccount{Id: trans.Ptr(int64(1))}, nil
}
func (f *fSocialCli) CreateSocialAccount(_ context.Context, _ *socialV1.CreateSocialAccountRequest, _ ...grpc.CallOption) (*socialV1.SocialAccount, error) {
	return &socialV1.SocialAccount{Id: trans.Ptr(int64(1))}, nil
}
func (f *fSocialCli) UpdateSocialAccount(_ context.Context, _ *socialV1.UpdateSocialAccountRequest, _ ...grpc.CallOption) (*socialV1.SocialAccount, error) {
	return &socialV1.SocialAccount{Id: trans.Ptr(int64(1))}, nil
}
func (f *fSocialCli) DeleteSocialAccount(_ context.Context, _ *socialV1.DeleteSocialAccountRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fSocialCli) ListSocialDistributions(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*socialV1.ListSocialDistributionsResponse, error) {
	return &socialV1.ListSocialDistributionsResponse{Total: 1}, nil
}
func (f *fSocialCli) GetSocialDistribution(_ context.Context, _ *socialV1.GetSocialDistributionRequest, _ ...grpc.CallOption) (*socialV1.SocialDistribution, error) {
	return &socialV1.SocialDistribution{Id: trans.Ptr(int64(1))}, nil
}
func (f *fSocialCli) CreateSocialDistribution(_ context.Context, _ *socialV1.CreateSocialDistributionRequest, _ ...grpc.CallOption) (*socialV1.SocialDistribution, error) {
	return &socialV1.SocialDistribution{Id: trans.Ptr(int64(1))}, nil
}
func (f *fSocialCli) UpdateSocialDistribution(_ context.Context, _ *socialV1.UpdateSocialDistributionRequest, _ ...grpc.CallOption) (*socialV1.SocialDistribution, error) {
	return &socialV1.SocialDistribution{Id: trans.Ptr(int64(1))}, nil
}
func (f *fSocialCli) DeleteSocialDistribution(_ context.Context, _ *socialV1.DeleteSocialDistributionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fSocialCli) PublishSocialDistribution(_ context.Context, _ *socialV1.PublishSocialDistributionRequest, _ ...grpc.CallOption) (*socialV1.SocialDistribution, error) {
	return &socialV1.SocialDistribution{Id: trans.Ptr(int64(1))}, nil
}
func (f *fSocialCli) RefreshSocialDistributionStats(_ context.Context, _ *socialV1.RefreshSocialDistributionStatsRequest, _ ...grpc.CallOption) (*socialV1.SocialDistribution, error) {
	return &socialV1.SocialDistribution{Id: trans.Ptr(int64(1))}, nil
}
func (f *fSocialCli) ListSocialDistributionStatsHistory(_ context.Context, _ *socialV1.ListSocialDistributionStatsHistoryRequest, _ ...grpc.CallOption) (*socialV1.ListSocialDistributionStatsHistoryResponse, error) {
	return &socialV1.ListSocialDistributionStatsHistoryResponse{}, nil
}
func (f *fSocialCli) GetSocialDistributionSummary(_ context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*socialV1.SocialDistributionSummary, error) {
	return &socialV1.SocialDistributionSummary{}, nil
}
func (f *fSocialCli) MoveSocialDistribution(_ context.Context, _ *socialV1.MoveSocialDistributionRequest, _ ...grpc.CallOption) (*socialV1.SocialDistribution, error) {
	return &socialV1.SocialDistribution{Id: trans.Ptr(int64(1))}, nil
}
func (f *fSocialCli) ListSocialInbox(_ context.Context, _ *socialV1.ListSocialInboxRequest, _ ...grpc.CallOption) (*socialV1.ListSocialInboxResponse, error) {
	return &socialV1.ListSocialInboxResponse{}, nil
}
func (f *fSocialCli) MarkSocialInboxRead(_ context.Context, _ *socialV1.MarkSocialInboxReadRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// ─── Tests ────────────────────────────────────────────────────────

func TestAdminWaveA_AllServices(t *testing.T) {
	pCtx := platformAdminCtx(1)
	tCtx := tenantOperatorCtx(2, 7)
	l := adminTestLogger()
	mask := &fieldmaskpb.FieldMask{Paths: []string{"name"}}

	// TenantService
	tSvc := &TenantService{log: l, tenantServiceClient: &fTenantCli{}, userServiceClient: &fUserCli{}, roleServiceClient: &fRoleCli{}}
	_, err := tSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = tSvc.Count(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = tSvc.Get(pCtx, &identityV1.GetTenantRequest{})
	require.NoError(t, err)
	_, err = tSvc.TenantExists(pCtx, &identityV1.TenantExistsRequest{})
	require.NoError(t, err)
	_, err = tSvc.Create(tCtx, &identityV1.CreateTenantRequest{Data: &identityV1.Tenant{}})
	assertForbidden(t, "Tenant.Create", err)
	_, err = tSvc.Create(pCtx, nil)
	require.Error(t, err)
	_, err = tSvc.Create(pCtx, &identityV1.CreateTenantRequest{Data: &identityV1.Tenant{Name: trans.Ptr("t1")}})
	require.NoError(t, err)
	_, err = tSvc.Update(pCtx, &identityV1.UpdateTenantRequest{Id: 1, Data: &identityV1.Tenant{Name: trans.Ptr("t2")}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = tSvc.Delete(pCtx, &identityV1.DeleteTenantRequest{})
	require.NoError(t, err)

	// RoleService
	rSvc := &RoleService{log: l, roleServiceClient: &fRoleCli{}, tenantServiceClient: &fTenantCli{}}
	_, err = rSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = rSvc.Count(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = rSvc.Get(pCtx, &permissionV1.GetRoleRequest{})
	require.NoError(t, err)
	_, err = rSvc.Create(pCtx, &permissionV1.CreateRoleRequest{Data: &permissionV1.Role{Name: trans.Ptr("r1")}})
	require.NoError(t, err)
	_, err = rSvc.Update(pCtx, &permissionV1.UpdateRoleRequest{Id: 1, Data: &permissionV1.Role{Name: trans.Ptr("r2")}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = rSvc.Delete(pCtx, &permissionV1.DeleteRoleRequest{})
	require.NoError(t, err)

	// OrgUnitService
	oSvc := &OrgUnitService{log: l, orgUnitServiceClient: &fOrgCli{}, userServiceClient: &fUserCli{}}
	_, err = oSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = oSvc.Count(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = oSvc.Get(pCtx, &identityV1.GetOrgUnitRequest{})
	require.NoError(t, err)
	_, err = oSvc.Create(pCtx, &identityV1.CreateOrgUnitRequest{Data: &identityV1.OrgUnit{Name: trans.Ptr("o1")}})
	require.NoError(t, err)
	_, err = oSvc.Update(pCtx, &identityV1.UpdateOrgUnitRequest{Id: 1, Data: &identityV1.OrgUnit{Name: trans.Ptr("o2")}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = oSvc.Delete(pCtx, &identityV1.DeleteOrgUnitRequest{})
	require.NoError(t, err)

	// PositionService
	pSvc := &PositionService{log: l, positionServiceClient: &fPosCli{}, orgUnitServiceClient: &fOrgCli{}}
	_, err = pSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pSvc.Count(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pSvc.Get(pCtx, &identityV1.GetPositionRequest{})
	require.NoError(t, err)
	_, err = pSvc.Create(pCtx, &identityV1.CreatePositionRequest{Data: &identityV1.Position{Name: trans.Ptr("p1")}})
	require.NoError(t, err)
	_, err = pSvc.Update(pCtx, &identityV1.UpdatePositionRequest{Id: 1, Data: &identityV1.Position{Name: trans.Ptr("p2")}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = pSvc.Delete(pCtx, &identityV1.DeletePositionRequest{})
	require.NoError(t, err)

	// LanguageService
	langSvc := &LanguageService{log: l, languageServiceClient: &fLangCli{}}
	_, err = langSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = langSvc.Get(pCtx, &dictV1.GetLanguageRequest{})
	require.NoError(t, err)
	_, err = langSvc.Create(pCtx, &dictV1.CreateLanguageRequest{Data: &dictV1.Language{}})
	require.NoError(t, err)
	_, err = langSvc.Update(pCtx, &dictV1.UpdateLanguageRequest{Id: 1, Data: &dictV1.Language{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = langSvc.Delete(pCtx, &dictV1.DeleteLanguageRequest{})
	require.NoError(t, err)

	// DictTypeService & DictEntryService
	dtSvc := &DictTypeService{log: l, dictTypeServiceClient: &fDictTypeCli{}}
	_, err = dtSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = dtSvc.Get(pCtx, &dictV1.GetDictTypeRequest{})
	require.NoError(t, err)
	_, err = dtSvc.Create(pCtx, &dictV1.CreateDictTypeRequest{Data: &dictV1.DictType{}})
	require.NoError(t, err)
	_, err = dtSvc.Update(pCtx, &dictV1.UpdateDictTypeRequest{Id: 1, Data: &dictV1.DictType{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = dtSvc.Delete(pCtx, &dictV1.DeleteDictTypeRequest{})
	require.NoError(t, err)

	deSvc := &DictEntryService{log: l, dictEntryServiceClient: &fDictEntryCli{}}
	_, err = deSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = deSvc.ListByTypeCode(pCtx, &dictV1.ListDictEntryByTypeCodeRequest{})
	require.NoError(t, err)
	_, err = deSvc.Create(pCtx, &dictV1.CreateDictEntryRequest{Data: &dictV1.DictEntry{}})
	require.NoError(t, err)
	_, err = deSvc.Update(pCtx, &dictV1.UpdateDictEntryRequest{Id: 1, Data: &dictV1.DictEntry{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = deSvc.Delete(pCtx, &dictV1.DeleteDictEntryRequest{})
	require.NoError(t, err)

	// LoginPolicyService
	lpSvc := &LoginPolicyService{log: l, loginPolicyServiceClient: &fLoginPolicyCli{}}
	_, err = lpSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = lpSvc.Get(pCtx, &authenticationV1.GetLoginPolicyRequest{})
	require.NoError(t, err)
	_, err = lpSvc.Create(pCtx, &authenticationV1.CreateLoginPolicyRequest{Data: &authenticationV1.LoginPolicy{}})
	require.NoError(t, err)
	_, err = lpSvc.Update(pCtx, &authenticationV1.UpdateLoginPolicyRequest{Id: 1, Data: &authenticationV1.LoginPolicy{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = lpSvc.Delete(pCtx, &authenticationV1.DeleteLoginPolicyRequest{})
	require.NoError(t, err)

	// SocialService (all 17 methods!)
	sSvc := &SocialService{log: l, socialServiceClient: &fSocialCli{}}
	_, err = sSvc.ListSocialAccounts(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = sSvc.GetSocialAccount(pCtx, &socialV1.GetSocialAccountRequest{})
	require.NoError(t, err)
	_, err = sSvc.CreateSocialAccount(pCtx, &socialV1.CreateSocialAccountRequest{Data: &socialV1.SocialAccount{}})
	require.NoError(t, err)
	_, err = sSvc.UpdateSocialAccount(pCtx, &socialV1.UpdateSocialAccountRequest{Id: 1, Data: &socialV1.SocialAccount{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = sSvc.DeleteSocialAccount(pCtx, &socialV1.DeleteSocialAccountRequest{})
	require.NoError(t, err)
	_, err = sSvc.ListSocialDistributions(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = sSvc.GetSocialDistribution(pCtx, &socialV1.GetSocialDistributionRequest{})
	require.NoError(t, err)
	_, err = sSvc.CreateSocialDistribution(pCtx, &socialV1.CreateSocialDistributionRequest{Data: &socialV1.SocialDistribution{}})
	require.NoError(t, err)
	_, err = sSvc.UpdateSocialDistribution(pCtx, &socialV1.UpdateSocialDistributionRequest{Id: 1, Data: &socialV1.SocialDistribution{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = sSvc.DeleteSocialDistribution(pCtx, &socialV1.DeleteSocialDistributionRequest{})
	require.NoError(t, err)
	_, err = sSvc.PublishSocialDistribution(pCtx, &socialV1.PublishSocialDistributionRequest{})
	require.NoError(t, err)
	_, err = sSvc.RefreshSocialDistributionStats(pCtx, &socialV1.RefreshSocialDistributionStatsRequest{})
	require.NoError(t, err)
	_, err = sSvc.ListSocialDistributionStatsHistory(pCtx, &socialV1.ListSocialDistributionStatsHistoryRequest{})
	require.NoError(t, err)
	_, err = sSvc.GetSocialDistributionSummary(pCtx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = sSvc.MoveSocialDistribution(pCtx, &socialV1.MoveSocialDistributionRequest{})
	require.NoError(t, err)
	_, err = sSvc.ListSocialInbox(pCtx, &socialV1.ListSocialInboxRequest{})
	require.NoError(t, err)
	_, err = sSvc.MarkSocialInboxRead(pCtx, &socialV1.MarkSocialInboxReadRequest{})
	require.NoError(t, err)
}
