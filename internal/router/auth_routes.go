package router

import (
	"github.com/gin-gonic/gin"
	"github.com/hedeqiang/familymed/internal/handler"
)

// RegisterAuthRoutes 注册认证路由
func RegisterAuthRoutes(v1 *gin.RouterGroup) {
	authHandler := handler.NewAuthHandler()

	auth := v1.Group("/auth")
	{
		auth.POST("/login", authHandler.Login)
	}
}
