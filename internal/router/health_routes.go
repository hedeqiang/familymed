package router

import (
	"github.com/gin-gonic/gin"
	"github.com/hedeqiang/familymed/pkg/response"
)

// RegisterHealthRoutes 注册健康检查路由
func RegisterHealthRoutes(v1 *gin.RouterGroup) {
	v1.GET("/ping", func(c *gin.Context) {
		response.Success(c, gin.H{
			"message": "pong",
		})
	})
}
