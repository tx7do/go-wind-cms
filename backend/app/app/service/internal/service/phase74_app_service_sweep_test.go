package service

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	conf "github.com/tx7do/kratos-bootstrap/api/gen/go/conf/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	appV1 "go-wind-cms/api/gen/go/app/service/v1"
	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	interactionV1 "go-wind-cms/api/gen/go/interaction/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	"go-wind-cms/pkg/middleware/auth"
)

type fakeAppPostCli74 struct{ contentV1.PostServiceClient }

func (f *fakeAppPostCli74) Get(context.Context, *contentV1.GetPostRequest, ...grpc.CallOption) (*contentV1.Post, error) {
	return &contentV1.Post{Id: trans.Ptr(int64(1)), Status: contentV1.Post_POST_STATUS_PUBLISHED.Enum()}, nil
}
func (f *fakeAppPostCli74) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*contentV1.ListPostResponse, error) {
	return &contentV1.ListPostResponse{Total: 1, Items: []*contentV1.Post{{Id: trans.Ptr(int64(1)), Status: contentV1.Post_POST_STATUS_PUBLISHED.Enum()}}}, nil
}

type fakeAppCMCli74 struct{ contentV1.ContentModelServiceClient }

func (f *fakeAppCMCli74) GetModelByPost(context.Context, *contentV1.GetModelByPostRequest, ...grpc.CallOption) (*contentV1.ContentModel, error) {
	return &contentV1.ContentModel{}, nil
}
func (f *fakeAppCMCli74) ResolveContentReferences(context.Context, *contentV1.ResolveContentReferencesRequest, ...grpc.CallOption) (*contentV1.ResolveContentReferencesResponse, error) {
	return &contentV1.ResolveContentReferencesResponse{}, nil
}

type fakeAppPageCli74 struct{ contentV1.PageServiceClient }

func (f *fakeAppPageCli74) Get(context.Context, *contentV1.GetPageRequest, ...grpc.CallOption) (*contentV1.Page, error) {
	return &contentV1.Page{Id: trans.Ptr(int64(2)), Status: contentV1.Page_PAGE_STATUS_PUBLISHED.Enum()}, nil
}
func (f *fakeAppPageCli74) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*contentV1.ListPageResponse, error) {
	return &contentV1.ListPageResponse{Total: 1, Items: []*contentV1.Page{{Id: trans.Ptr(int64(2)), Status: contentV1.Page_PAGE_STATUS_PUBLISHED.Enum()}}}, nil
}

type fakeAppSiteCli74 struct{ siteV1.SiteServiceClient }

func (f *fakeAppSiteCli74) List(context.Context, *paginationV1.PagingRequest, ...grpc.CallOption) (*siteV1.ListSiteResponse, error) {
	return &siteV1.ListSiteResponse{}, nil
}

type fakeAppIntCli74 struct{ interactionV1.InteractionServiceClient }

func (f *fakeAppIntCli74) RecordView(context.Context, *interactionV1.RecordViewRequest, ...grpc.CallOption) (*interactionV1.RecordViewResponse, error) {
	return &interactionV1.RecordViewResponse{}, nil
}

type fakeAppAuthCli74 struct{ authenticationV1.AuthenticationServiceClient }

func (f *fakeAppAuthCli74) GetOidcAuthorizeUrl(context.Context, *authenticationV1.GetOidcAuthorizeUrlRequest, ...grpc.CallOption) (*authenticationV1.GetOidcAuthorizeUrlResponse, error) {
	return &authenticationV1.GetOidcAuthorizeUrlResponse{}, nil
}
func (f *fakeAppAuthCli74) RegisterUser(context.Context, *authenticationV1.RegisterUserRequest, ...grpc.CallOption) (*authenticationV1.RegisterUserResponse, error) {
	return &authenticationV1.RegisterUserResponse{}, nil
}

type fakeAppUserCli74 struct{ identityV1.UserServiceClient }

