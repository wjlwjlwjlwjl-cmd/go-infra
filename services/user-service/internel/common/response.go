package user

// 统一响应结果
type Response struct {
	Code int `json:"code"`
	Data any `json:"data"`
}
