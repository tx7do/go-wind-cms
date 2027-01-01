package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/minio/minio-go/v7"

	"github.com/tx7do/go-utils/id"
	"github.com/tx7do/go-utils/trans"
	"github.com/tx7do/kratos-bootstrap/bootstrap"

	adminV1 "go-wind-cms/api/gen/go/admin/service/v1"
	identityV1 "go-wind-cms/api/gen/go/identity/service/v1"
	mediaV1 "go-wind-cms/api/gen/go/media/service/v1"
	storageV1 "go-wind-cms/api/gen/go/storage/service/v1"

	"go-wind-cms/pkg/middleware/auth"
	"go-wind-cms/pkg/netutil"
	"go-wind-cms/pkg/oss"
)

type FileTransferService struct {
	adminV1.FileTransferServiceHTTPServer

	log *log.Helper

	mc *oss.MinIOClient

	fileServiceClient       storageV1.FileServiceClient
	mediaAssetServiceClient mediaV1.MediaAssetServiceClient

	// tenantQuotaClient 存储配额闸门（STORAGE：上传入口；nil = 不启用闸门）。
	tenantQuotaClient identityV1.TenantQuotaServiceClient
}

func NewFileTransferService(
	ctx *bootstrap.Context,
	mc *oss.MinIOClient,
	fileServiceClient storageV1.FileServiceClient,
	mediaAssetServiceClient mediaV1.MediaAssetServiceClient,
	tenantQuotaClient identityV1.TenantQuotaServiceClient,
) *FileTransferService {
	return &FileTransferService{
		log:                     ctx.NewLoggerHelper("file-transfer/service/admin-service"),
		mc:                      mc,
		fileServiceClient:       fileServiceClient,
		mediaAssetServiceClient: mediaAssetServiceClient,
		tenantQuotaClient:       tenantQuotaClient,
	}
}

func joinStorageObjectKey(dir, saveFileName string) string {
	dir = strings.Trim(strings.TrimSpace(dir), "/")
	if dir == "" {
		return saveFileName
	}
	return dir + "/" + strings.TrimLeft(saveFileName, "/")
}

func sanitizeUploadDir(raw string) string {
	raw = strings.ReplaceAll(strings.TrimSpace(raw), "\\", "/")
	var parts []string
	for _, seg := range strings.Split(raw, "/") {
		seg = strings.TrimSpace(seg)
		if seg == "" || seg == "." || seg == ".." {
			continue
		}
		parts = append(parts, seg)
	}
	return strings.Join(parts, "/")
}

func parseKey(key string) (folder, filename, ext string) {
	if key == "" {
		return "", "", ""
	}

	// 统一去除前导斜杠，但保留中间路径
	key = strings.TrimPrefix(key, "/")

	// 如果以 '/' 结尾，则视为目录
	if strings.HasSuffix(key, "/") {
		f := strings.TrimSuffix(key, "/")
		return f, "", ""
	}

	// 目录部分
	dir := path.Dir(key)
	if dir == "." {
		dir = ""
	}

	base := path.Base(key)

	// 处理点文件（如 .env）：当且仅当只有一个前导点且没有其他点，视为无扩展名
	if strings.HasPrefix(base, ".") && strings.Count(base, ".") == 1 {
		return dir, base, ""
	}

	// 查找最后一个点作为扩展名分隔（点在开头不算）
	idx := strings.LastIndex(base, ".")
	if idx <= 0 {
		// 无扩展名或点在首位（已处理首位点情况）
		return dir, base, ""
	}

	name := base[:idx]
	ext = strings.ToLower(base[idx+1:])

	return dir, name, ext
}

// recordFile 记录文件元数据到数据库
func (s *FileTransferService) recordFile(
	ctx context.Context,
	tenantID, userID int64,
	sourceFileName string,
	info minio.UploadInfo,
	downloadUrl string,
) (*storageV1.File, error) {

	dir, fileName, ext := parseKey(info.Key)
	saveFileName := fileName
	if ext != "" {
		saveFileName = fileName + "." + ext
	}

	var err error
	var file *storageV1.File
	if file, err = s.fileServiceClient.Create(ctx, &storageV1.CreateFileRequest{
		Data: &storageV1.File{
			Provider:      trans.Ptr(storageV1.OSSProvider_MINIO),
			BucketName:    trans.Ptr(info.Bucket),
			SaveFileName:  trans.Ptr(saveFileName),
			FileDirectory: trans.Ptr(dir),
			FileName:      trans.Ptr(sourceFileName),
			Extension:     trans.Ptr(ext),
			FileGuid:      trans.Ptr(id.NewGUIDv7(false)),
			Size:          trans.Ptr(uint64(info.Size)),
			LinkUrl:       trans.Ptr(downloadUrl),
			CreatedBy:     trans.Ptr(userID),
			TenantId:      trans.Ptr(tenantID),
		},
	}); err != nil {
		s.log.Errorf("Failed to create file record: %v", err)
		return nil, err
	}
	return file, nil
}

