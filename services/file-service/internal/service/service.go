package service

import (
	"context"
	"go-infra/pkg/constants"
	"go-infra/pkg/oss"
	"go-infra/pkg/random"
	"log/slog"
)

type FileService struct {
	oss_client *oss.OSSClient
}

func (f *FileService) Init(
	region_id string,
	bucket_name string,
) error {
	f.oss_client = new(oss.OSSClient)
	return f.oss_client.InitClient(region_id, bucket_name)
}

// 这个方法生成预签名上传 URL，file_id 会返回给调用方，有调用方完成 file_id <-> name 的映射
// @param ctx context.Context
// @param name 文件名
// @param expires 过期时间(分钟)
// @return file_id 文件 ID
// @return url 预签名上传 URL
// @return code 状态码
func (f *FileService) PresignedUpload(
	ctx context.Context,
	name string,
	suffix string,
	expires int64,
) (string, string, int) {
	// 在 service 层，生成 file_id（key 可能重复）
	file_suffix, err := random.GetRandomId12()
	if err != nil {
		slog.Error("get random id12 error", "error", err)
		return "", "", constants.RANDOM_ID_ERROR
	}

	file_id := "file_" + file_suffix + "." + suffix
	url, err := f.oss_client.PresignedUpload(ctx, file_id, expires)
	if err != nil {
		slog.Error("presigned upload error", "error", err)
		return "", "", constants.OSS_ERROR
	}
	return file_id, url, constants.SUCCESS
}

// 生成预签名下载链接，file_id 有调用方提供
// @param ctx context.Context
// @param file_id 文件 ID
// @param expires 过期时间(分钟)
// @return url 预签名下载链接
// @return code 状态码
func (f *FileService) PresignedDownload(
	ctx context.Context,
	file_id string,
	expires int64,
) (string, int) {
	url, err := f.oss_client.PresignedDownload(ctx, file_id, expires)
	if err != nil {
		slog.Error("presigned download error", "error", err)
		return "", constants.OSS_ERROR
	}
	return url, constants.SUCCESS
}