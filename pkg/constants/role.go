package constants

type Role int8

const (
	USER    Role = 0 // 普通用户
	ADMIN   Role = 1 // 管理员
	UNKNOWN Role = 2 // 未知
)

func (r Role) String() string {
	switch r {
	case USER:
		return "user"
	case ADMIN:
		return "admin"
	default:
		return "unknown"
	}
}
