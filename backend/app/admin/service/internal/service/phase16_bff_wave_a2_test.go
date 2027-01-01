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
	commentV1 "go-wind-cms/api/gen/go/comment/service/v1"
	contentV1 "go-wind-cms/api/gen/go/content/service/v1"
	internalMessageV1 "go-wind-cms/api/gen/go/internal_message/service/v1"
	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
	permissionV1 "go-wind-cms/api/gen/go/permission/service/v1"
	siteV1 "go-wind-cms/api/gen/go/site/service/v1"
	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"
)

// ─── Fake gRPC clients for Wave A2 ─────────────────────────────────

type fPostCli struct{ contentV1.PostServiceClient }

func (f *fPostCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListPostResponse, error) {
	return &contentV1.ListPostResponse{Total: 1}, nil
}
func (f *fPostCli) Get(_ context.Context, _ *contentV1.GetPostRequest, _ ...grpc.CallOption) (*contentV1.Post, error) {
	return &contentV1.Post{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPostCli) Create(_ context.Context, _ *contentV1.CreatePostRequest, _ ...grpc.CallOption) (*contentV1.Post, error) {
	return &contentV1.Post{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPostCli) Update(_ context.Context, _ *contentV1.UpdatePostRequest, _ ...grpc.CallOption) (*contentV1.Post, error) {
	return &contentV1.Post{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPostCli) Delete(_ context.Context, _ *contentV1.DeletePostRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fPostCli) TranslationExists(_ context.Context, _ *contentV1.PostTranslationExistsRequest, _ ...grpc.CallOption) (*contentV1.PostTranslationExistsResponse, error) {
	return &contentV1.PostTranslationExistsResponse{Exists: true}, nil
}
func (f *fPostCli) ListVersions(_ context.Context, _ *contentV1.ListPostVersionsRequest, _ ...grpc.CallOption) (*contentV1.ListPostVersionsResponse, error) {
	return &contentV1.ListPostVersionsResponse{}, nil
}
func (f *fPostCli) GetVersion(_ context.Context, _ *contentV1.GetPostVersionRequest, _ ...grpc.CallOption) (*contentV1.PostVersion, error) {
	return &contentV1.PostVersion{}, nil
}
func (f *fPostCli) RestoreVersion(_ context.Context, _ *contentV1.RestorePostVersionRequest, _ ...grpc.CallOption) (*contentV1.Post, error) {
	return &contentV1.Post{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPostCli) SubmitReview(_ context.Context, _ *contentV1.SubmitPostReviewRequest, _ ...grpc.CallOption) (*contentV1.Post, error) {
	return &contentV1.Post{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPostCli) ApproveReview(_ context.Context, _ *contentV1.ReviewPostRequest, _ ...grpc.CallOption) (*contentV1.Post, error) {
	return &contentV1.Post{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPostCli) RejectReview(_ context.Context, _ *contentV1.RejectPostReviewRequest, _ ...grpc.CallOption) (*contentV1.Post, error) {
	return &contentV1.Post{Id: trans.Ptr(int64(1))}, nil
}

type fPageCli struct{ contentV1.PageServiceClient }

func (f *fPageCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListPageResponse, error) {
	return &contentV1.ListPageResponse{Total: 1}, nil
}
func (f *fPageCli) Get(_ context.Context, _ *contentV1.GetPageRequest, _ ...grpc.CallOption) (*contentV1.Page, error) {
	return &contentV1.Page{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPageCli) Create(_ context.Context, _ *contentV1.CreatePageRequest, _ ...grpc.CallOption) (*contentV1.Page, error) {
	return &contentV1.Page{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPageCli) Update(_ context.Context, _ *contentV1.UpdatePageRequest, _ ...grpc.CallOption) (*contentV1.Page, error) {
	return &contentV1.Page{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPageCli) Delete(_ context.Context, _ *contentV1.DeletePageRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fPageCli) ListVersions(_ context.Context, _ *contentV1.ListPageVersionsRequest, _ ...grpc.CallOption) (*contentV1.ListPageVersionsResponse, error) {
	return &contentV1.ListPageVersionsResponse{}, nil
}
func (f *fPageCli) GetVersion(_ context.Context, _ *contentV1.GetPageVersionRequest, _ ...grpc.CallOption) (*contentV1.PageVersion, error) {
	return &contentV1.PageVersion{}, nil
}
func (f *fPageCli) RestoreVersion(_ context.Context, _ *contentV1.RestorePageVersionRequest, _ ...grpc.CallOption) (*contentV1.Page, error) {
	return &contentV1.Page{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPageCli) SubmitReview(_ context.Context, _ *contentV1.SubmitPageReviewRequest, _ ...grpc.CallOption) (*contentV1.Page, error) {
	return &contentV1.Page{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPageCli) ApproveReview(_ context.Context, _ *contentV1.ReviewPageRequest, _ ...grpc.CallOption) (*contentV1.Page, error) {
	return &contentV1.Page{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPageCli) RejectReview(_ context.Context, _ *contentV1.RejectPageReviewRequest, _ ...grpc.CallOption) (*contentV1.Page, error) {
	return &contentV1.Page{Id: trans.Ptr(int64(1))}, nil
}

type fMediaCli struct{ mediaV1.MediaAssetServiceClient }

func (f *fMediaCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*mediaV1.ListMediaAssetResponse, error) {
	return &mediaV1.ListMediaAssetResponse{Total: 1}, nil
}
func (f *fMediaCli) Get(_ context.Context, _ *mediaV1.GetMediaAssetRequest, _ ...grpc.CallOption) (*mediaV1.MediaAsset, error) {
	return &mediaV1.MediaAsset{Id: trans.Ptr(int64(1))}, nil
}
func (f *fMediaCli) Create(_ context.Context, _ *mediaV1.CreateMediaAssetRequest, _ ...grpc.CallOption) (*mediaV1.MediaAsset, error) {
	return &mediaV1.MediaAsset{Id: trans.Ptr(int64(1))}, nil
}
func (f *fMediaCli) Update(_ context.Context, _ *mediaV1.UpdateMediaAssetRequest, _ ...grpc.CallOption) (*mediaV1.MediaAsset, error) {
	return &mediaV1.MediaAsset{Id: trans.Ptr(int64(1))}, nil
}
func (f *fMediaCli) Delete(_ context.Context, _ *mediaV1.DeleteMediaAssetRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fFileCli struct{ storageV1.FileServiceClient }

func (f *fFileCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*storageV1.ListFileResponse, error) {
	return &storageV1.ListFileResponse{Total: 1}, nil
}
func (f *fFileCli) Get(_ context.Context, _ *storageV1.GetFileRequest, _ ...grpc.CallOption) (*storageV1.File, error) {
	return &storageV1.File{Id: trans.Ptr(int64(1))}, nil
}
func (f *fFileCli) Create(_ context.Context, _ *storageV1.CreateFileRequest, _ ...grpc.CallOption) (*storageV1.File, error) {
	return &storageV1.File{Id: trans.Ptr(int64(1))}, nil
}
func (f *fFileCli) Update(_ context.Context, _ *storageV1.UpdateFileRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fFileCli) Delete(_ context.Context, _ *storageV1.DeleteFileRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fMenuCli struct{ permissionV1.MenuServiceClient }

func (f *fMenuCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListMenuResponse, error) {
	return &permissionV1.ListMenuResponse{Total: 1}, nil
}
func (f *fMenuCli) Get(_ context.Context, _ *permissionV1.GetMenuRequest, _ ...grpc.CallOption) (*permissionV1.Menu, error) {
	return &permissionV1.Menu{Id: trans.Ptr(int64(1))}, nil
}
func (f *fMenuCli) Create(_ context.Context, _ *permissionV1.CreateMenuRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fMenuCli) Update(_ context.Context, _ *permissionV1.UpdateMenuRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fMenuCli) Delete(_ context.Context, _ *permissionV1.DeleteMenuRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fPermGrpCli struct{ permissionV1.PermissionGroupServiceClient }

func (f *fPermGrpCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*permissionV1.ListPermissionGroupResponse, error) {
	return &permissionV1.ListPermissionGroupResponse{Total: 1}, nil
}
func (f *fPermGrpCli) Get(_ context.Context, _ *permissionV1.GetPermissionGroupRequest, _ ...grpc.CallOption) (*permissionV1.PermissionGroup, error) {
	return &permissionV1.PermissionGroup{Id: trans.Ptr(int64(1))}, nil
}
func (f *fPermGrpCli) Create(_ context.Context, _ *permissionV1.CreatePermissionGroupRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fPermGrpCli) Update(_ context.Context, _ *permissionV1.UpdatePermissionGroupRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fPermGrpCli) Delete(_ context.Context, _ *permissionV1.DeletePermissionGroupRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fAiProvCli struct{ aiV1.AiProviderServiceClient }

func (f *fAiProvCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*aiV1.ListAiProviderResponse, error) {
	return &aiV1.ListAiProviderResponse{Total: 1}, nil
}
func (f *fAiProvCli) Get(_ context.Context, _ *aiV1.GetAiProviderRequest, _ ...grpc.CallOption) (*aiV1.AiProvider, error) {
	return &aiV1.AiProvider{Id: trans.Ptr(int64(1))}, nil
}
func (f *fAiProvCli) Update(_ context.Context, _ *aiV1.UpdateAiProviderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fAiProvCli) Delete(_ context.Context, _ *aiV1.DeleteAiProviderRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fSiteCli struct{ siteV1.SiteServiceClient }

func (f *fSiteCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*siteV1.ListSiteResponse, error) {
	return &siteV1.ListSiteResponse{Total: 1}, nil
}
func (f *fSiteCli) Get(_ context.Context, _ *siteV1.GetSiteRequest, _ ...grpc.CallOption) (*siteV1.Site, error) {
	return &siteV1.Site{Id: trans.Ptr(int64(1))}, nil
}
func (f *fSiteCli) Create(_ context.Context, _ *siteV1.CreateSiteRequest, _ ...grpc.CallOption) (*siteV1.Site, error) {
	return &siteV1.Site{Id: trans.Ptr(int64(1))}, nil
}
func (f *fSiteCli) Update(_ context.Context, _ *siteV1.UpdateSiteRequest, _ ...grpc.CallOption) (*siteV1.Site, error) {
	return &siteV1.Site{Id: trans.Ptr(int64(1))}, nil
}
func (f *fSiteCli) Delete(_ context.Context, _ *siteV1.DeleteSiteRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fSiteSetCli struct{ siteV1.SiteSettingServiceClient }

func (f *fSiteSetCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*siteV1.ListSiteSettingResponse, error) {
	return &siteV1.ListSiteSettingResponse{Total: 1}, nil
}
func (f *fSiteSetCli) Get(_ context.Context, _ *siteV1.GetSiteSettingRequest, _ ...grpc.CallOption) (*siteV1.SiteSetting, error) {
	return &siteV1.SiteSetting{Id: trans.Ptr(int64(1))}, nil
}
func (f *fSiteSetCli) Create(_ context.Context, _ *siteV1.CreateSiteSettingRequest, _ ...grpc.CallOption) (*siteV1.SiteSetting, error) {
	return &siteV1.SiteSetting{Id: trans.Ptr(int64(1))}, nil
}
func (f *fSiteSetCli) Update(_ context.Context, _ *siteV1.UpdateSiteSettingRequest, _ ...grpc.CallOption) (*siteV1.SiteSetting, error) {
	return &siteV1.SiteSetting{Id: trans.Ptr(int64(1))}, nil
}
func (f *fSiteSetCli) Delete(_ context.Context, _ *siteV1.DeleteSiteSettingRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fCatCli struct{ contentV1.CategoryServiceClient }

func (f *fCatCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListCategoryResponse, error) {
	return &contentV1.ListCategoryResponse{Total: 1}, nil
}
func (f *fCatCli) Get(_ context.Context, _ *contentV1.GetCategoryRequest, _ ...grpc.CallOption) (*contentV1.Category, error) {
	return &contentV1.Category{Id: trans.Ptr(int64(1))}, nil
}
func (f *fCatCli) Create(_ context.Context, _ *contentV1.CreateCategoryRequest, _ ...grpc.CallOption) (*contentV1.Category, error) {
	return &contentV1.Category{Id: trans.Ptr(int64(1))}, nil
}
func (f *fCatCli) Update(_ context.Context, _ *contentV1.UpdateCategoryRequest, _ ...grpc.CallOption) (*contentV1.Category, error) {
	return &contentV1.Category{Id: trans.Ptr(int64(1))}, nil
}
func (f *fCatCli) Delete(_ context.Context, _ *contentV1.DeleteCategoryRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fTagCli struct{ contentV1.TagServiceClient }

func (f *fTagCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListTagResponse, error) {
	return &contentV1.ListTagResponse{Total: 1}, nil
}
func (f *fTagCli) Get(_ context.Context, _ *contentV1.GetTagRequest, _ ...grpc.CallOption) (*contentV1.Tag, error) {
	return &contentV1.Tag{Id: trans.Ptr(int64(1))}, nil
}
func (f *fTagCli) Create(_ context.Context, _ *contentV1.CreateTagRequest, _ ...grpc.CallOption) (*contentV1.Tag, error) {
	return &contentV1.Tag{Id: trans.Ptr(int64(1))}, nil
}
func (f *fTagCli) Update(_ context.Context, _ *contentV1.UpdateTagRequest, _ ...grpc.CallOption) (*contentV1.Tag, error) {
	return &contentV1.Tag{Id: trans.Ptr(int64(1))}, nil
}
func (f *fTagCli) Delete(_ context.Context, _ *contentV1.DeleteTagRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fNavCli struct{ siteV1.NavigationServiceClient }

func (f *fNavCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*siteV1.ListNavigationResponse, error) {
	return &siteV1.ListNavigationResponse{Total: 1}, nil
}
func (f *fNavCli) Get(_ context.Context, _ *siteV1.GetNavigationRequest, _ ...grpc.CallOption) (*siteV1.Navigation, error) {
	return &siteV1.Navigation{Id: trans.Ptr(int64(1))}, nil
}
func (f *fNavCli) Create(_ context.Context, _ *siteV1.CreateNavigationRequest, _ ...grpc.CallOption) (*siteV1.Navigation, error) {
	return &siteV1.Navigation{Id: trans.Ptr(int64(1))}, nil
}
func (f *fNavCli) Update(_ context.Context, _ *siteV1.UpdateNavigationRequest, _ ...grpc.CallOption) (*siteV1.Navigation, error) {
	return &siteV1.Navigation{Id: trans.Ptr(int64(1))}, nil
}
func (f *fNavCli) Delete(_ context.Context, _ *siteV1.DeleteNavigationRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fNavItemCli struct{ siteV1.NavigationItemServiceClient }

func (f *fNavItemCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*siteV1.ListNavigationItemResponse, error) {
	return &siteV1.ListNavigationItemResponse{Total: 1}, nil
}
func (f *fNavItemCli) Get(_ context.Context, _ *siteV1.GetNavigationItemRequest, _ ...grpc.CallOption) (*siteV1.NavigationItem, error) {
	return &siteV1.NavigationItem{Id: trans.Ptr(int64(1))}, nil
}
func (f *fNavItemCli) Create(_ context.Context, _ *siteV1.CreateNavigationItemRequest, _ ...grpc.CallOption) (*siteV1.NavigationItem, error) {
	return &siteV1.NavigationItem{Id: trans.Ptr(int64(1))}, nil
}
func (f *fNavItemCli) Update(_ context.Context, _ *siteV1.UpdateNavigationItemRequest, _ ...grpc.CallOption) (*siteV1.NavigationItem, error) {
	return &siteV1.NavigationItem{Id: trans.Ptr(int64(1))}, nil
}
func (f *fNavItemCli) Delete(_ context.Context, _ *siteV1.DeleteNavigationItemRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fCommentCli struct{ commentV1.CommentServiceClient }

func (f *fCommentCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*commentV1.ListCommentResponse, error) {
	return &commentV1.ListCommentResponse{Total: 1}, nil
}
func (f *fCommentCli) Get(_ context.Context, _ *commentV1.GetCommentRequest, _ ...grpc.CallOption) (*commentV1.Comment, error) {
	return &commentV1.Comment{Id: trans.Ptr(int64(1))}, nil
}
func (f *fCommentCli) Create(_ context.Context, _ *commentV1.CreateCommentRequest, _ ...grpc.CallOption) (*commentV1.Comment, error) {
	return &commentV1.Comment{Id: trans.Ptr(int64(1))}, nil
}
func (f *fCommentCli) Update(_ context.Context, _ *commentV1.UpdateCommentRequest, _ ...grpc.CallOption) (*commentV1.Comment, error) {
	return &commentV1.Comment{Id: trans.Ptr(int64(1))}, nil
}
func (f *fCommentCli) Delete(_ context.Context, _ *commentV1.DeleteCommentRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

type fCMCli struct{ contentV1.ContentModelServiceClient }

func (f *fCMCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*contentV1.ListContentModelResponse, error) {
	return &contentV1.ListContentModelResponse{Total: 1}, nil
}
func (f *fCMCli) Get(_ context.Context, _ *contentV1.GetContentModelRequest, _ ...grpc.CallOption) (*contentV1.ContentModel, error) {
	return &contentV1.ContentModel{Id: trans.Ptr(int64(1))}, nil
}
func (f *fCMCli) Create(_ context.Context, _ *contentV1.CreateContentModelRequest, _ ...grpc.CallOption) (*contentV1.ContentModel, error) {
	return &contentV1.ContentModel{Id: trans.Ptr(int64(1))}, nil
}
func (f *fCMCli) Update(_ context.Context, _ *contentV1.UpdateContentModelRequest, _ ...grpc.CallOption) (*contentV1.ContentModel, error) {
	return &contentV1.ContentModel{Id: trans.Ptr(int64(1))}, nil
}
func (f *fCMCli) Delete(_ context.Context, _ *contentV1.DeleteContentModelRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fCMCli) ListFieldDefinitions(_ context.Context, _ *contentV1.ListFieldDefinitionsRequest, _ ...grpc.CallOption) (*contentV1.ListFieldDefinitionsResponse, error) {
	return &contentV1.ListFieldDefinitionsResponse{}, nil
}

type fMsgCatCli struct{ internalMessageV1.InternalMessageCategoryServiceClient }

func (f *fMsgCatCli) List(_ context.Context, _ *paginationV1.PagingRequest, _ ...grpc.CallOption) (*internalMessageV1.ListInternalMessageCategoryResponse, error) {
	return &internalMessageV1.ListInternalMessageCategoryResponse{Total: 1}, nil
}
func (f *fMsgCatCli) Get(_ context.Context, _ *internalMessageV1.GetInternalMessageCategoryRequest, _ ...grpc.CallOption) (*internalMessageV1.InternalMessageCategory, error) {
	return &internalMessageV1.InternalMessageCategory{Id: trans.Ptr(int64(1))}, nil
}
func (f *fMsgCatCli) Create(_ context.Context, _ *internalMessageV1.CreateInternalMessageCategoryRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fMsgCatCli) Update(_ context.Context, _ *internalMessageV1.UpdateInternalMessageCategoryRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (f *fMsgCatCli) Delete(_ context.Context, _ *internalMessageV1.DeleteInternalMessageCategoryRequest, _ ...grpc.CallOption) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

// ─── Tests ────────────────────────────────────────────────────────

func TestAdminWaveA2_AllServices(t *testing.T) {
	pCtx := platformAdminCtx(1)
	tCtx := tenantOperatorCtx(2, 7)
	l := adminTestLogger()
	mask := &fieldmaskpb.FieldMask{Paths: []string{"name"}}

	// PostService
	postSvc := &PostService{log: l, postServiceClient: &fPostCli{}}
	_, err := postSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = postSvc.Get(pCtx, &contentV1.GetPostRequest{})
	require.NoError(t, err)
	_, err = postSvc.Create(pCtx, &contentV1.CreatePostRequest{Data: &contentV1.Post{}})
	require.NoError(t, err)
	_, err = postSvc.Update(pCtx, &contentV1.UpdatePostRequest{Id: 1, Data: &contentV1.Post{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = postSvc.Delete(pCtx, &contentV1.DeletePostRequest{})
	require.NoError(t, err)
	_, err = postSvc.TranslationExists(pCtx, &contentV1.PostTranslationExistsRequest{})
	require.NoError(t, err)
	_, err = postSvc.ListVersions(pCtx, &contentV1.ListPostVersionsRequest{})
	require.NoError(t, err)
	_, err = postSvc.GetVersion(pCtx, &contentV1.GetPostVersionRequest{})
	require.NoError(t, err)
	_, err = postSvc.RestoreVersion(pCtx, &contentV1.RestorePostVersionRequest{})
	require.NoError(t, err)
	_, err = postSvc.SubmitReview(pCtx, &contentV1.SubmitPostReviewRequest{})
	require.NoError(t, err)
	_, err = postSvc.ApproveReview(pCtx, &contentV1.ReviewPostRequest{})
	require.NoError(t, err)
	_, err = postSvc.RejectReview(pCtx, &contentV1.RejectPostReviewRequest{})
	require.NoError(t, err)

	// PageService
	pageSvc := &PageService{log: l, pageServiceClient: &fPageCli{}}
	_, err = pageSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pageSvc.Get(pCtx, &contentV1.GetPageRequest{})
	require.NoError(t, err)
	_, err = pageSvc.Create(pCtx, &contentV1.CreatePageRequest{Data: &contentV1.Page{}})
	require.NoError(t, err)
	_, err = pageSvc.Update(pCtx, &contentV1.UpdatePageRequest{Id: 1, Data: &contentV1.Page{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = pageSvc.Delete(pCtx, &contentV1.DeletePageRequest{})
	require.NoError(t, err)
	_, err = pageSvc.ListVersions(pCtx, &contentV1.ListPageVersionsRequest{})
	require.NoError(t, err)
	_, err = pageSvc.GetVersion(pCtx, &contentV1.GetPageVersionRequest{})
	require.NoError(t, err)
	_, err = pageSvc.RestoreVersion(pCtx, &contentV1.RestorePageVersionRequest{})
	require.NoError(t, err)
	_, err = pageSvc.SubmitReview(pCtx, &contentV1.SubmitPageReviewRequest{})
	require.NoError(t, err)
	_, err = pageSvc.ApproveReview(pCtx, &contentV1.ReviewPageRequest{})
	require.NoError(t, err)
	_, err = pageSvc.RejectReview(pCtx, &contentV1.RejectPageReviewRequest{})
	require.NoError(t, err)

	// MediaAssetService
	mSvc := &MediaAssetService{log: l, mediaAssetServiceClient: &fMediaCli{}}
	_, err = mSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = mSvc.Get(pCtx, &mediaV1.GetMediaAssetRequest{})
	require.NoError(t, err)
	_, err = mSvc.Create(pCtx, &mediaV1.CreateMediaAssetRequest{Data: &mediaV1.MediaAsset{}})
	require.NoError(t, err)
	_, err = mSvc.Update(pCtx, &mediaV1.UpdateMediaAssetRequest{Id: 1, Data: &mediaV1.MediaAsset{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = mSvc.Delete(pCtx, &mediaV1.DeleteMediaAssetRequest{})
	require.NoError(t, err)

	// FileService
	fSvc := &FileService{log: l, fileServiceClient: &fFileCli{}}
	_, err = fSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = fSvc.Get(pCtx, &storageV1.GetFileRequest{})
	require.NoError(t, err)
	_, err = fSvc.Create(pCtx, &storageV1.CreateFileRequest{Data: &storageV1.File{}})
	require.NoError(t, err)
	_, err = fSvc.Update(pCtx, &storageV1.UpdateFileRequest{Id: 1, Data: &storageV1.File{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = fSvc.Delete(pCtx, &storageV1.DeleteFileRequest{})
	require.NoError(t, err)

	// MenuService
	menuSvc := &MenuService{log: l, menuServiceClient: &fMenuCli{}}
	_, err = menuSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = menuSvc.Get(pCtx, &permissionV1.GetMenuRequest{})
	require.NoError(t, err)
	_, err = menuSvc.Create(tCtx, &permissionV1.CreateMenuRequest{Data: &permissionV1.Menu{}})
	assertForbidden(t, "Menu.Create", err)
	_, err = menuSvc.Create(pCtx, &permissionV1.CreateMenuRequest{Data: &permissionV1.Menu{}})
	require.NoError(t, err)
	_, err = menuSvc.Update(pCtx, &permissionV1.UpdateMenuRequest{Id: 1, Data: &permissionV1.Menu{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = menuSvc.Delete(pCtx, &permissionV1.DeleteMenuRequest{})
	require.NoError(t, err)

	// PermissionGroupService
	pgSvc := &PermissionGroupService{log: l, permissionGroupServiceClient: &fPermGrpCli{}, permissionServiceClient: &fakePermClient{}}
	_, err = pgSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = pgSvc.Get(pCtx, &permissionV1.GetPermissionGroupRequest{})
	require.NoError(t, err)
	_, err = pgSvc.Create(pCtx, &permissionV1.CreatePermissionGroupRequest{Data: &permissionV1.PermissionGroup{}})
	require.NoError(t, err)
	_, err = pgSvc.Update(pCtx, &permissionV1.UpdatePermissionGroupRequest{Id: 1, Data: &permissionV1.PermissionGroup{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = pgSvc.Delete(pCtx, &permissionV1.DeletePermissionGroupRequest{})
	require.NoError(t, err)

	// AiProviderService
	apSvc := &AiProviderService{log: l, aiProviderServiceClient: &fAiProvCli{}}
	_, err = apSvc.List(pCtx, &paginationV1.PagingRequest{})
	require.NoError(t, err)
	_, err = apSvc.Get(pCtx, &aiV1.GetAiProviderRequest{})
	require.NoError(t, err)
	_, err = apSvc.Update(tCtx, &aiV1.UpdateAiProviderRequest{Data: &aiV1.AiProvider{}})
	assertForbidden(t, "AiProvider.Update", err)
	_, err = apSvc.Update(pCtx, &aiV1.UpdateAiProviderRequest{Id: 1, Data: &aiV1.AiProvider{}, UpdateMask: mask})
	require.NoError(t, err)
	_, err = apSvc.Delete(pCtx, &aiV1.DeleteAiProviderRequest{})
	require.NoError(t, err)

	// Site, SiteSetting, Category, Tag, Navigation, NavigationItem, Comment, ContentModel, MsgCat
	sSvc := &SiteService{log: l, siteServiceClient: &fSiteCli{}}
	_, _ = sSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = sSvc.Get(pCtx, &siteV1.GetSiteRequest{})
	_, _ = sSvc.Create(pCtx, &siteV1.CreateSiteRequest{Data: &siteV1.Site{}})
	_, _ = sSvc.Update(pCtx, &siteV1.UpdateSiteRequest{Id: 1, Data: &siteV1.Site{}, UpdateMask: mask})
	_, _ = sSvc.Delete(pCtx, &siteV1.DeleteSiteRequest{})

	ssSvc := &SiteSettingService{log: l, siteSettingServiceClient: &fSiteSetCli{}}
	_, _ = ssSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = ssSvc.Get(pCtx, &siteV1.GetSiteSettingRequest{})
	_, _ = ssSvc.Create(pCtx, &siteV1.CreateSiteSettingRequest{Data: &siteV1.SiteSetting{}})
	_, _ = ssSvc.Update(pCtx, &siteV1.UpdateSiteSettingRequest{Id: 1, Data: &siteV1.SiteSetting{}, UpdateMask: mask})
	_, _ = ssSvc.Delete(pCtx, &siteV1.DeleteSiteSettingRequest{})

	catSvc := &CategoryService{log: l, categoryServiceClient: &fCatCli{}}
	_, _ = catSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = catSvc.Get(pCtx, &contentV1.GetCategoryRequest{})
	_, _ = catSvc.Create(pCtx, &contentV1.CreateCategoryRequest{Data: &contentV1.Category{}})
	_, _ = catSvc.Update(pCtx, &contentV1.UpdateCategoryRequest{Id: 1, Data: &contentV1.Category{}, UpdateMask: mask})
	_, _ = catSvc.Delete(pCtx, &contentV1.DeleteCategoryRequest{})

	tagSvc := &TagService{log: l, tagServiceClient: &fTagCli{}}
	_, _ = tagSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = tagSvc.Get(pCtx, &contentV1.GetTagRequest{})
	_, _ = tagSvc.Create(pCtx, &contentV1.CreateTagRequest{Data: &contentV1.Tag{}})
	_, _ = tagSvc.Update(pCtx, &contentV1.UpdateTagRequest{Id: 1, Data: &contentV1.Tag{}, UpdateMask: mask})
	_, _ = tagSvc.Delete(pCtx, &contentV1.DeleteTagRequest{})

	navSvc := &NavigationService{log: l, navigationServiceClient: &fNavCli{}}
	_, _ = navSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = navSvc.Get(pCtx, &siteV1.GetNavigationRequest{})
	_, _ = navSvc.Create(pCtx, &siteV1.CreateNavigationRequest{Data: &siteV1.Navigation{}})
	_, _ = navSvc.Update(pCtx, &siteV1.UpdateNavigationRequest{Id: 1, Data: &siteV1.Navigation{}, UpdateMask: mask})
	_, _ = navSvc.Delete(pCtx, &siteV1.DeleteNavigationRequest{})

	niSvc := &NavigationItemService{log: l, navigationServiceClient: &fNavItemCli{}}
	_, _ = niSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = niSvc.Get(pCtx, &siteV1.GetNavigationItemRequest{})
	_, _ = niSvc.Create(pCtx, &siteV1.CreateNavigationItemRequest{Data: &siteV1.NavigationItem{}})
	_, _ = niSvc.Update(pCtx, &siteV1.UpdateNavigationItemRequest{Id: 1, Data: &siteV1.NavigationItem{}, UpdateMask: mask})
	_, _ = niSvc.Delete(pCtx, &siteV1.DeleteNavigationItemRequest{})

	cmntSvc := &CommentService{log: l, commentServiceClient: &fCommentCli{}}
	_, _ = cmntSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = cmntSvc.Get(pCtx, &commentV1.GetCommentRequest{})
	_, _ = cmntSvc.Create(pCtx, &commentV1.CreateCommentRequest{Data: &commentV1.Comment{}})
	_, _ = cmntSvc.Update(pCtx, &commentV1.UpdateCommentRequest{Id: 1, Data: &commentV1.Comment{}, UpdateMask: mask})
	_, _ = cmntSvc.Delete(pCtx, &commentV1.DeleteCommentRequest{})

	cmSvc := &ContentModelService{log: l, contentModelServiceClient: &fCMCli{}}
	_, _ = cmSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = cmSvc.Get(pCtx, &contentV1.GetContentModelRequest{})
	_, _ = cmSvc.Create(pCtx, &contentV1.CreateContentModelRequest{Data: &contentV1.ContentModel{}})
	_, _ = cmSvc.Update(pCtx, &contentV1.UpdateContentModelRequest{Id: 1, Data: &contentV1.ContentModel{}, UpdateMask: mask})
	_, _ = cmSvc.Delete(pCtx, &contentV1.DeleteContentModelRequest{})
	_, _ = cmSvc.ListFieldDefinitions(pCtx, &contentV1.ListFieldDefinitionsRequest{})

	mcSvc := &InternalMessageCategoryService{log: l, messageCategoryServiceClient: &fMsgCatCli{}}
	_, _ = mcSvc.List(pCtx, &paginationV1.PagingRequest{})
	_, _ = mcSvc.Get(pCtx, &internalMessageV1.GetInternalMessageCategoryRequest{})
	_, _ = mcSvc.Create(pCtx, &internalMessageV1.CreateInternalMessageCategoryRequest{Data: &internalMessageV1.InternalMessageCategory{}})
	_, _ = mcSvc.Update(pCtx, &internalMessageV1.UpdateInternalMessageCategoryRequest{Id: 1, Data: &internalMessageV1.InternalMessageCategory{}, UpdateMask: mask})
	_, _ = mcSvc.Delete(pCtx, &internalMessageV1.DeleteInternalMessageCategoryRequest{})
}
