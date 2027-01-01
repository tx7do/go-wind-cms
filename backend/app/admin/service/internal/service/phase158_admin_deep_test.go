package service

import (
	"context"
	"errors"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

type fakePostDelCli158 struct {
	contentV1.PostServiceClient
}

func (fakePostDelCli158) Delete(context.Context, *contentV1.DeletePostRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakePageDelCli158 struct {
	contentV1.PageServiceClient
}

func (fakePageDelCli158) Delete(context.Context, *contentV1.DeletePageRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakeCollabDocStateCli158 struct {
	contentV1.CollabDocStateServiceClient
	err error
}

func (f fakeCollabDocStateCli158) DeleteDocStatesByPrefix(context.Context, *contentV1.DeleteCollabDocStatesByPrefixRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, f.err
}

type fakeUserGetCli158 struct {
	identityV1.UserServiceClient
	user *identityV1.User
	err  error
}

func (f fakeUserGetCli158) Get(context.Context, *identityV1.GetUserRequest, ...grpc.CallOption) (*identityV1.User, error) {
	return f.user, f.err
}

type fakeCredResetCli158 struct {
	authenticationV1.UserCredentialServiceClient
	err error
}

func (f fakeCredResetCli158) ResetCredential(context.Context, *authenticationV1.ResetCredentialRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, f.err
}

func TestAdminPostPageDelAndEditPwd_Phase158(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{}, &conf.Bootstrap{}, log.DefaultLogger)
	ctx := context.Background()

	// PostService.Delete with collabDocStateCli cleanup (both success and warn error path)
	pSvc := &PostService{
		log:               bctx.NewLoggerHelper("post/test"),
		postServiceClient: fakePostDelCli158{},
		collabDocStateCli: fakeCollabDocStateCli158{},
	}
	_, err := pSvc.Delete(ctx, &contentV1.DeletePostRequest{QueryBy: &contentV1.DeletePostRequest_Id{Id: 10}})
	require.NoError(t, err)
	pSvc.collabDocStateCli = fakeCollabDocStateCli158{err: errors.New("collab err")}
	_, err = pSvc.Delete(ctx, &contentV1.DeletePostRequest{QueryBy: &contentV1.DeletePostRequest_Id{Id: 11}})
	require.NoError(t, err)

	// PageService.Delete with collabDocStateCli cleanup (both success and warn error path)
	pgSvc := &PageService{
		log:               bctx.NewLoggerHelper("page/test"),
		pageServiceClient: fakePageDelCli158{},
		collabDocStateCli: fakeCollabDocStateCli158{},
	}
	_, err = pgSvc.Delete(ctx, &contentV1.DeletePageRequest{QueryBy: &contentV1.DeletePageRequest_Id{Id: 20}})
	require.NoError(t, err)
	pgSvc.collabDocStateCli = fakeCollabDocStateCli158{err: errors.New("collab err")}
	_, err = pgSvc.Delete(ctx, &contentV1.DeletePageRequest{QueryBy: &contentV1.DeletePageRequest_Id{Id: 21}})
	require.NoError(t, err)

	// UserService.EditUserPassword: no auth, get err, cross-tenant forbidden, reset err, happy path
	uSvc := &UserService{
		log:                         bctx.NewLoggerHelper("user/test"),
		userServiceClient:           fakeUserGetCli158{err: errors.New("get fail")},
		userCredentialServiceClient: fakeCredResetCli158{},
	}
	t5Ctx := auth.NewContext(ctx, &authenticationV1.UserTokenPayload{UserId: 1, TenantId: trans.Ptr(int64(5))})
	_, err = uSvc.EditUserPassword(ctx, &identityV1.EditUserPasswordRequest{UserId: 2, NewPassword: "pw"})
	require.Error(t, err)
	_, err = uSvc.EditUserPassword(t5Ctx, &identityV1.EditUserPasswordRequest{UserId: 2, NewPassword: "pw"})
	require.Error(t, err)

	uSvc.userServiceClient = fakeUserGetCli158{user: &identityV1.User{Id: trans.Ptr(int64(2)), Username: trans.Ptr("bob"), TenantId: trans.Ptr(int64(9))}}
	_, err = uSvc.EditUserPassword(t5Ctx, &identityV1.EditUserPasswordRequest{UserId: 2, NewPassword: "pw"})
	require.Error(t, err)

	uSvc.userServiceClient = fakeUserGetCli158{user: &identityV1.User{Id: trans.Ptr(int64(2)), Username: trans.Ptr("bob"), TenantId: trans.Ptr(int64(5))}}
	uSvc.userCredentialServiceClient = fakeCredResetCli158{err: errors.New("reset fail")}
	_, err = uSvc.EditUserPassword(t5Ctx, &identityV1.EditUserPasswordRequest{UserId: 2, NewPassword: "pw"})
	require.Error(t, err)

	uSvc.userCredentialServiceClient = fakeCredResetCli158{}
	_, err = uSvc.EditUserPassword(t5Ctx, &identityV1.EditUserPasswordRequest{UserId: 2, NewPassword: "pw"})
	require.NoError(t, err)
}
