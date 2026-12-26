package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	appV1 "go-wind-cms/api/gen/go/app/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"

	"go-wind-cms/pkg/middleware/auth"
)

type UserProfileService struct {
	appV1.UserProfileServiceHTTPServer

	log *log.Helper

	userServiceClient     identityV1.UserServiceClient
	tenantServiceClient   identityV1.TenantServiceClient
	orgUnitServiceClient  identityV1.OrgUnitServiceClient
	positionServiceClient identityV1.PositionServiceClient

	roleServiceClient permissionV1.RoleServiceClient

	userCredentialServiceClient authenticationV1.UserCredentialServiceClient
}

func NewUserProfileService(
	ctx *bootstrap.Context,
	userServiceClient identityV1.UserServiceClient,
	tenantServiceClient identityV1.TenantServiceClient,
	orgUnitServiceClient identityV1.OrgUnitServiceClient,
	positionServiceClient identityV1.PositionServiceClient,
	roleServiceClient permissionV1.RoleServiceClient,
	userCredentialServiceClient authenticationV1.UserCredentialServiceClient,
) *UserProfileService {
	return &UserProfileService{
		log:                         ctx.NewLoggerHelper("user-profile/service/app-service"),
		userServiceClient:           userServiceClient,
		tenantServiceClient:         tenantServiceClient,
		orgUnitServiceClient:        orgUnitServiceClient,
		positionServiceClient:       positionServiceClient,
		roleServiceClient:           roleServiceClient,
		userCredentialServiceClient: userCredentialServiceClient,
	}
}

func (s *UserProfileService) GetUser(ctx context.Context, _ *emptypb.Empty) (*identityV1.User, error) {
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := s.userServiceClient.Get(ctx, &identityV1.GetUserRequest{
		QueryBy: &identityV1.GetUserRequest_Id{
			Id: operator.UserId,
		},
	})
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (s *UserProfileService) UpdateUser(ctx context.Context, req *identityV1.UpdateUserRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, appV1.ErrorBadRequest("invalid parameter")
	}
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.Id = trans.Ptr(operator.UserId)
	req.Id = operator.UserId
	req.Data.UpdatedBy = trans.Ptr(operator.UserId)

	// 自服务更新仅允许修改个人资料字段：无论是否传入 UpdateMask，一律清空
	// 租户/角色/状态/用户名/组织/密码等敏感字段，防止 C 端用户越权提权或改归属。
	req.Password = nil
	req.Data.TenantId = nil
	req.Data.Username = nil
	req.Data.Status = nil
	req.Data.RoleId = nil
	req.Data.RoleIds = nil
	req.Data.Roles = nil
	req.Data.OrgUnitId = nil
	req.Data.OrgUnitIds = nil
	req.Data.PositionId = nil
	req.Data.PositionIds = nil
	req.Data.CreatedBy = nil

	if req.UpdateMask != nil && len(req.UpdateMask.Paths) > 0 {
		allowed := map[string]struct{}{
			"nickname": {},
			"avatar":   {},
			"realname": {},
			"mobile":   {},
			"email":    {},
			"remark":   {},
			"gender":   {},
			"region":   {},
			"address":  {},
			"locale":   {},
		}
		filtered := req.UpdateMask.Paths[:0]
		for _, p := range req.UpdateMask.Paths {
			if _, ok := allowed[p]; ok {
				filtered = append(filtered, p)
			}
		}
		req.UpdateMask.Paths = filtered
	}

	return s.userServiceClient.Update(ctx, req)
}

func (s *UserProfileService) ChangePassword(ctx context.Context, req *identityV1.ChangePasswordRequest) (*emptypb.Empty, error) {
	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// NeedDecrypt:true → core 会先把 AES(base64) 密文解密成明文再做 bcrypt
	// 校验/入库,与登录/注册的密码传输口径一致(前端提交 AES 密文)。
	return s.userCredentialServiceClient.ChangeCredential(ctx, &authenticationV1.ChangeCredentialRequest{
		IdentityType:  authenticationV1.UserCredential_USERNAME,
		Identifier:    operator.GetUsername(),
		OldCredential: req.GetOldPassword(),
		NewCredential: req.GetNewPassword(),
		NeedDecrypt:   true,
	})
}

// BindContact 绑定手机号码/邮箱 — 尚未实现
func (s *UserProfileService) BindContact(_ context.Context, _ *identityV1.BindContactRequest) (*emptypb.Empty, error) {
	return nil, appV1.ErrorNotImplemented("contact binding is not implemented")
}

// VerifyContact 验证手机号码/邮箱 — 尚未实现
func (s *UserProfileService) VerifyContact(_ context.Context, _ *identityV1.VerifyContactRequest) (*emptypb.Empty, error) {
	return nil, appV1.ErrorNotImplemented("contact verification is not implemented")
}
