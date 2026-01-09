package app

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/hedeqiang/familymed/internal/config"
	"github.com/hedeqiang/familymed/internal/router"
	"github.com/hedeqiang/familymed/internal/scheduler"
	"github.com/hedeqiang/familymed/pkg/database"
)

// Application 应用实例
type Application struct {
	Config    *config.Config
	Router    *gin.Engine
	Scheduler *scheduler.Scheduler
}

// New 创建应用实例
func New() (*Application, error) {
	// 加载配置
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// 初始化数据库
	if err := initDatabase(cfg); err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 初始化路由
	r := router.Setup()

	// 初始化调度器
	taskScheduler := initScheduler()

	return &Application{
		Config:    cfg,
		Router:    r,
		Scheduler: taskScheduler,
	}, nil
}

// Run 启动应用
func (app *Application) Run() error {
	// 启动调度器
	app.Scheduler.Start()

	// 启动HTTP服务器(在goroutine中)
	addr := fmt.Sprintf(":%d", app.Config.Server.Port)
	log.Printf("Server starting on %s", addr)

	go func() {
		if err := app.Router.Run(addr); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	return nil
}

// Shutdown 优雅关闭
func (app *Application) Shutdown() error {
	log.Println("Shutting down application...")

	// 停止调度器
	if app.Scheduler != nil {
		app.Scheduler.Stop()
	}

	// 关闭数据库连接
	database.Close()
	database.CloseRedis()

	log.Println("Application shutdown complete")
	return nil
}

// initDatabase 初始化数据库
func initDatabase(cfg *config.Config) error {
	// 初始化MySQL
	if _, err := database.InitMySQL(&cfg.Database.MySQL); err != nil {
		return fmt.Errorf("failed to initialize MySQL: %w", err)
	}

	// 初始化Redis
	if _, err := database.InitRedis(&cfg.Database.Redis); err != nil {
		return fmt.Errorf("failed to initialize Redis: %w", err)
	}

	return nil
}

// initScheduler 初始化调度器
func initScheduler() *scheduler.Scheduler {
	s := scheduler.NewScheduler()

	// 添加药品过期检查任务
	expiryJob := scheduler.NewMedicineExpiryJob()
	if err := s.AddJob(expiryJob.GetName(), expiryJob.GetSpec(), expiryJob.Run); err != nil {
		log.Printf("Failed to add medicine expiry job: %v", err)
	}

	return s
}
