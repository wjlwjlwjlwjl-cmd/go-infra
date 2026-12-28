package random

import (
	"crypto/rand"
	"encoding/hex"
)

// GetRandomCode 生成 6 位随机验证码
func GetRandomCode() (string, error) {
	b := make([]byte, 3)
	n, err := rand.Read(b)
	if err != nil || n != 3 {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// GetRandomId12 生成 12 位随机 id
func GetRandomId12() (string, error) {
	b := make([]byte, 6) // 6 byte = 48 bit → 12 个 hex 字符
	n, err := rand.Read(b)
	if err != nil || n != 6 {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// GetRandomId16 生成 16 位随机 id
func GetRandomId16() (string, error) {
	b := make([]byte, 8)
	n, err := rand.Read(b)
	if err != nil || n != 8 {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