// directUploadFile 直接上传文件
func (s *FileTransferService) directUploadFile(ctx context.Context, req *storageV1.UploadFileRequest) (*storageV1.UploadFileResponse, error) {
	if req == nil || req.StorageObject == nil {
		return nil, storageV1.ErrorUploadFailed("unknown storageObject")
	}

	// 流式上传：reader 由 handler 通过 context 注入，不再从 proto 的 []byte 字段取。
	reader, objectSize := oss.UploadReaderFromContext(ctx)
	if reader == nil || objectSize <= 0 {
		return nil, storageV1.ErrorUploadFailed("unknown fileData")
	}

	if req.GetMime() == "" {
		return nil, storageV1.ErrorUploadFailed("unknown mime type")
	}

	if req.GetSourceFileName() == "" {
		return nil, storageV1.ErrorUploadFailed("unknown source file name")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// STORAGE 配额闸门：当前占用 + 本次上传 > 上限即拒绝（fail-open 在 core 侧；
	// 闸门 nil = 未启用，直接跳过）。
	if s.tenantQuotaClient != nil && operator.GetTenantId() != 0 {
		if _, err = s.tenantQuotaClient.CheckQuota(ctx, &identityV1.CheckQuotaRequest{
			TenantId:   operator.GetTenantId(),
			QuotaType:  identityV1.TenantQuota_STORAGE,
			Additional: trans.Ptr(uint64(objectSize)),
		}); err != nil {
			return nil, err
		}
	}

	// 强制由服务端按 MIME 推导目标桶、按 UUID 生成对象键，禁止调用方指定桶名
	//（如 backups 备份桶）或任意 ObjectName 覆盖他人对象。
	bucketName := oss.ContentTypeToBucketName(req.GetMime())
	safeDir := sanitizeUploadDir(req.GetStorageObject().GetFileDirectory())
	objectName := oss.EnsureObjectName(
		safeDir,
		req.GetSourceFileName(),
		req.GetMime(),
		oss.GenerateFileNameTypeUUID,
	)
	req.StorageObject.BucketName = trans.Ptr(bucketName)
	req.StorageObject.ObjectName = trans.Ptr(objectName)

	info, _, downloadUrl, err := s.mc.UploadFile(
		ctx,
		bucketName,
		objectName,
		req.GetMime(),
		reader, objectSize,
	)
	if err != nil {
		return nil, err
	}

	if _, err = s.recordFile(
		ctx,
		operator.GetTenantId(), operator.GetUserId(),
		req.GetSourceFileName(),
		info, downloadUrl); err != nil {
		// 元数据写入失败，回滚已上传的对象，避免产生孤儿文件
		if delErr := s.mc.DeleteFile(ctx, req.GetStorageObject().GetBucketName(), req.GetStorageObject().GetObjectName()); delErr != nil {
			s.log.Errorf("cleanup orphaned object after recordFile failure failed: %s", delErr.Error())
		}
		return nil, err
	}

	return &storageV1.UploadFileResponse{
		ObjectName: trans.Ptr(downloadUrl),
	}, nil
}

// presignedUploadFile 预签名上传文件
//
// 预签名直传路径已禁用：与 core 端保持一致。该路径无法在服务端可靠记录
// 文件元数据（sourceFileName/tenantId/userId/sha256 无法从 MinIO 事件通知
// 获得，且 x-amz-meta-* 客户端可伪造），会产生不入库的孤儿对象。当前业务
// 上传统一走 directUploadFile（服务端中转，已正确落库）。待有预签名直传
// 刚需时，需引入 MinIO 事件通知 + 待确认表 + 回调端点 + 定时清理的完整闭环。
func (s *FileTransferService) presignedUploadFile(ctx context.Context, req *storageV1.UploadFileRequest) (*storageV1.UploadFileResponse, error) {
	_ = req
	return nil, storageV1.ErrorUploadFailed("presigned upload is not implemented, use direct upload instead")
}

// UploadFile 上传文件
func (s *FileTransferService) UploadFile(ctx context.Context, req *storageV1.UploadFileRequest) (*storageV1.UploadFileResponse, error) {
	switch req.Source.(type) {
	case *storageV1.UploadFileRequest_File:
		return s.directUploadFile(ctx, req)

	case *storageV1.UploadFileRequest_Presign:
		return s.presignedUploadFile(ctx, req)

	default:
		// multipart 流式路径：handler 不经 proto oneof 传内容（避免整文件
		// 载入内存），reader 经 context 注入、oneof 恒空——只要上下文带了
		// reader 即按直传处理（存量 bug：自 bbc95e47 流式重构起，本路由的
		// multipart 上传恒落 default 报 unknown upload source；媒体库走
		// asset/upload 才未暴露）。
		if reader, size := oss.UploadReaderFromContext(ctx); reader != nil && size > 0 {
			return s.directUploadFile(ctx, req)
		}
		return nil, storageV1.ErrorUploadFailed("unknown upload source")
	}
}

// downloadFileFromURL 从指定的 URL 下载文件内容
func (s *FileTransferService) downloadFileFromURL(ctx context.Context, downloadUrl string) (*storageV1.DownloadFileResponse, error) {
	parsedURL, err := netutil.ValidateURL(downloadUrl)
	if err != nil {
		return nil, storageV1.ErrorDownloadFailed("%s", err.Error())
	}

	httpReq, err := http.NewRequestWithContext(ctx, "GET", parsedURL.String(), nil)
	if err != nil {
		return nil, storageV1.ErrorDownloadFailed("%s", err.Error())
	}

	client := netutil.SafeHTTPClient()
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, storageV1.ErrorDownloadFailed("%s", err.Error())
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return nil, storageV1.ErrorDownloadFailed("unexpected status: %s", resp.Status)
	}

	fileData, err := io.ReadAll(netutil.LimitReader(resp.Body))
	if err != nil {
		return nil, storageV1.ErrorDownloadFailed("%s", err.Error())
	}

	return &storageV1.DownloadFileResponse{
		Content: &storageV1.DownloadFileResponse_File{
			File: fileData,
		},
	}, nil
}