func (f *fakeAppUserCli74) Get(context.Context, *identityV1.GetUserRequest, ...grpc.CallOption) (*identityV1.User, error) {
	return &identityV1.User{Id: trans.Ptr(int64(1))}, nil
}
func (f *fakeAppUserCli74) ChangePassword(context.Context, *identityV1.ChangePasswordRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fakeAppCredCli74 struct{ authenticationV1.UserCredentialServiceClient }

func (f *fakeAppCredCli74) ChangeCredential(context.Context, *authenticationV1.ChangeCredentialRequest, ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func TestAppServiceSweep_Phase74(t *testing.T) {
	bctx := bootstrap.NewContextWithParam(context.Background(), &conf.AppInfo{Name: "test"}, &conf.Bootstrap{}, log.DefaultLogger)
	ctx := auth.NewContext(context.Background(), &authenticationV1.UserTokenPayload{UserId: 1})

	// Constructors & mutation-forbidden guards
	catSvc := NewCategoryService(bctx, nil)
	_, err := catSvc.Create(ctx, &contentV1.CreateCategoryRequest{})
	require.Error(t, err)

	navSvc := NewNavigationService(bctx, nil)
	_, err = navSvc.Create(ctx, &siteV1.CreateNavigationRequest{})
	require.Error(t, err)

	tagSvc := NewTagService(bctx, nil)
	_, err = tagSvc.Create(ctx, &contentV1.CreateTagRequest{})
	require.Error(t, err)

	require.NotNil(t, NewCommentService(bctx, nil, nil, nil))
	require.NotNil(t, NewFileTransferService(bctx, nil, nil))
	require.NotNil(t, NewFormSubmissionService(bctx, nil, nil, nil))
	require.NotNil(t, NewMediaAssetService(bctx, nil, nil))
	require.NotNil(t, NewRedirectService(bctx, nil, nil))
	require.NotNil(t, NewSeoService(bctx, nil, nil))

	// PostService extras
	postSvc := NewPostService(bctx, &fakeAppPostCli74{}, &fakeAppCMCli74{}, nil)
	_, err = postSvc.GetPostContentModel(ctx, &contentV1.GetModelByPostRequest{})
	require.NoError(t, err)
	_, err = postSvc.ResolveContentReferences(ctx, &contentV1.ResolveContentReferencesRequest{})
	require.NoError(t, err)
	_, err = postSvc.GetBySlug(ctx, &appV1.GetPostBySlugRequest{Slug: "hello", Locale: "en"})
	require.NoError(t, err)

	// PageService extras
	pageSvc := NewPageService(bctx, &fakeAppPageCli74{}, nil, nil)
	_, err = pageSvc.GetBySlug(ctx, &appV1.GetPageBySlugRequest{Slug: "about", Locale: "en"})
	require.NoError(t, err)

	// SiteService
	siteSvc := NewSiteService(bctx, &fakeAppSiteCli74{})
	_, _ = siteSvc.List(ctx, &paginationV1.PagingRequest{})
	require.Equal(t, "", hostFromContext(ctx))
	_, _ = siteSvc.GetSiteByDomain(ctx, &siteV1.GetSiteByDomainRequest{})

	// InteractionService
	intSvc := NewInteractionService(bctx, &fakeAppIntCli74{}, nil)
	_, err = intSvc.RecordView(ctx, &interactionV1.RecordViewRequest{})
	require.NoError(t, err)

	// AuthenticationService
	authSvc := NewAuthenticationService(bctx, &fakeAppAuthCli74{}, nil, nil, nil, nil)
	_, err = authSvc.GetOidcAuthorizeUrl(ctx, &authenticationV1.GetOidcAuthorizeUrlRequest{})
	require.NoError(t, err)
	require.NoError(t, authSvc.verifyLoginCaptcha(ctx, "127.0.0.1", "u"))
	_ = isCredentialFailure(authenticationV1.ErrorUnauthorized("bad"))
	require.False(t, isCredentialFailure(nil))
	_, _ = authSvc.Register(ctx, &authenticationV1.RegisterUserRequest{})

	// UserProfileService
	upSvc := NewUserProfileService(bctx, &fakeAppUserCli74{}, nil, nil, nil, nil, &fakeAppCredCli74{})
	_, err = upSvc.GetUser(ctx, &emptypb.Empty{})
	require.NoError(t, err)
	_, err = upSvc.ChangePassword(ctx, &identityV1.ChangePasswordRequest{})
	require.NoError(t, err)
	_, err = upSvc.BindContact(ctx, &identityV1.BindContactRequest{})
	require.Error(t, err)
}
