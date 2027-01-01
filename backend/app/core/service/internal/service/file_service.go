package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	paginationV1 "github.com/tx7do/go-crud/api/gen/go/pagination/v1"
	"github.com/tx7do/kratos-bootstrap/bootstrap"
	"google.golang.org/protobuf/types/known/emptypb"

	"go-wind-cms/app/core/service/internal/data"

	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"

	"go-wind-cms/pkg/oss"
)

type FileService struct {
	storageV1.UnimplementedFileServiceServer

	log *log.Helper

	fileRepo *data.FileRepo
	mc       *oss.MinIOClient
}

func NewFileService(
	ctx *bootstrap.Context,
	fileRepo *data.FileRepo,
	mc *oss.MinIOClient,
) *FileService {
	return &FileService{
		log:      ctx.NewLoggerHelper("file/service/core-service"),
		fileRepo: fileRepo,
		mc:       mc,
	}
}

func (s *FileService) List(ctx context.Context, req *paginationV1.PagingRequest) (*storageV1.ListFileResponse, error) {
	return s.fileRepo.List(ctx, req)
}

func (s *FileService) Count(ctx context.Context, req *paginationV1.PagingRequest) (*storageV1.CountFileResponse, error) {
	count, err := s.fileRepo.Count(ctx, req)
	if err != nil {
		return nil, err
	}

	return &storageV1.CountFileResponse{
		Count: int64(count),
	}, nil
}

func (s *FileService) Get(ctx context.Context, req *storageV1.GetFileRequest) (*storageV1.File, error) {
	return s.fileRepo.Get(ctx, req)
}

func (s *FileService) Create(ctx context.Context, req *storageV1.CreateFileRequest) (*storageV1.File, error) {
	if req == nil || req.Data == nil {
		return nil, storageV1.ErrorBadRequest("invalid parameter")
	}

	// 存储定位字段只能由上传流程写入，与 Update 同规：否则登记一条指向任意桶/键的记录，再按 file_id 下载或删除，即可读写任意 OSS 对象。
	req.Data.Id = nil
	req.Data.Provider = nil
	req.Data.BucketName = nil
	req.Data.FileDirectory = nil
	req.Data.SaveFileName = nil
	req.Data.LinkUrl = nil
	req.Data.TenantId = nil
	return s.fileRepo.Create(ctx, req)
}

func (s *FileService) Update(ctx context.Context, req *storageV1.UpdateFileRequest) (*emptypb.Empty, error) {
	if req == nil || req.Data == nil {
		return nil, storageV1.ErrorBadRequest("invalid parameter")
	}
	// 禁止修改不可变的存储定位字段，防止"先改桶/路径再删除"导致跨桶/跨租户删除任意 OSS 对象。
	req.Data.BucketName = nil
	req.Data.FileDirectory = nil
	req.Data.SaveFileName = nil
	req.Data.Provider = nil
	req.Data.Size = nil
	req.Data.ContentHash = nil
	req.Data.TenantId = nil

	if err := s.fileRepo.Update(ctx, req); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *FileService) Delete(ctx context.Context, req *storageV1.DeleteFileRequest) (*emptypb.Empty, error) {
	if req == nil {
		return nil, storageV1.ErrorBadRequest("invalid parameter")
	}
	f, err := s.fileRepo.Get(ctx, &storageV1.GetFileRequest{
		QueryBy: &storageV1.GetFileRequest_Id{Id: req.GetId()},
	})
	if err != nil {
		return nil, err
	}

	if err = s.fileRepo.Delete(ctx, req); err != nil {
		return nil, err
	}

	// 没有存储定位的记录（经 Create 登记的纯元数据）或未配置对象存储客户端时无对象可删。
	if f.GetBucketName() != "" && s.mc != nil {
		if err = s.mc.DeleteFile(ctx,
			f.GetBucketName(),
			f.GetFileDirectory()+"/"+f.GetSaveFileName(),
		); err != nil {
			return nil, err
		}
	}

	return &emptypb.Empty{}, nil
}
