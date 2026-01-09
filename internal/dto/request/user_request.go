package request

// UserLoginRequest 登录请求
type UserLoginRequest struct {
	Code string `json:"code" binding:"required"` // 微信登录code
}

// UserProfileRequest 更新用户信息请求
type UserProfileRequest struct {
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	Gender   int8   `json:"gender"`
	Phone    string `json:"phone"`
}
