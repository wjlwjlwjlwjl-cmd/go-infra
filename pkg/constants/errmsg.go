package constants

const (
	// 成功
	SUCCESS = 0

	// 服务器内部错误
	INTERNAL_SERVER_ERROR = 1001

	// 网关错误
	INVALID_PARAM       = 2001
	UNAUTHORIZED        = 2002
	RESOURCE_NOT_FOUND  = 2003
	BAD_GATEWAY         = 2004
	SERVICE_UNAVAILABLE = 2005

	// 脚手架错误
	RANDOM_ID_ERROR = 3001
	OSS_ERROR       = 3002

	// 用户错误
	USER_NOT_FOUND            = 4001
	USER_EXISTS               = 4002
	USER_BLACK                = 4003
	EMAIL_EXISTS              = 4004
	PASSWORD_INCORRECT        = 4006
	INVALID_VERIFICATION_CODE = 4007
	UPLOAD_AVATAR_TOO_LARGE   = 4008
	INVALID_AVATAR_SUFFIX     = 4009
)

var errMsg = map[int]string{
	SUCCESS: "成功",

	INTERNAL_SERVER_ERROR: "服务器内部错误",

	INVALID_PARAM:       "请求参数错误",
	UNAUTHORIZED:        "未授权",
	RESOURCE_NOT_FOUND:  "资源不存在",
	BAD_GATEWAY:         "网关错误",
	SERVICE_UNAVAILABLE: "服务不可用",

	RANDOM_ID_ERROR: "随机 ID 生成错误",
	OSS_ERROR:       "OSS 错误",

	USER_NOT_FOUND:            "用户不存在",
	USER_EXISTS:               "用户已存在",
	USER_BLACK:                "用户黑名单",
	EMAIL_EXISTS:              "邮箱已存在",
	PASSWORD_INCORRECT:        "密码错误",
	INVALID_VERIFICATION_CODE: "验证码错误",
	UPLOAD_AVATAR_TOO_LARGE:   "头像上传过大（上限1MB）",
	INVALID_AVATAR_SUFFIX:     "头像文件后缀不支持",
}

func GetErrMsg(code int) string {
	if msg, ok := errMsg[code]; ok {
		return msg
	}
	return "未知错误码"
}
