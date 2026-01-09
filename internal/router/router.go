package router

import (
	"github.com/gin-gonic/gin"
	"github.com/hedeqiang/familymed/internal/middleware"
)

// Setup 设置所有路由
func Setup() *gin.Engine {
	r := gin.New()

	// 全局中间件
	setupMiddleware(r)

	// 注册API路由
	registerAPIRoutes(r)

	return r
}

// setupMiddleware 设置全局中间件
func setupMiddleware(r *gin.Engine) {
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())
}

// registerAPIRoutes 注册API路由
func registerAPIRoutes(r *gin.Engine) {
	// API版本分组
	v1 := r.Group("/api/v1")
	{
		// 健康检查
		RegisterHealthRoutes(v1)

		// 认证路由
		RegisterAuthRoutes(v1)

		// 用户路由
		RegisterUserRoutes(v1)

		// 药品路由
		RegisterMedicineRoutes(v1)

		// 家庭路由
		RegisterFamilyRoutes(v1)
	}
}
