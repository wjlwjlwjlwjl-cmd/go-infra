package client

// 负责处理微服务调用接口

const UrlTemplate = "http://%s:%d"

const (
	// file_service
	PresignedUpload   string = UrlTemplate + "/upload?name=%s&suffix=%s&expires=%d"
	PresignedDownload string = UrlTemplate + "/download?file_id=%s&expires=%d"
)
