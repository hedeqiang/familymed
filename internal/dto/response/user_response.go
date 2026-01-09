package response

import "github.com/hedeqiang/familymed/internal/entity"

// UserLoginResponse 登录响应
type UserLoginResponse struct {
	Token    string       `json:"token"`
	UserInfo *entity.User `json:"user_info"`
}
