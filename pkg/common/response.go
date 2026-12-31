package common

// 统一响应结果
type Response struct {
	Code   int    `json:"code"`    // 状态码
	ErrMsg string `json:"err_msg"` // 错误信息
	Data   any    `json:"data"`    // 数据
}

type PresignedUploadResponse struct {

}