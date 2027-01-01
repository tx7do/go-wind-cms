package service

import (
	"context"
	"io"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/require"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/go-utils/trans"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"

	authenticationV1 "go-wind-cms/api/gen/go/authentication/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	interactionV1 "go-wind-cms/api/gen/go/interaction/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
)

func appTestLog() *log.Helper {
	return log.NewHelper(log.NewStdLogger(io.Discard))
}

type fAppSiteCli struct{ siteV1.SiteServiceClient }

type fAppNavCli struct{ siteV1.NavigationServiceClient }

func (f *fAppNavCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*siteV1.ListNavigationResponse, error) {
	return &siteV1.ListNavigationResponse{Total: 1}, nil
}
func (f *fAppNavCli) Get(_ context.Context, _ *siteV1.GetNavigationRequest, _ ...grpc.CallOption) (*siteV1.Navigation, error) {
	return &siteV1.Navigation{Id: trans.Ptr(int64(1))}, nil
}

type fAppTagCli struct{ contentV1.TagServiceClient }

func (f *fAppTagCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListTagResponse, error) {
	return &contentV1.ListTagResponse{Total: 1}, nil
}
func (f *fAppTagCli) Get(_ context.Context, _ *contentV1.GetTagRequest, _ ...grpc.CallOption) (*contentV1.Tag, error) {
	return &contentV1.Tag{Id: trans.Ptr(int64(1))}, nil
}
func (f *fAppTagCli) GetTranslation(_ context.Context, _ *contentV1.GetTagRequest, _ ...grpc.CallOption) (*contentV1.TagTranslation, error) {
	return &contentV1.TagTranslation{}, nil
}

type fAppCatCli struct{ contentV1.CategoryServiceClient }

func (f *fAppCatCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListCategoryResponse, error) {
	return &contentV1.ListCategoryResponse{Total: 1}, nil
}
func (f *fAppCatCli) Get(_ context.Context, _ *contentV1.GetCategoryRequest, _ ...grpc.CallOption) (*contentV1.Category, error) {
	return &contentV1.Category{Id: trans.Ptr(int64(1)), Status: contentV1.Category_CATEGORY_STATUS_ACTIVE.Enum()}, nil
}
func (f *fAppCatCli) GetTranslation(_ context.Context, _ *contentV1.GetCategoryRequest, _ ...grpc.CallOption) (*contentV1.CategoryTranslation, error) {
	return &contentV1.CategoryTranslation{}, nil
}

type fAppInteractionCli struct{ interactionV1.InteractionServiceClient }

func (f *fAppInteractionCli) Like(_ context.Context, _ *interactionV1.LikeRequest, _ ...grpc.CallOption) (*interactionV1.LikeResponse, error) {
	return &interactionV1.LikeResponse{Liked: true}, nil
}
func (f *fAppInteractionCli) Unlike(_ context.Context, _ *interactionV1.LikeRequest, _ ...grpc.CallOption) (*interactionV1.LikeResponse, error) {
	return &interactionV1.LikeResponse{Liked: false}, nil
}
func (f *fAppInteractionCli) Watch(_ context.Context, _ *interactionV1.WatchRequest, _ ...grpc.CallOption) (*interactionV1.WatchResponse, error) {
	return &interactionV1.WatchResponse{Watched: true}, nil
}
func (f *fAppInteractionCli) Unwatch(_ context.Context, _ *interactionV1.WatchRequest, _ ...grpc.CallOption) (*interactionV1.WatchResponse, error) {
	return &interactionV1.WatchResponse{Watched: false}, nil
}
func (f *fAppInteractionCli) GetInteractionStatus(_ context.Context, _ *interactionV1.GetInteractionStatusRequest, _ ...grpc.CallOption) (*interactionV1.GetInteractionStatusResponse, error) {
	return &interactionV1.GetInteractionStatusResponse{}, nil
}
func (f *fAppInteractionCli) ListWatchedPosts(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListPostResponse, error) {
	return &contentV1.ListPostResponse{Total: 0}, nil
}
func (f *fAppInteractionCli) GetCounts(_ context.Context, _ *interactionV1.GetCountsRequest, _ ...grpc.CallOption) (*interactionV1.GetCountsResponse, error) {
	return &interactionV1.GetCountsResponse{}, nil
}

type fAppFormSubCli struct{ contentV1.FormSubmissionServiceClient }

func (f *fAppFormSubCli) Submit(_ context.Context, _ *contentV1.SubmitFormSubmissionRequest, _ ...grpc.CallOption) (*contentV1.FormSubmission, error) {
	return &contentV1.FormSubmission{Id: trans.Ptr(int64(1))}, nil
}