// DownloadFile 下载文件
func (s *FileTransferService) DownloadFile(ctx context.Context, req *storageV1.DownloadFileRequest) (*storageV1.DownloadFileResponse, error) {
	// 下载须凭 fileId 走归属校验：StorageObject/DownloadUrl 两个 selector
	// 无法关联到 file 元数据，对外部调用者关闭，避免越权下载与 SSRF。
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	switch req.Selector.(type) {
	case *storageV1.DownloadFileRequest_FileId:
		resp, err := s.fileServiceClient.Get(ctx, &storageV1.GetFileRequest{
			QueryBy: &storageV1.GetFileRequest_Id{Id: req.GetFileId()},
		})
		if err != nil {
			return nil, storageV1.ErrorDownloadFailed("file not found")
		}

		// 归属校验：文件 tenant 必须等于调用者 tenant，否则拒绝。
		if resp.GetTenantId() != operator.GetTenantId() {
			return nil, storageV1.ErrorDownloadFailed("forbidden: file does not belong to caller's tenant")
		}

		req.Selector = &storageV1.DownloadFileRequest_StorageObject{
			StorageObject: &storageV1.StorageObject{
				BucketName: resp.BucketName,
				ObjectName: trans.Ptr(joinStorageObjectKey(resp.GetFileDirectory(), resp.GetSaveFileName())),
			},
		}

		return s.mc.DownloadFile(ctx, req)

	case *storageV1.DownloadFileRequest_StorageObject:
		return nil, storageV1.ErrorDownloadFailed("storageObject selector is not allowed for external callers, use fileId")

	case *storageV1.DownloadFileRequest_DownloadUrl:
		return nil, storageV1.ErrorDownloadFailed("downloadUrl selector is disabled")

	default:
		return nil, storageV1.ErrorDownloadFailed("unknown download selector")
	}
}

func (s *FileTransferService) mimeTypeToBucketName(mimeType string) string {
	if mimeType == "" {
		return "files"
	}

	if strings.HasPrefix(mimeType, "image/") {
		return "images"
	}

	if strings.HasPrefix(mimeType, "video/") {
		return "videos"
	}

	if strings.HasPrefix(mimeType, "audio/") {
		return "audios"
	}

	return "files"
}

