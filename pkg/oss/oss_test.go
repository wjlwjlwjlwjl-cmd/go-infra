package oss

import (
	"testing"
)

func TestOSSClient_PresignedUpload(t *testing.T) {
	ossClient := OSSClient{}
	err := ossClient.InitClient("cn-shanghai", "go-infra-bucket")
	if err != nil {
		t.Fatalf("InitClient failed: %v", err)
	}

	// 获取预签名上传URL
	uploadUrl, err := ossClient.PresignedUpload("test.txt", 10)
	if err != nil {
		t.Fatalf("PresignedUpload failed: %v", err)
	}
	t.Logf("PresignedUpload URL: %s", uploadUrl)

	// 获取预签名下载URL
	downloadUrl, err := ossClient.PresignedDownload("test.txt", 10)
	if err != nil {
		t.Fatalf("PresignedDownload failed: %v", err)
	}
	t.Logf("PresignedDownload URL: %s", downloadUrl)
}
