package middleware

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/hedeqiang/familymed/pkg/response"
)

// Recovery 全局异常捕获中间件
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Panic recovered: %v", err)
				response.InternalError(c, "服务器内部错误")
			}
		}()
		c.Next()
	}
}
