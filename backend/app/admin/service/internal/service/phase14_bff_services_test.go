package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

func platformAdminCtx(userID int64) context.Context {
	return auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{
		UserId:          userID,
		TenantId:        trans.Ptr(int64(0)),
		IsPlatformAdmin: trans.Ptr(true),
		Roles:           []string{"platform:admin"},
	})
}

// ─── Fake clients ─────────────────────────────────────────────────

type fakeApiClient struct {
	permissionV1.ApiServiceClient
}

func (f *fakeApiClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListApiResponse, error) {
	return &permissionV1.ListApiResponse{Items: []*permissionV1.Api{{Id: trans.Ptr(int64(1))}}, Total: 1}, nil
}
func (f *fakeApiClient) Get(_ context.Context, _ *permissionV1.GetApiRequest, _ ...grpc.CallOption) (*permissionV1.Api, error) {
	return &permissionV1.Api{Id: trans.Ptr(int64(1))}, nil
}
func (f *fakeApiClient) Create(_ context.Context, _ *permissionV1.CreateApiRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeApiClient) Update(_ context.Context, _ *permissionV1.UpdateApiRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakeApiClient) Delete(_ context.Context, _ *permissionV1.DeleteApiRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakePermClient struct {
	permissionV1.PermissionServiceClient
}

func (f *fakePermClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListPermissionResponse, error) {
	return &permissionV1.ListPermissionResponse{Items: []*permissionV1.Permission{{Id: trans.Ptr(int64(10))}}, Total: 1}, nil
}
func (f *fakePermClient) Get(_ context.Context, _ *permissionV1.GetPermissionRequest, _ ...grpc.CallOption) (*permissionV1.Permission, error) {
	return &permissionV1.Permission{Id: trans.Ptr(int64(10))}, nil
}
func (f *fakePermClient) Create(_ context.Context, _ *permissionV1.CreatePermissionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakePermClient) Update(_ context.Context, _ *permissionV1.UpdatePermissionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fakePermClient) Delete(_ context.Context, _ *permissionV1.DeletePermissionRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakeRoleClientForPerm struct {
	permissionV1.RoleServiceClient
	ids []int64
}

func (f *fakeRoleClientForPerm) ListPermissionIds(_ context.Context, _ *permissionV1.ListPermissionIdsRequest, _ ...grpc.CallOption) (*permissionV1.ListPermissionIdsResponse, error) {
	return &permissionV1.ListPermissionIdsResponse{PermissionIds: f.ids}, nil
}

type fakeLoginAuditClient struct{ auditV1.LoginAuditLogServiceClient }

func (f *fakeLoginAuditClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*auditV1.ListLoginAuditLogResponse, error) {
	return &auditV1.ListLoginAuditLogResponse{Items: []*auditV1.LoginAuditLog{{Username: trans.Ptr("alice"), IpAddress: trans.Ptr("127.0.0.1")}}, Total: 1}, nil
}

type fakeApiAuditClient struct{ auditV1.ApiAuditLogServiceClient }

func (f *fakeApiAuditClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*auditV1.ListApiAuditLogResponse, error) {
	return &auditV1.ListApiAuditLogResponse{Items: []*auditV1.ApiAuditLog{{Path: trans.Ptr("/admin/v1/posts"), HttpMethod: trans.Ptr("GET")}}, Total: 1}, nil
}

type fakeOpAuditClient struct{ auditV1.OperationAuditLogServiceClient }

func (f *fakeOpAuditClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*auditV1.ListOperationAuditLogResponse, error) {
	return &auditV1.ListOperationAuditLogResponse{Items: []*auditV1.OperationAuditLog{{Username: trans.Ptr("alice"), ResourceType: trans.Ptr("post")}}, Total: 1}, nil
}

type fakeDataAccessAuditClient struct{ auditV1.DataAccessAuditLogServiceClient }

func (f *fakeDataAccessAuditClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*auditV1.ListDataAccessAuditLogResponse, error) {
	return &auditV1.ListDataAccessAuditLogResponse{Items: []*auditV1.DataAccessAuditLog{{Username: trans.Ptr("alice"), TableName: trans.Ptr("posts")}}, Total: 1}, nil
}

type fakePermAuditClient struct{ auditV1.PermissionAuditLogServiceClient }

func (f *fakePermAuditClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*auditV1.ListPermissionAuditLogResponse, error) {
	return &auditV1.ListPermissionAuditLogResponse{Items: []*auditV1.PermissionAuditLog{{OperatorId: trans.Ptr(int64(1))}}, Total: 1}, nil
}

type fakePolicyEvalClient struct{ permissionV1.PolicyEvaluationLogServiceClient }

func (f *fakePolicyEvalClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListPolicyEvaluationLogResponse, error) {
	return &permissionV1.ListPolicyEvaluationLogResponse{Items: []*permissionV1.PolicyEvaluationLog{{UserId: trans.Ptr(int64(1))}}, Total: 1}, nil
}

type fakeUsageAuditClient struct{ aiV1.AiUsageLogServiceClient }

func (f *fakeUsageAuditClient) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*aiV1.ListAiUsageLogResponse, error) {
	return &aiV1.ListAiUsageLogResponse{Items: []*aiV1.AiUsageLog{{ModelName: trans.Ptr("gpt-4o-mini")}}, Total: 1}, nil
}

// ─── Tests ────────────────────────────────────────────────────────

func TestAdminApiService_CRUDAndGuards(t *testing.T) {
	svc := &ApiService{log: adminTestLogger(), apiServiceClient: &fakeApiClient{}}
	pCtx := platformAdminCtx(1)
	tCtx := tenantOperatorCtx(2, 7)

	resp, err := svc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), resp.GetTotal())

	got, err := svc.Get(pCtx, &permissionV1.GetApiRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), got.GetId())

	// Non-platform admin forbidden
	_, err = svc.Create(tCtx, &permissionV1.CreateApiRequest{Data: &permissionV1.Api{}})
	assertForbidden(t, "ApiService.Create", err)
	_, err = svc.Update(tCtx, &permissionV1.UpdateApiRequest{Data: &permissionV1.Api{}})
	assertForbidden(t, "ApiService.Update", err)
	_, err = svc.Delete(tCtx, &permissionV1.DeleteApiRequest{})
	assertForbidden(t, "ApiService.Delete", err)

	// Nil param
	_, err = svc.Create(pCtx, nil)
	require.Error(t, err)
	_, err = svc.Update(pCtx, nil)
	require.Error(t, err)

	// Happy path
	_, err = svc.Create(pCtx, &permissionV1.CreateApiRequest{Data: &permissionV1.Api{Path: trans.Ptr("/x")}})
	require.NoError(t, err)
	_, err = svc.Update(pCtx, &permissionV1.UpdateApiRequest{Id: 1, Data: &permissionV1.Api{Path: trans.Ptr("/y")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"path"}}})
	require.NoError(t, err)
	_, err = svc.Delete(pCtx, &permissionV1.DeleteApiRequest{QueryBy: &permissionV1.DeleteApiRequest_Id{Id: 1}})
	require.NoError(t, err)
}