func (s *FileTransferService) mimeTypeToAssetType(mimeType string) *mediaV1.MediaAsset_AssetType {
	if mimeType == "" {
		return trans.Ptr(mediaV1.MediaAsset_ASSET_TYPE_UNSPECIFIED)
	}

	mt := strings.ToLower(strings.TrimSpace(mimeType))
	if idx := strings.Index(mt, ";"); idx >= 0 {
		mt = strings.TrimSpace(mt[:idx])
	}

	if strings.HasPrefix(mt, "image/") {
		return trans.Ptr(mediaV1.MediaAsset_ASSET_TYPE_IMAGE)
	}

	if strings.HasPrefix(mt, "video/") {
		return trans.Ptr(mediaV1.MediaAsset_ASSET_TYPE_VIDEO)
	}

	if strings.HasPrefix(mt, "audio/") {
		return trans.Ptr(mediaV1.MediaAsset_ASSET_TYPE_AUDIO)
	}

	if s.isArchiveMimeType(mt) {
		return trans.Ptr(mediaV1.MediaAsset_ASSET_TYPE_ARCHIVE)
	}

	if s.isDocumentMimeType(mt) {
		return trans.Ptr(mediaV1.MediaAsset_ASSET_TYPE_DOCUMENT)
	}

	return trans.Ptr(mediaV1.MediaAsset_ASSET_TYPE_OTHER)
}

func (s *FileTransferService) isDocumentMimeType(mimeType string) bool {
	if strings.HasPrefix(mimeType, "application/pdf") {
		return true
	}

	if strings.HasPrefix(mimeType, "application/msword") ||
		strings.HasPrefix(mimeType, "application/vnd.openxmlformats-officedocument.wordprocessingml.document") {
		return true
	}

	if strings.HasPrefix(mimeType, "application/vnd.ms-excel") ||
		strings.HasPrefix(mimeType, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet") {
		return true
	}

	if strings.HasPrefix(mimeType, "application/vnd.ms-powerpoint") ||
		strings.HasPrefix(mimeType, "application/vnd.openxmlformats-officedocument.presentationml.presentation") {
		return true
	}

	return false
}

func (s *FileTransferService) isArchiveMimeType(mimeType string) bool {
	switch mimeType {
	case "application/zip",
		"application/x-zip-compressed",
		"multipart/x-zip",
		"application/x-7z-compressed",
		"application/x-tar",
		"application/gzip",
		"application/x-gzip",
		"application/x-bzip2",
		"application/x-bzip",
		"application/x-xz",
		"application/vnd.rar",
		"application/x-rar-compressed",
		"application/java-archive",
		"application/zstd",
		"application/x-zstd":
		return true
	default:
		return false
	}
}

