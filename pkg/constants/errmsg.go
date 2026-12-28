package constants

const (
	// 成功
	SUCCESS = 0

	// 服务器内部错误
	INTERNAL_SERVER_ERROR = 1001

	// 接口层错误
	INVALID_PARAM = 2001
	UNAUTHORIZED  = 2002

	// 用户错误
	USER_NOT_FOUND            = 3001
	USER_EXISTS               = 3002
	USER_BLACK                = 3003
	EMAIL_EXISTS              = 3004
	PASSWORD_INCORRECT        = 3006
	INVALID_VERIFICATION_CODE = 3007
)

var errMsg = map[int]string{
	SUCCESS: "成功",

	INTERNAL_SERVER_ERROR: "服务器内部错误",

	INVALID_PARAM: "请求参数错误",
	UNAUTHORIZED:  "未授权",

	USER_NOT_FOUND:            "用户不存在",
	USER_EXISTS:               "用户已存在",
	USER_BLACK:                "用户黑名单",
	EMAIL_EXISTS:              "邮箱已存在",
	PASSWORD_INCORRECT:        "密码错误",
	INVALID_VERIFICATION_CODE: "验证码错误",
}

func GetErrMsg(code int) string {
	if msg, ok := errMsg[code]; ok {
		return msg
	}
	return "未知错误码"
}