type fAppAuthCli struct{ authenticationV1.AuthenticationServiceClient }

func (f *fAppAuthCli) Login(_ context.Context, _ *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return &authenticationV1.LoginResponse{AccessToken: "tok-1"}, nil
}
func (f *fAppAuthCli) Logout(_ context.Context, _ *authenticationV1.LogoutRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fAppAuthCli) RefreshToken(_ context.Context, _ *authenticationV1.LoginRequest, _ ...grpc.CallOption) (*authenticationV1.LoginResponse, error) {
	return &authenticationV1.LoginResponse{AccessToken: "tok-2"}, nil
}

func TestAppWaveD1_AllServices(t *testing.T) {
	ctx := context.Background()
	l := appTestLog()

	// SiteService (read-only app surface rejects mutations)
	siteSvc := &SiteService{log: l, siteClient: &fAppSiteCli{}}
	_, err := siteSvc.Create(ctx, &siteV1.CreateSiteRequest{})
	require.Error(t, err)
	_, err = siteSvc.Update(ctx, &siteV1.UpdateSiteRequest{})
	require.Error(t, err)
	_, err = siteSvc.Delete(ctx, &siteV1.DeleteSiteRequest{})
	require.Error(t, err)

	// NavigationService
	navSvc := &NavigationService{log: l, categoryClient: &fAppNavCli{}}
	_, err = navSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = navSvc.Get(ctx, &siteV1.GetNavigationRequest{})
	require.NoError(t, err)
	_, err = navSvc.Update(ctx, &siteV1.UpdateNavigationRequest{})
	require.Error(t, err)
	_, err = navSvc.Delete(ctx, &siteV1.DeleteNavigationRequest{})
	require.Error(t, err)

	// TagService
	tagSvc := &TagService{log: l, tagClient: &fAppTagCli{}}
	_, err = tagSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = tagSvc.Get(ctx, &contentV1.GetTagRequest{})
	require.NoError(t, err)
	_, err = tagSvc.GetTranslation(ctx, &contentV1.GetTagRequest{})
	require.NoError(t, err)
	_, err = tagSvc.Update(ctx, &contentV1.UpdateTagRequest{})
	require.Error(t, err)
	_, err = tagSvc.Delete(ctx, &contentV1.DeleteTagRequest{})
	require.Error(t, err)

	// CategoryService
	catSvc := &CategoryService{log: l, categoryClient: &fAppCatCli{}}
	_, err = catSvc.List(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = catSvc.Get(ctx, &contentV1.GetCategoryRequest{})
	require.NoError(t, err)
	_, err = catSvc.GetTranslation(ctx, &contentV1.GetCategoryRequest{})
	require.NoError(t, err)
	_, err = catSvc.Update(ctx, &contentV1.UpdateCategoryRequest{})
	require.Error(t, err)
	_, err = catSvc.Delete(ctx, &contentV1.DeleteCategoryRequest{})
	require.Error(t, err)

	// InteractionService
	iSvc := &InteractionService{log: l, interactionClient: &fAppInteractionCli{}}
	_, err = iSvc.Like(ctx, &interactionV1.LikeRequest{})
	require.NoError(t, err)
	_, err = iSvc.Unlike(ctx, &interactionV1.LikeRequest{})
	require.NoError(t, err)
	_, err = iSvc.Watch(ctx, &interactionV1.WatchRequest{})
	require.NoError(t, err)
	_, err = iSvc.Unwatch(ctx, &interactionV1.WatchRequest{})
	require.NoError(t, err)
	_, err = iSvc.GetInteractionStatus(ctx, &interactionV1.GetInteractionStatusRequest{})
	require.NoError(t, err)
	_, err = iSvc.ListWatchedPosts(ctx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = iSvc.GetCounts(ctx, &interactionV1.GetCountsRequest{})
	require.NoError(t, err)

	// FormSubmissionService
	fsSvc := &FormSubmissionService{log: l, formSubmissionClient: &fAppFormSubCli{}}
	_, err = fsSvc.Submit(ctx, &contentV1.SubmitFormSubmissionRequest{})
	require.NoError(t, err)

	// AuthenticationService (without kratos transport context, returns error cleanly or exercises guards)
	aSvc := &AuthenticationService{log: l, authenticationServiceClient: &fAppAuthCli{}}
	_, _ = aSvc.Login(ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_password})
	_, _ = aSvc.RefreshToken(ctx, &authenticationV1.LoginRequest{GrantType: authenticationV1.GrantType_refresh_token})
	_, _ = aSvc.Logout(ctx, &emptypb.Empty{})
}