func TestAdminPermissionService_ListAndCRUD(t *testing.T) {
	roleCli := &fakeRoleClientForPerm{}
	svc := &PermissionService{
		log:                     adminTestLogger(),
		permissionServiceClient: &fakePermClient{},
		roleServiceClient:       roleCli,
	}
	pCtx := platformAdminCtx(1)
	tCtx := tenantOperatorCtx(2, 7)

	// Platform list
	resp, err := svc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), resp.GetTotal())

	// Tenant with no permissions returns empty
	roleCli.ids = nil
	resp, err = svc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Empty(t, resp.GetItems())

	// Tenant with scoped permissions
	roleCli.ids = []int64{10}
	resp, err = svc.List(tCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(1), resp.GetTotal())

	// Get / Create / Update / Delete
	got, err := svc.Get(pCtx, &permissionV1.GetPermissionRequest{})
	require.NoError(t, err)
	require.Equal(t, int64(10), got.GetId())

	_, err = svc.Create(pCtx, &permissionV1.CreatePermissionRequest{Data: &permissionV1.Permission{Code: trans.Ptr("p1")}})
	require.NoError(t, err)
	_, err = svc.Update(pCtx, &permissionV1.UpdatePermissionRequest{Id: 10, Data: &permissionV1.Permission{Code: trans.Ptr("p2")}, UpdateMask: &fieldmaskpb.FieldMask{Paths: []string{"code"}}})
	require.NoError(t, err)
	_, err = svc.Delete(pCtx, &permissionV1.DeletePermissionRequest{QueryBy: &permissionV1.DeletePermissionRequest_Id{Id: 10}})
	require.NoError(t, err)
}

func TestAdminAuditExportService_AllTypesAndFormats(t *testing.T) {
	svc := &AuditExportService{
		log:                    adminTestLogger(),
		loginClient:            &fakeLoginAuditClient{},
		apiClient:              &fakeApiAuditClient{},
		operationClient:        &fakeOpAuditClient{},
		dataAccessClient:       &fakeDataAccessAuditClient{},
		permissionClient:       &fakePermAuditClient{},
		policyEvaluationClient: &fakePolicyEvalClient{},
		usageClient:            &fakeUsageAuditClient{},
		tokenChecker: &fakeTokenChecker{
			valid: true,
			payload: &authenticationV1.UserTokenPayload{
				UserId:          1,
				TenantId:        trans.Ptr(int64(0)),
				IsPlatformAdmin: trans.Ptr(true),
			},
		},
	}

	// Missing Authorization -> 401
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/v1/audit-logs:export?type=login", nil)
	require.NoError(t, svc.ServeExport(rec, req))
	require.Equal(t, http.StatusUnauthorized, rec.Code)

	// Export all types as CSV
	for _, typ := range []string{"login", "api", "operation", "data_access", "permission", "policy_evaluation"} {
		r := httptest.NewRecorder()
		httpReq := httptest.NewRequest(http.MethodGet, "/admin/v1/audit-logs:export?type="+typ+"&format=csv", nil)
		httpReq.Header.Set("Authorization", "Bearer valid-token")
		require.NoError(t, svc.ServeExport(r, httpReq))
		require.Equal(t, http.StatusOK, r.Code, "type=%s", typ)
		require.Contains(t, r.Header().Get("Content-Type"), "text/csv")
	}

	// Unknown type -> 400
	badRec := httptest.NewRecorder()
	badReq := httptest.NewRequest(http.MethodGet, "/admin/v1/audit-logs:export?type=unknown", nil)
	badReq.Header.Set("Authorization", "Bearer valid-token")
	require.NoError(t, svc.ServeExport(badRec, badReq))
	require.Equal(t, http.StatusBadRequest, badRec.Code)
}
