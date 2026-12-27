package constants

const (
	// 成功
	SUCCESS = 0

	// 公用错误
	DATABASE_ERROR = 1001

	// 接口层错误
	INVALID_PARAM      = 2001
	UNAUTHORIZED       = 2002

	// 用户错误
	USER_NOT_FOUND     = 3001
	USER_EXISTS        = 3002
	USER_BLACK         = 3003
	EMAIL_EXISTS       = 3004
	BCRYPT_ERROR       = 3005
	PASSWORD_INCORRECT = 3006
)

var errMsg = map[int]string{
	SUCCESS: "成功",

	DATABASE_ERROR:     "数据库错误",

	INVALID_PARAM:      "请求参数错误",
	UNAUTHORIZED:       "未授权",

	USER_NOT_FOUND:     "用户不存在",
	USER_EXISTS:        "用户已存在",
	USER_BLACK:         "用户黑名单",
	EMAIL_EXISTS:       "邮箱已存在",
	BCRYPT_ERROR:       "加密错误",
	PASSWORD_INCORRECT: "密码错误",
}

func GetErrMsg(code int) string {
	if msg, ok := errMsg[code]; ok {
		return msg
	}
	return "未知错误码"
}
