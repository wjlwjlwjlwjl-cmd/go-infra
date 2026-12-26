package jwt

import (
	"github.com/golang-jwt/jwt/v5"
	"go-infra/pkg/constants"
)

const (
	SecretKey = "diinkikot"
)

var parser = jwt.NewParser(jwt.WithValidMethods([]string{"HS256"}))

// 创建 JWT Token
// @param userId 用户 ID
// @param role 用户角色
// @return string JWT Token
// @return error 错误
func NewToken(userId string, role constants.Role) (string, error) {
	claims := constants.SessionClaims{
		UserId: userId,
		Role:   role,
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(SecretKey))
}

// 从 JWT Token 中获取用户 ID
// @param token JWT Token
// @return string 用户 ID
// @return error 错误
func GetUserIdFromJWT(token string) (string, error) {
	claim := constants.SessionClaims{}
	_, err := parser.ParseWithClaims(token, &claim, func(token *jwt.Token) (interface{}, error) {
		return []byte(SecretKey), nil
	})
	if err != nil {
		return "", err
	}
	return claim.UserId, nil
}

// 从 JWT Token 中获取用户角色
// @param token JWT Token
// @return constants.Role 用户角色
// @return error 错误
func GetRoleFromJWT(token string) (constants.Role, error) {
	claim := constants.SessionClaims{}
	_, err := parser.ParseWithClaims(token, &claim, func(token *jwt.Token) (interface{}, error) {
		return []byte(SecretKey), nil
	})
	if err != nil {
		return constants.UNKNOWN, err
	}
	return claim.Role, nil
}
