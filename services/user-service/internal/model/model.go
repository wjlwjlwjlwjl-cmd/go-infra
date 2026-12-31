package model

import "time"

// 用户实体类
type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`                              // 主键ID
	UserId       string    `gorm:"uniqueKey;not null" json:"user_id"`                 // 用户ID
	Role         int       `gorm:"type:smallint;default:0" json:"role"`               // 角色 0 普通用户 1 管理员
	Avatar       string    `gorm:"type:varchar(100)" json:"avatar"`                   // 头像（file_id）
	Nickname     string    `gorm:"index;type:varchar(100);not null" json:"nickname"`  // 昵称
	Password     string    `gorm:"type:varchar(100);not null" json:"password"`        // 密码（带盐存储）
	Email        string    `gorm:"uniqueKey;type:varchar(100);not null" json:"email"` // 邮箱
	Description  *string   `gorm:"type:varchar(255)" json:"description"`              // 个性签名
	School       *string   `gorm:"type:varchar(100)" json:"school"`                   // 学校
	Major        *string   `gorm:"type:varchar(100)" json:"major"`                    // 专业
	Status       int       `gorm:"type:smallint;default:1" json:"status"`             // 状态 0 拉黑 1 正常
	SearchVector string    `gorm:"type:tsvector" json:"search_vector"`                // 搜索向量
	CreatedAt    time.Time `json:"created_at"`                                        // 创建时间
	UpdatedAt    time.Time `json:"updated_at"`                                        // 更新时间
}
