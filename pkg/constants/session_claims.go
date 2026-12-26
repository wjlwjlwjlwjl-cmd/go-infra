package constants

import (
	"github.com/golang-jwt/jwt/v5"
)

// header payload(claims 就在这里，载荷部分) signature
type SessionClaims struct {
	Role   Role  `json:"role"`    // 用户角色，主要是为了适配 B、C 端
	UserId string `json:"user_id"` // 用户 id
	jwt.RegisteredClaims
}
