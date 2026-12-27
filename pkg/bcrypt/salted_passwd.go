package bcrypt

import (
	"golang.org/x/crypto/bcrypt"
)

// 生成带盐的密码
// @param password 密码
// @return 带盐的密码, 错误
func GenerateSaltedPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

// 比较带盐的密码
// @param password 密码
// @param hashedPassword 带盐的密码
// @return 是否匹配, 错误
func CompareSaltedPassword(password string, hashedPassword string) (bool, error) {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil, err
}
