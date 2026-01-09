package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/hedeqiang/familymed/internal/config"
	"github.com/hedeqiang/familymed/internal/middleware"
	"github.com/hedeqiang/familymed/pkg/database"
	"github.com/hedeqiang/familymed/pkg/response"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 初始化MySQL
	if _, err := database.InitMySQL(&cfg.Database.MySQL); err != nil {
		log.Fatalf("Failed to initialize MySQL: %v", err)
	}
	defer database.Close()

	// 初始化Redis
	if _, err := database.InitRedis(&cfg.Database.Redis); err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}
	defer database.CloseRedis()

	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 创建路由
	r := gin.New()

	// 注册全局中间件
	r.Use(middleware.Recovery())
	r.Use(middleware.Logger())
	r.Use(middleware.CORS())

	// 注册路由
	registerRoutes(r)

	// 启动服务器
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// registerRoutes 注册路由
func registerRoutes(r *gin.Engine) {
	// API版本分组
	v1 := r.Group("/api/v1")
	{
		// 健康检查
		v1.GET("/ping", func(c *gin.Context) {
			response.Success(c, gin.H{
				"message": "pong",
			})
		})

		// 认证相关路由
		auth := v1.Group("/auth")
		{
			// TODO: 实现微信登录
			auth.POST("/login", func(c *gin.Context) {
				response.Success(c, gin.H{
					"message": "Login endpoint - to be implemented",
				})
			})
		}

		// 用户相关路由
		user := v1.Group("/user")
		{
			// TODO: 添加JWT认证中间件
			user.GET("/profile", func(c *gin.Context) {
				response.Success(c, gin.H{
					"message": "User profile - to be implemented",
				})
			})
		}

		// 药品相关路由
		medicines := v1.Group("/medicines")
		{
			medicines.POST("/recognize", func(c *gin.Context) {
				response.Success(c, gin.H{
					"message": "Medicine recognition - to be implemented",
				})
			})
		}

		// 家庭相关路由
		family := v1.Group("/family")
		{
			family.POST("", func(c *gin.Context) {
				response.Success(c, gin.H{
					"message": "Create family - to be implemented",
				})
			})
		}
	}
}