func (s *FileTransferService) UploadMediaAsset(ctx context.Context, req *storageV1.UploadMediaAssetRequest) (*storageV1.UploadFileResponse, error) {
	if req == nil {
		return nil, storageV1.ErrorUploadFailed("invalid request")
	}

	// 流式上传：reader 由 handler 通过 context 注入，不再从 proto 的 []byte 字段取。
	reader, objectSize := oss.UploadReaderFromContext(ctx)
	if reader == nil || objectSize <= 0 {
		return nil, storageV1.ErrorUploadFailed("unknown file")
	}

	// 获取操作人信息
	operator, err := auth.FromContext(ctx)
	if err != nil {
		return nil, err
	}

	// STORAGE 配额闸门：与 directUploadFile 同口径，防止经媒体上传接口绕过租户存储上限。
	if s.tenantQuotaClient != nil && operator.GetTenantId() != 0 {
		if _, err = s.tenantQuotaClient.CheckQuota(ctx, &identityV1.CheckQuotaRequest{
			TenantId:   operator.GetTenantId(),
			QuotaType:  identityV1.TenantQuota_STORAGE,
			Additional: trans.Ptr(uint64(objectSize)),
		}); err != nil {
			return nil, err
		}
	}

	req.TenantId = trans.Ptr(operator.GetTenantId())
	req.UserId = trans.Ptr(operator.GetUserId())

	// 流式计算 SHA-256（TeeReader：计算与上传同一次读取，不二次 IO），
	// 上传前查重——同租户内已有相同 hash 的资源直接 409 携带既有 id，
	// 前端可提示复用而非重复存储
	hasher := sha256.New()
	hashingReader := io.TeeReader(reader, hasher)

	var bucketName = s.mimeTypeToBucketName(req.GetMimeType())

	info, storagePath, downloadUrl, err := s.mc.UploadFile(
		ctx,
		bucketName,
		"",
		req.GetMimeType(),
		hashingReader, objectSize,
	)
	if err != nil {
		return nil, err
	}
	fileHash := hex.EncodeToString(hasher.Sum(nil))

	var file *storageV1.File
	if file, err = s.recordFile(
		ctx,
		operator.GetTenantId(), operator.GetUserId(),
		req.GetSourceFileName(),
		info, downloadUrl,
	); err != nil {
		// 元数据写入失败，回滚已上传的对象，避免孤儿文件
		if delErr := s.mc.DeleteFile(ctx, bucketName, info.Key); delErr != nil {
			s.log.Errorf("cleanup orphaned object after recordFile failure failed: %s", delErr.Error())
		}
		return nil, err
	}

	// 查重：同租户内相同 hash（且未删除）→ 409 携带既有资源 id
	if existing, dupErr := s.mediaAssetServiceClient.FindByHash(ctx, &mediaV1.FindMediaAssetByHashRequest{
		FileHash: &fileHash,
	}); dupErr == nil && existing.GetAsset() != nil && existing.GetAsset().GetId() != 0 {
		if delErr := s.mc.DeleteFile(ctx, bucketName, info.Key); delErr != nil {
			s.log.Errorf("cleanup duplicated upload object failed: %s", delErr.Error())
		}
		// recordFile 已落 File 行，一并回滚避免悬空
		if _, derr := s.fileServiceClient.Delete(ctx, &storageV1.DeleteFileRequest{
			QueryBy: &storageV1.DeleteFileRequest_Id{Id: file.GetId()},
		}); derr != nil {
			s.log.Errorf("cleanup duplicated file record failed: %s", derr.Error())
		}
		return nil, storageV1.ErrorUploadFailed(
			"duplicate of media asset #%d (%s)", existing.GetAsset().GetId(), existing.GetAsset().GetFilename())
	}

	_, aerr := s.mediaAssetServiceClient.Create(ctx, &mediaV1.CreateMediaAssetRequest{
		Data: &mediaV1.MediaAsset{
			FileId:           file.Id,
			FileHash:         &fileHash,
			AltText:          req.AltText,
			Title:            req.Title,
			Caption:          req.Caption,
			Url:              trans.Ptr(downloadUrl),
			StoragePath:      trans.Ptr(storagePath),
			Size:             trans.Ptr(uint64(info.Size)),
			MimeType:         req.MimeType,
			Filename:         req.SourceFileName,
			Type:             s.mimeTypeToAssetType(req.GetMimeType()),
			CreatedBy:        trans.Ptr(operator.GetUserId()),
			ProcessingStatus: trans.Ptr(mediaV1.MediaAsset_PROCESSING_STATUS_COMPLETED),
		},
	})
	if aerr != nil {
		err = aerr
		// MediaAsset 创建失败，回滚已上传的对象及其 File 元数据，避免孤儿文件/悬空记录
		if delErr := s.mc.DeleteFile(ctx, bucketName, info.Key); delErr != nil {
			s.log.Errorf("cleanup orphaned object after mediaasset failure failed: %s", delErr.Error())
		}
		if file != nil && file.Id != nil {
			if _, delErr := s.fileServiceClient.Delete(ctx, &storageV1.DeleteFileRequest{
				QueryBy: &storageV1.DeleteFileRequest_Id{Id: file.GetId()},
			}); delErr != nil {
				s.log.Errorf("cleanup orphaned file record after mediaasset failure failed: %s", delErr.Error())
			}
		}
		return nil, err
	}
	// 图片变体预生成（best-effort）：读回原图生成 thumbnail/medium/large
	// 三变体落 MinIO + media_variants 行；非图片/失败静默跳过（原图始终可用）
	if strings.HasPrefix(req.GetMimeType(), "image/") {
		go func() {
			bctx, bcancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer bcancel()
			generateImageVariantsAsync(bctx, s.mc, bucketName, storagePath, req.GetMimeType())
		}()
	}

	return &storageV1.UploadFileResponse{
		ObjectName: trans.Ptr(downloadUrl),
	}, nil
}
