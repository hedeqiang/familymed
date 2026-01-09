package handler

import (
	"github.com/hedeqiang/familymed/internal/dto/request"

	"github.com/gin-gonic/gin"
	"github.com/hedeqiang/familymed/internal/config"
	"github.com/hedeqiang/familymed/internal/service"
	"github.com/hedeqiang/familymed/pkg/response"
	"github.com/silenceper/wechat/v2"
	"github.com/silenceper/wechat/v2/cache"
	miniConfig "github.com/silenceper/wechat/v2/miniprogram/config"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	userService service.UserService
	wechat      *wechat.Wechat
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler() *AuthHandler {
	// 初始化微信SDK
	wc := wechat.NewWechat()

	return &AuthHandler{
		userService: service.NewUserService(),
		wechat:      wc,
	}
}

// Login 微信小程序登录
// @Summary 微信小程序登录
// @Description 通过微信小程序code换取OpenID并生成JWT Token
// @Tags 认证
// @Accept json
// @Produce json
// @Param req body request.UserLoginRequest true "登录请求"
// @Success 200 {object} response.Response{data=response.UserLoginResponse} "登录成功"
// @Failure 400 {object} response.Response "参数错误"
// @Failure 500 {object} response.Response "微信服务异常或服务器错误"
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req request.UserLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeInvalidParams)
		return
	}

	// 获取微信配置
	cfg := config.AppConfig.Wechat.MiniProgram
	miniCfg := &miniConfig.Config{
		AppID:     cfg.AppID,
		AppSecret: cfg.AppSecret,
		Cache:     cache.NewMemory(),
	}

	// 获取小程序实例
	mini := h.wechat.GetMiniProgram(miniCfg)

	// Code换取OpenID和SessionKey
	authResult, err := mini.GetAuth().Code2Session(req.Code)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeError, "微信登录失败: "+err.Error())
		return
	}

	// 用户登录/注册
	loginResp, err := h.userService.Login(authResult.OpenID, authResult.UnionID)
	if err != nil {
		response.ErrorWithMsg(c, response.CodeError, "登录失败: "+err.Error())
		return
	}

	response.Success(c, loginResp)
}

// GetProfile 获取用户信息
// @Summary 获取用户信息
// @Description 获取当前登录用户的详细信息
// @Tags 用户
// @Accept json
// @Produce json
// @Security Bearer
// @Success 200 {object} response.Response{data=entity.User} "成功"
// @Failure 401 {object} response.Response "未授权"
// @Failure 404 {object} response.Response "用户不存在"
// @Router /user/profile [get]
func (h *AuthHandler) GetProfile(c *gin.Context) {
	// 从上下文获取用户ID (由JWT中间件设置)
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "未登录")
		return
	}

	user, err := h.userService.GetUserProfile(userID.(uint))
	if err != nil {
		response.Error(c, response.CodeUserNotFound)
		return
	}

	response.Success(c, user)
}

// UpdateProfile 更新用户信息
// @Summary 更新用户信息
// @Description 更新当前用户的昵称、头像、性别、手机号等信息
// @Tags 用户
// @Accept json
// @Produce json
// @Security Bearer
// @Param req body request.UserProfileRequest true "用户信息"
// @Success 200 {object} response.Response{data=entity.User} "更新成功"
// @Failure 400 {object} response.Response "参数错误"
// @Failure 401 {object} response.Response "未授权"
// @Router /user/profile [put]
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "未登录")
		return
	}

	var req request.UserProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, response.CodeInvalidParams)
		return
	}

	if err := h.userService.UpdateUserProfile(userID.(uint), &req); err != nil {
		response.ErrorWithMsg(c, response.CodeError, "更新失败: "+err.Error())
		return
	}

	response.Success(c, nil)
}
