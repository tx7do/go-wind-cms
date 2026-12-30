package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	sliceutil "github.com/tx7do/go-utils/sliceutil"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	adminV1 "go-wind-cms/api/gen/go/admin/service/v1"
	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"

	"go-wind-cms/pkg/middleware/auth"
)

type MediaAssetService struct {
	adminV1.MediaAssetServiceHTTPServer

	mediaAssetServiceClient mediaV1.MediaAssetServiceClient
	log                     *log.Helper
}

func NewMediaAssetService(ctx *bootstrap.Context, mediaAssetServiceClient mediaV1.MediaAssetServiceClient) *MediaAssetService {
	return &MediaAssetService{
		log:                     ctx.NewLoggerHelper("media-asset/service/admin-service"),
		mediaAssetServiceClient: mediaAssetServiceClient,
	}
}

func (s *MediaAssetService) List(ctx context.Context, req *paginationV1.PagingRequest) (*mediaV1.ListMediaAssetResponse, error) {
	return s.mediaAssetServiceClient.List(ctx, req)
}

func (s *MediaAssetService) Get(ctx context.Context, req *mediaV1.GetMediaAssetRequest) (*mediaV1.MediaAsset, error) {
	return s.mediaAssetServiceClient.Get(ctx, req)
}

// FindByHash 按内容哈希查重（透传 core）。
func (s *MediaAssetService) FindByHash(ctx context.Context, req *mediaV1.FindMediaAssetByHashRequest) (*mediaV1.FindMediaAssetByHashResponse, error) {
	return s.mediaAssetServiceClient.FindByHash(ctx, req)
}

// ListDuplicatedMediaAssets 重复资源分组（透传 core）。
func (s *MediaAssetService) ListDuplicatedMediaAssets(ctx context.Context, req *mediaV1.ListDuplicatedMediaAssetsRequest) (*mediaV1.ListDuplicatedMediaAssetsResponse, error) {
	return s.mediaAssetServiceClient.ListDuplicatedMediaAssets(ctx, req)
}

// ListMediaAssetReferences 媒体被内容引用的关系（透传 core）。
func (s *MediaAssetService) ListMediaAssetReferences(ctx context.Context, req *mediaV1.ListMediaAssetReferencesRequest) (*mediaV1.ListMediaAssetReferencesResponse, error) {
	return s.mediaAssetServiceClient.ListMediaAssetReferences(ctx, req)
}

func (s *MediaAssetService) Create(ctx context.Context, req *mediaV1.CreateMediaAssetRequest) (*mediaV1.MediaAsset, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// 存储定位/内容指纹字段只能由上传流程（FileTransferService）写入，与 Update 同规：
	// 否则登记一条指向任意桶/键的记录，经公开 content 端点即可跨租户/跨桶读任意 OSS 对象
	//（同 FileService 的 GHSA-qw8r-2qvh-r8x4 修复）。
	req.Data.Id = nil
	req.Data.StoragePath = nil
	req.Data.Url = nil
	req.Data.Size = nil
	req.Data.MimeType = nil
	req.Data.FileHash = nil
	req.Data.Width = nil
	req.Data.Height = nil
	req.Data.Duration = nil
	req.Data.FileId = nil
	req.Data.ProcessingStatus = nil
	req.Data.UpdatedBy = nil
	req.Data.CreatedBy = trans.Ptr(operator.GetUserId())

	return s.mediaAssetServiceClient.Create(ctx, req)
}

func (s *MediaAssetService) Update(ctx context.Context, req *mediaV1.UpdateMediaAssetRequest) (*mediaV1.MediaAsset, error) {
	if req == nil || req.Data == nil {
		return nil, adminV1.ErrorBadRequest("invalid parameter")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	req.Data.Id = trans.Ptr(req.GetId())

	// 禁止修改不可变的存储定位/内容指纹字段（同 Create：改指向后经公开 content
	// 端点即越权读），UpdateMask 同步黑名单过滤。
	req.Data.StoragePath = nil
	req.Data.Url = nil
	req.Data.Size = nil
	req.Data.MimeType = nil
	req.Data.FileHash = nil
	req.Data.Width = nil
	req.Data.Height = nil
	req.Data.Duration = nil
	req.Data.FileId = nil
	req.Data.ProcessingStatus = nil
	req.Data.UpdatedBy = trans.Ptr(operator.GetUserId())
	if req.UpdateMask != nil {
		req.UpdateMask.Paths = sliceutil.FilterBlacklist(req.UpdateMask.Paths, []string{
			"storage_path", "storagePath",
			"url",
			"size",
			"mime_type", "mimeType",
			"file_hash", "fileHash",
			"width",
			"height",
			"duration",
			"file_id", "fileId",
			"processing_status", "processingStatus",
		})
		req.UpdateMask.Paths = append(req.UpdateMask.Paths, "updated_by")
	}

	return s.mediaAssetServiceClient.Update(ctx, req)
}

func (s *MediaAssetService) Delete(ctx context.Context, req *mediaV1.DeleteMediaAssetRequest) (*emptypb.Empty, error) {
	return s.mediaAssetServiceClient.Delete(ctx, req)
}
