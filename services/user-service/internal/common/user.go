package common

import "time"

type UserInfo struct {
	UserId      string  `json:"user_id"`
	Nickname    string  `json:"nickname"`
	Email       string  `json:"email"`
	Avatar      string  `json:"avatar"`
	Description *string `json:"description"`
	School      *string `json:"school"`
	Major       *string `json:"major"`
	Role        int     `json:"role"`
}

type UserManagerInfo struct {
	UserId      string    `json:"user_id"`
	Nickname    string    `json:"nickname"`
	Email       string    `json:"email"`
	Avatar      string    `json:"avatar"`
	Description *string   `json:"description"`
	School      *string   `json:"school"`
	Major       *string   `json:"major"`
	Role        int       `json:"role"`
	Status      int       `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UserOutline struct {
	TotalWhite int64 `json:"total_white"` // 白名单用户总人数
	TotalBlack int64 `json:"total_black"` // 黑名单用户总人数
}

type UserList struct {
	Users    []UserManagerInfo `json:"users"`
	Total    int64             `json:"total"`     // 用户总人数
	Page     int               `json:"page"`      // 当前页数
	PageSize int               `json:"page_size"` // 每页条数
}
