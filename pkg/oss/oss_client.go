package oss

import (
	"context"
	"errors"
	"time"

	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss"
	"github.com/aliyun/alibabacloud-oss-go-sdk-v2/oss/credentials"
)

/*
上传预签名使用：
curl -X PUT -T /home/diinkikot/Git/go-infra/pkg/oss/test.txt "presigned_url"
下载预签名使用：
curl -SO /home/diinkikot/Git/go-infra/pkg/oss/test.txt "presigned_url"
*/

type OSSClient struct {
	BucketName string
	Client     *oss.Client
}

// 初始化OSSClient
// @param region_id 地域ID
// @param bucket_name 桶名
func (o *OSSClient) InitClient(
	region_id string,
	bucket_name string,
) error {
	if bucket_name == "" {
		return errors.New("bucket_name is required")
	}
	o.BucketName = bucket_name

	// 会从环境变量中获取AccessKeyId和AccessKeySecret
	cfg := oss.LoadDefaultConfig().
		WithCredentialsProvider(credentials.NewEnvironmentVariableCredentialsProvider()).
		WithRegion(region_id) // 填写Bucket所在地域
	o.Client = oss.NewClient(cfg)
	if o.Client == nil {
		return errors.New("oss client init fail")
	}
	return nil
}

// 生成预签名上传URL
// @param key 文件key（file_id）
// @param expires 过期时间(分钟)
// @return url 预签名上传URL
// @return error 错误信息
func (o *OSSClient) PresignedUpload(
	ctx context.Context,
	key string,
	expires int64,
) (url string, err error) {
	presigned_url, err := o.Client.Presign(ctx, &oss.PutObjectRequest{
		Key:    &key,
		Bucket: &o.BucketName,
	}, oss.PresignExpires(time.Duration(expires)*time.Minute))

	url = presigned_url.URL
	return url, err
}

// 生成预签名下载URL
// @param key 文件key
// @param expires 过期时间(分钟)
// @return url 预签名下载URL
// @return error 错误信息
func (o *OSSClient) PresignedDownload(
	ctx context.Context,
	key string,
	expires int64,
) (string, error) {
	presigned_url, err := o.Client.Presign(ctx, &oss.GetObjectRequest{
		Bucket: &o.BucketName,
		Key:    &key,
	}, oss.PresignExpires(time.Duration(expires)*time.Minute))
	return presigned_url.URL, err
}
