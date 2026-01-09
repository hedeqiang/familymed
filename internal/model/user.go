package model

import (
	"time"
)

// User 用户模型
type User struct {
	ID          uint       `gorm:"primarykey" json:"id"`
	OpenID      string     `gorm:"column:openid;type:varchar(64);not null;unique;index" json:"openid"`
	UnionID     string     `gorm:"column:union_id;type:varchar(64)" json:"union_id,omitempty"`
	Nickname    string     `gorm:"column:nickname;type:varchar(64)" json:"nickname,omitempty"`
	Avatar      string     `gorm:"column:avatar;type:varchar(255)" json:"avatar,omitempty"`
	Phone       string     `gorm:"column:phone;type:varchar(20);index" json:"phone,omitempty"`
	Gender      int8       `gorm:"column:gender;type:tinyint;default:0" json:"gender"` // 0:未知 1:男 2:女
	Status      int8       `gorm:"column:status;type:tinyint;default:1" json:"status"` // 1:正常 0:禁用
	VipLevel    int8       `gorm:"column:vip_level;type:tinyint;default:0" json:"vip_level"`
	VipExpireAt *time.Time `gorm:"column:vip_expire_at" json:"vip_expire_at,omitempty"`
	CreatedAt   time.Time  `gorm:"column:created_at" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at" json:"updated_at"`
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}

// UserLoginRequest 登录请求
type UserLoginRequest struct {
	Code string `json:"code" binding:"required"` // 微信登录code
}

// UserLoginResponse 登录响应
type UserLoginResponse struct {
	Token    string `json:"token"`
	UserInfo *User  `json:"user_info"`
}

// UserProfileRequest 更新用户信息请求
type UserProfileRequest struct {
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Gender   int8   `json:"gender"`
	Phone    string `json:"phone"`
}
