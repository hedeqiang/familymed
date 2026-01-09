package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/hedeqiang/familymed/internal/config"
	"github.com/hedeqiang/familymed/internal/handler"
	"github.com/hedeqiang/familymed/internal/middleware"
	"github.com/hedeqiang/familymed/internal/scheduler"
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

	// 初始化并启动定时任务
	taskScheduler := initScheduler()
	taskScheduler.Start()
	defer taskScheduler.Stop()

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

	// 启动HTTP服务器(使用goroutine)
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)

	go func() {
		if err := r.Run(addr); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 优雅退出
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
}

// registerRoutes 注册路由
func registerRoutes(r *gin.Engine) {
	// 初始化Handler
	authHandler := handler.NewAuthHandler()
	medicineHandler := handler.NewMedicineHandler()
	locationHandler := handler.NewLocationHandler()

	// API版本分组
	v1 := r.Group("/api/v1")
	{
		// 健康检查
		v1.GET("/ping", func(c *gin.Context) {
			response.Success(c, gin.H{
				"message": "pong",
			})
		})

		// 认证相关路由 (无需认证)
		auth := v1.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
		}

		// 用户相关路由 (需要JWT认证)
		user := v1.Group("/user")
		user.Use(middleware.JWTAuth())
		{
			user.GET("/profile", authHandler.GetProfile)
			user.PUT("/profile", authHandler.UpdateProfile)
		}

		// 药品相关路由 (需要JWT认证)
		medicines := v1.Group("/medicines")
		medicines.Use(middleware.JWTAuth())
		{
			// OCR识别药品
			medicines.POST("/recognize", medicineHandler.RecognizeMedicine)
			// 搜索药品基础库
			medicines.GET("/search", medicineHandler.SearchMedicine)
			// 根据条形码查询
			medicines.GET("/barcode", medicineHandler.GetMedicineByBarcode)
		}

		// 家庭相关路由 (需要JWT认证)
		family := v1.Group("/family")
		family.Use(middleware.JWTAuth())
		{
			family.POST("", func(c *gin.Context) {
				response.Success(c, gin.H{
					"message": "Create family - to be implemented",
				})
			})

			// 家庭药品管理
			familyMedicines := family.Group("/:family_id/medicines")
			{
				// 获取药品列表
				familyMedicines.GET("", medicineHandler.GetMedicineList)
				// 添加药品
				familyMedicines.POST("", medicineHandler.AddMedicine)
				// 获取即将过期的药品
				familyMedicines.GET("/expiring", medicineHandler.GetExpiringMedicines)
				// 获取药品详情
				familyMedicines.GET("/:medicine_id", medicineHandler.GetMedicineDetail)
				// 更新药品
				familyMedicines.PUT("/:medicine_id", medicineHandler.UpdateMedicine)
				// 删除药品
				familyMedicines.DELETE("/:medicine_id", medicineHandler.DeleteMedicine)
			}

			// 家庭位置管理
			familyLocations := family.Group("/:family_id/locations")
			{
				// 获取位置列表
				familyLocations.GET("", locationHandler.GetLocationList)
				// 获取位置树
				familyLocations.GET("/tree", locationHandler.GetLocationTree)
				// 添加位置
				familyLocations.POST("", locationHandler.CreateLocation)
				// 获取位置详情
				familyLocations.GET("/:location_id", locationHandler.GetLocationDetail)
				// 更新位置
				familyLocations.PUT("/:location_id", locationHandler.UpdateLocation)
				// 删除位置
				familyLocations.DELETE("/:location_id", locationHandler.DeleteLocation)
			}
		}
	}
}

// initScheduler 初始化定时任务
func initScheduler() *scheduler.Scheduler {
	s := scheduler.NewScheduler()

	// 添加药品过期检查任务
	expiryJob := scheduler.NewMedicineExpiryJob()
	if err := s.AddJob(expiryJob.GetName(), expiryJob.GetSpec(), expiryJob.Run); err != nil {
		log.Printf("Failed to add medicine expiry job: %v", err)
	}

	// 未来可以在这里添加更多定时任务
	// 例如:
	// - 服药提醒任务
	// - 健康报告生成任务
	// - 数据清理任务

	return s
}
