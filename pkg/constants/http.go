package constants

// header 常量
const (
	USER_ID_HEADER = "X-User-ID"
	ROLE_HEADER    = "X-Role"
)

// 文件常量
const (
	MAX_AVATAR_SIZE = 1 << 20 // 1 MB
)

// 服务常量
const (
	FILE_SERVICE_NAME = "file-service"
	USER_SERVICE_NAME = "user-service"
)

// 预签名 url 过期时间（分钟）
const (
	PRESIGNED_URL_EXPIRES = 2
)
