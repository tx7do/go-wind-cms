package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-cms/app/core/service/internal/data"

	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
)

type PolicyEvaluationLogService struct {
	permissionV1.UnimplementedPolicyEvaluationLogServiceServer

	log *log.Helper

	policyEvaluationLogRepo *data.PolicyEvaluationLogRepo
}

func NewPolicyEvaluationLogService(
	ctx *bootstrap.Context,
	policyEvaluationLogRepo *data.PolicyEvaluationLogRepo,
) *PolicyEvaluationLogService {
	return &PolicyEvaluationLogService{
		log:                     ctx.NewLoggerHelper("policy-evaluation-log/service/core-service"),
		policyEvaluationLogRepo: policyEvaluationLogRepo,
	}
}

func (s *PolicyEvaluationLogService) List(ctx context.Context, req *paginationV1.PagingRequest) (*permissionV1.ListPolicyEvaluationLogResponse, error) {
	resp, err := s.policyEvaluationLogRepo.List(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *PolicyEvaluationLogService) Get(ctx context.Context, req *permissionV1.GetPolicyEvaluationLogRequest) (*permissionV1.PolicyEvaluationLog, error) {
	resp, err := s.policyEvaluationLogRepo.Get(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *PolicyEvaluationLogService) Create(ctx context.Context, req *permissionV1.CreatePolicyEvaluationLogRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}

	if err := s.policyEvaluationLogRepo.Create(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

// ResolvePermissionPolicyByRoute 按路由反查权限点与策略（策略评估日志的
// permission/policy enrichment）。评估埋点专属，gRPC-only（无 HTTP 路由、
// 不进接口管理）；repo 侧全程 best-effort 未命中 0/0。
func (s *PolicyEvaluationLogService) ResolvePermissionPolicyByRoute(ctx context.Context, req *permissionV1.ResolvePermissionPolicyByRouteRequest) (*permissionV1.ResolvePermissionPolicyByRouteResponse, error) {
	if req == nil {
		return nil, permissionV1.ErrorBadRequest("invalid parameter")
	}
	pid, pol := s.policyEvaluationLogRepo.ResolvePermissionPolicyByRoute(ctx, req.GetRoleCode(), req.GetPath(), req.GetMethod())
	return &permissionV1.ResolvePermissionPolicyByRouteResponse{
		PermissionId: pid,
		PolicyId:     pol,
	}, nil
}
