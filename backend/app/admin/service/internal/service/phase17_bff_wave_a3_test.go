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

	aiV1 "go-wind-cms/api/gen/go/ai/service/v1"
	auditV1 "go-wind-cms/api/gen/go/audit/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	interactionV1 "go-wind-cms/api/gen/go/interaction/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
)

type fApiAuditFull struct{ auditV1.ApiAuditLogServiceClient }

func (f *fApiAuditFull) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*auditV1.ListApiAuditLogResponse, error) {
	return &auditV1.ListApiAuditLogResponse{Total: 1}, nil
}
func (f *fApiAuditFull) Get(_ context.Context, _ *auditV1.GetApiAuditLogRequest, _ ...grpc.CallOption) (*auditV1.ApiAuditLog, error) {
	return &auditV1.ApiAuditLog{Id: trans.Ptr(int64(1))}, nil
}
func (f *fApiAuditFull) Create(_ context.Context, _ *auditV1.CreateApiAuditLogRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fPolicyEvalFull struct{ permissionV1.PolicyEvaluationLogServiceClient }

func (f *fPolicyEvalFull) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListPolicyEvaluationLogResponse, error) {
	return &permissionV1.ListPolicyEvaluationLogResponse{Total: 1}, nil
}
func (f *fPolicyEvalFull) Get(_ context.Context, _ *permissionV1.GetPolicyEvaluationLogRequest, _ ...grpc.CallOption) (*permissionV1.PolicyEvaluationLog, error) {
	return &permissionV1.PolicyEvaluationLog{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPolicyEvalFull) Create(_ context.Context, _ *permissionV1.CreatePolicyEvaluationLogRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fPermAuditFull struct{ auditV1.PermissionAuditLogServiceClient }

func (f *fPermAuditFull) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*auditV1.ListPermissionAuditLogResponse, error) {
	return &auditV1.ListPermissionAuditLogResponse{Total: 1}, nil
}
func (f *fPermAuditFull) Get(_ context.Context, _ *auditV1.GetPermissionAuditLogRequest, _ ...grpc.CallOption) (*auditV1.PermissionAuditLog, error) {
	return &auditV1.PermissionAuditLog{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPermAuditFull) Create(_ context.Context, _ *auditV1.CreatePermissionAuditLogRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fDataAccessFull struct{ auditV1.DataAccessAuditLogServiceClient }

func (f *fDataAccessFull) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*auditV1.ListDataAccessAuditLogResponse, error) {
	return &auditV1.ListDataAccessAuditLogResponse{Total: 1}, nil
}
func (f *fDataAccessFull) Get(_ context.Context, _ *auditV1.GetDataAccessAuditLogRequest, _ ...grpc.CallOption) (*auditV1.DataAccessAuditLog, error) {
	return &auditV1.DataAccessAuditLog{Id: trans.Ptr(int64(1))}, nil
}
func (f *fDataAccessFull) Create(_ context.Context, _ *auditV1.CreateDataAccessAuditLogRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fLoginAuditFull struct{ auditV1.LoginAuditLogServiceClient }

func (f *fLoginAuditFull) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*auditV1.ListLoginAuditLogResponse, error) {
	return &auditV1.ListLoginAuditLogResponse{Total: 1}, nil
}
func (f *fLoginAuditFull) Get(_ context.Context, _ *auditV1.GetLoginAuditLogRequest, _ ...grpc.CallOption) (*auditV1.LoginAuditLog, error) {
	return &auditV1.LoginAuditLog{Id: trans.Ptr(int64(1))}, nil
}
func (f *fLoginAuditFull) Create(_ context.Context, _ *auditV1.CreateLoginAuditLogRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fOpAuditFull struct{ auditV1.OperationAuditLogServiceClient }

func (f *fOpAuditFull) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*auditV1.ListOperationAuditLogResponse, error) {
	return &auditV1.ListOperationAuditLogResponse{Total: 1}, nil
}
func (f *fOpAuditFull) Get(_ context.Context, _ *auditV1.GetOperationAuditLogRequest, _ ...grpc.CallOption) (*auditV1.OperationAuditLog, error) {
	return &auditV1.OperationAuditLog{Id: trans.Ptr(int64(1))}, nil
}
func (f *fOpAuditFull) Create(_ context.Context, _ *auditV1.CreateOperationAuditLogRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fAiAgentCli struct{ aiV1.AiAgentServiceClient }

func (f *fAiAgentCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*aiV1.ListAiAgentAppsResponse, error) {
	return &aiV1.ListAiAgentAppsResponse{Total: 1}, nil
}
func (f *fAiAgentCli) Get(_ context.Context, _ *aiV1.GetAiAgentAppRequest, _ ...grpc.CallOption) (*aiV1.AiAgentApp, error) {
	return &aiV1.AiAgentApp{Id: trans.Ptr(int64(1))}, nil
}
func (f *fAiAgentCli) Create(_ context.Context, _ *aiV1.CreateAiAgentAppRequest, _ ...grpc.CallOption) (*aiV1.AiAgentApp, error) {
	return &aiV1.AiAgentApp{Id: trans.Ptr(int64(1))}, nil
}
func (f *fAiAgentCli) Update(_ context.Context, _ *aiV1.UpdateAiAgentAppRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fAiAgentCli) Delete(_ context.Context, _ *aiV1.DeleteAiAgentAppRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fAiAgentCli) Run(_ context.Context, _ *aiV1.RunAiAgentAppRequest, _ ...grpc.CallOption) (*aiV1.AiAgentRun, error) {
	return &aiV1.AiAgentRun{Id: trans.Ptr(int64(1))}, nil
}
func (f *fAiAgentCli) ListRuns(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*aiV1.ListAiAgentRunsResponse, error) {
	return &aiV1.ListAiAgentRunsResponse{Total: 1}, nil
}
func (f *fAiAgentCli) GetRun(_ context.Context, _ *aiV1.GetAiAgentRunRequest, _ ...grpc.CallOption) (*aiV1.AiAgentRun, error) {
	return &aiV1.AiAgentRun{Id: trans.Ptr(int64(1))}, nil
}

type fAiConvCli struct{ aiV1.AiConversationServiceClient }

func (f *fAiConvCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*aiV1.ListAiConversationResponse, error) {
	return &aiV1.ListAiConversationResponse{Total: 1}, nil
}
func (f *fAiConvCli) Get(_ context.Context, _ *aiV1.GetAiConversationRequest, _ ...grpc.CallOption) (*aiV1.AiConversation, error) {
	return &aiV1.AiConversation{Id: trans.Ptr(int64(1))}, nil
}
func (f *fAiConvCli) Update(_ context.Context, _ *aiV1.UpdateAiConversationRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fAiConvCli) Delete(_ context.Context, _ *aiV1.DeleteAiConversationRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fAiConvCli) Count(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*aiV1.CountAiConversationResponse, error) {
	return &aiV1.CountAiConversationResponse{Count: 1}, nil
}

type fAiMsgCli struct{ aiV1.AiMessageServiceClient }

func (f *fAiMsgCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*aiV1.ListAiMessageResponse, error) {
	return &aiV1.ListAiMessageResponse{Total: 1}, nil
}
func (f *fAiMsgCli) Count(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*aiV1.CountAiMessageResponse, error) {
	return &aiV1.CountAiMessageResponse{Count: 1}, nil
}
func (f *fAiMsgCli) Delete(_ context.Context, _ *aiV1.DeleteAiMessageRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fAiUsageCli struct{ aiV1.AiUsageLogServiceClient }

func (f *fAiUsageCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*aiV1.ListAiUsageLogResponse, error) {
	return &aiV1.ListAiUsageLogResponse{Total: 1}, nil
}
func (f *fAiUsageCli) Count(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*aiV1.CountAiUsageLogResponse, error) {
	return &aiV1.CountAiUsageLogResponse{Count: 1}, nil
}

type fAiContentCli struct{ aiV1.AiContentServiceClient }

func (f *fAiContentCli) GenerateContent(_ context.Context, _ *aiV1.GenerateContentRequest, _ ...grpc.CallOption) (*aiV1.GenerateContentResponse, error) {
	return &aiV1.GenerateContentResponse{Content: "ok"}, nil
}
func (f *fAiContentCli) SemanticSearch(_ context.Context, _ *aiV1.SemanticSearchRequest, _ ...grpc.CallOption) (*aiV1.SemanticSearchResponse, error) {
	return &aiV1.SemanticSearchResponse{}, nil
}
func (f *fAiContentCli) RebuildSearchIndex(_ context.Context, _ *emptypb.Empty, _ ...grpc.CallOption) (*aiV1.RebuildSearchIndexResponse, error) {
	return &aiV1.RebuildSearchIndexResponse{}, nil
}
func (f *fAiContentCli) GetSafetyInsights(_ context.Context, _ *aiV1.SafetyInsightsRequest, _ ...grpc.CallOption) (*aiV1.SafetyInsightsResponse, error) {
	return &aiV1.SafetyInsightsResponse{}, nil
}

type fAiQueryCli struct{ aiV1.AiQueryServiceClient }

func (f *fAiQueryCli) Ask(_ context.Context, _ *aiV1.AskAiQueryRequest, _ ...grpc.CallOption) (*aiV1.AskAiQueryResponse, error) {
	return &aiV1.AskAiQueryResponse{}, nil
}

type fInteractionAdminCli struct{ interactionV1.InteractionAdminServiceClient }

func (f *fInteractionAdminCli) PurgeTargetInteractions(_ context.Context, _ *interactionV1.PurgeTargetInteractionsRequest, _ ...grpc.CallOption) (*interactionV1.PurgeTargetInteractionsResponse, error) {
	return &interactionV1.PurgeTargetInteractionsResponse{}, nil
}
func (f *fInteractionAdminCli) PurgeUserInteractions(_ context.Context, _ *interactionV1.PurgeUserInteractionsRequest, _ ...grpc.CallOption) (*interactionV1.PurgeUserInteractionsResponse, error) {
	return &interactionV1.PurgeUserInteractionsResponse{}, nil
}
func (f *fInteractionAdminCli) ResetCounter(_ context.Context, _ *interactionV1.ResetCounterRequest, _ ...grpc.CallOption) (*interactionV1.ResetCounterResponse, error) {
	return &interactionV1.ResetCounterResponse{}, nil
}

type fMsgRecCli struct{ internalMessageV1.InternalMessageRecipientServiceClient }

func (f *fMsgRecCli) ListUserInbox(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*internalMessageV1.ListUserInboxResponse, error) {
	return &internalMessageV1.ListUserInboxResponse{Total: 0}, nil
}
func (f *fMsgRecCli) DeleteNotificationFromInbox(_ context.Context, _ *internalMessageV1.DeleteNotificationFromInboxRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fMsgCli struct{ internalMessageV1.InternalMessageServiceClient }

func TestAdminWaveA3_AuditAiAndMiscServices(t *testing.T) {
	pCtx := platformAdminCtx(1)
	l := adminTestLogger()
	mask := &fieldmaskpb.FieldMask{Paths: []string{"title"}}

	// Audit log services
	apiLog := &ApiAuditLogService{log: l, apiAuditLogServiceClient: &fApiAuditFull{}, apiServiceClient: &fakeApiClient{}}
	_, _ = apiLog.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = apiLog.Get(pCtx, &auditV1.GetApiAuditLogRequest{})
	_, _ = apiLog.Create(pCtx, &auditV1.CreateApiAuditLogRequest{Data: &auditV1.ApiAuditLog{}})

	peLog := &PolicyEvaluationLogService{log: l, policyEvaluationLogServiceClient: &fPolicyEvalFull{}}
	_, _ = peLog.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = peLog.Get(pCtx, &permissionV1.GetPolicyEvaluationLogRequest{})
	_, _ = peLog.Create(pCtx, &permissionV1.CreatePolicyEvaluationLogRequest{Data: &permissionV1.PolicyEvaluationLog{}})

	paLog := &PermissionAuditLogService{log: l, permissionAuditLogServiceClient: &fPermAuditFull{}}
	_, _ = paLog.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = paLog.Get(pCtx, &auditV1.GetPermissionAuditLogRequest{})
	_, _ = paLog.Create(pCtx, &auditV1.CreatePermissionAuditLogRequest{Data: &auditV1.PermissionAuditLog{}})

	daLog := &DataAccessAuditLogService{log: l, dataAccessAuditLogServiceClient: &fDataAccessFull{}}
	_, _ = daLog.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = daLog.Get(pCtx, &auditV1.GetDataAccessAuditLogRequest{})
	_, _ = daLog.Create(pCtx, &auditV1.CreateDataAccessAuditLogRequest{Data: &auditV1.DataAccessAuditLog{}})

	laLog := &LoginAuditLogService{log: l, loginAuditLogServiceClient: &fLoginAuditFull{}}
	_, _ = laLog.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = laLog.Get(pCtx, &auditV1.GetLoginAuditLogRequest{})
	_, _ = laLog.Create(pCtx, &auditV1.CreateLoginAuditLogRequest{Data: &auditV1.LoginAuditLog{}})

	oaLog := &OperationAuditLogService{log: l, operationAuditLogServiceClient: &fOpAuditFull{}}
	_, _ = oaLog.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = oaLog.Get(pCtx, &auditV1.GetOperationAuditLogRequest{})
	_, _ = oaLog.Create(pCtx, &auditV1.CreateOperationAuditLogRequest{Data: &auditV1.OperationAuditLog{}})

	// AI services
	agSvc := &AiAgentService{log: l, aiAgentServiceClient: &fAiAgentCli{}}
	_, _ = agSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = agSvc.Get(pCtx, &aiV1.GetAiAgentAppRequest{})
	_, _ = agSvc.Create(pCtx, &aiV1.CreateAiAgentAppRequest{Data: &aiV1.AiAgentApp{}})
	_, _ = agSvc.Update(pCtx, &aiV1.UpdateAiAgentAppRequest{Id: 1, Data: &aiV1.AiAgentApp{}, UpdateMask: mask})
	_, _ = agSvc.Delete(pCtx, &aiV1.DeleteAiAgentAppRequest{})
	_, _ = agSvc.Run(pCtx, &aiV1.RunAiAgentAppRequest{})
	_, _ = agSvc.ListRuns(pCtx, &paginationV1.PagingRequest{})
	_, _ = agSvc.GetRun(pCtx, &aiV1.GetAiAgentRunRequest{})

	cvSvc := &AiConversationService{log: l, aiConversationServiceClient: &fAiConvCli{}}
	_, _ = cvSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = cvSvc.Get(pCtx, &aiV1.GetAiConversationRequest{})
	_, _ = cvSvc.Update(pCtx, &aiV1.UpdateAiConversationRequest{Id: 1, Data: &aiV1.AiConversation{}, UpdateMask: mask})
	_, _ = cvSvc.Delete(pCtx, &aiV1.DeleteAiConversationRequest{})
	_, _ = cvSvc.Count(pCtx, &paginationV1.PagingRequest{})

	amSvc := &AiMessageService{log: l, aiMessageServiceClient: &fAiMsgCli{}}
	_, _ = amSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = amSvc.Count(pCtx, &paginationV1.PagingRequest{})
	_, _ = amSvc.Delete(pCtx, &aiV1.DeleteAiMessageRequest{})

	auSvc := &AiUsageLogService{log: l, aiUsageLogServiceClient: &fAiUsageCli{}}
	_, _ = auSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = auSvc.Count(pCtx, &paginationV1.PagingRequest{})

	acSvc := &AiContentService{log: l, aiContentServiceClient: &fAiContentCli{}}
	_, err := acSvc.GenerateContent(pCtx, &aiV1.GenerateContentRequest{})
	require.NoError(t, err)
	_, err = acSvc.SemanticSearch(pCtx, &aiV1.SemanticSearchRequest{})
	require.NoError(t, err)
	_, err = acSvc.RebuildSearchIndex(pCtx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = acSvc.GetSafetyInsights(pCtx, &aiV1.SafetyInsightsRequest{})
	require.NoError(t, err)

	aqSvc := &AiQueryService{log: l, aiQueryServiceClient: &fAiQueryCli{}}
	_, err = aqSvc.Ask(pCtx, &aiV1.AskAiQueryRequest{})
	require.NoError(t, err)

	// InteractionAdminService
	iaSvc := &InteractionAdminService{log: l, interactionAdminServiceClient: &fInteractionAdminCli{}}
	_, err = iaSvc.PurgeTargetInteractions(pCtx, &interactionV1.PurgeTargetInteractionsRequest{})
	require.NoError(t, err)
	_, err = iaSvc.PurgeUserInteractions(pCtx, &interactionV1.PurgeUserInteractionsRequest{})
	require.NoError(t, err)
	_, err = iaSvc.ResetCounter(pCtx, &interactionV1.ResetCounterRequest{})
	require.NoError(t, err)

	// InternalMessageRecipientService
	mrSvc := &InternalMessageRecipientService{log: l, messageServiceClient: &fMsgCli{}, messageRecipientServiceClient: &fMsgRecCli{}}
	_, err = mrSvc.ListUserInbox(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = mrSvc.DeleteNotificationFromInbox(pCtx, &internalMessageV1.DeleteNotificationFromInboxRequest{})
	require.NoError(t, err)

	// UserProfileService
	upSvc := &UserProfileService{log: l, userServiceClient: &fUserCli{}, tenantServiceClient: &fTenantCli{}, orgUnitServiceClient: &fOrgCli{}, positionServiceClient: &fPosCli{}, roleServiceClient: &fRoleCli{}}
	_, err = upSvc.GetUser(pCtx, &emptypb.Empty{})
	require.NoError(t, err)
	_, _ = upSvc.BindContact(pCtx, &identityV1.BindContactRequest{})
	_, _ = upSvc.VerifyContact(pCtx, &identityV1.VerifyContactRequest{})
}
