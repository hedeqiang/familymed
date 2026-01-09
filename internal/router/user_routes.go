package router

import (
	"github.com/gin-gonic/gin"
	"github.com/hedeqiang/familymed/internal/handler"
	"github.com/hedeqiang/familymed/internal/middleware"
)

// RegisterUserRoutes 注册用户路由
func RegisterUserRoutes(v1 *gin.RouterGroup) {
	authHandler := handler.NewAuthHandler()

	user := v1.Group("/user")
	user.Use(middleware.JWTAuth())
	{
		user.GET("/profile", authHandler.GetProfile)
		user.PUT("/profile", authHandler.UpdateProfile)
	}
}
