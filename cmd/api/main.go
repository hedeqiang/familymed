// @title 家庭药箱管家 API
// @version 1.0
// @description 基于AI技术的智能家庭用药安全管理工具API文档
// @termsOfService https://familymed.com/terms

// @contact.name API Support
// @contact.url https://familymed.com/support
// @contact.email support@familymed.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey Bearer
// @in header
// @name Authorization
// @description JWT认证token,格式: Bearer {token}

// @externalDocs.description OpenAPI规范
// @externalDocs.url https://swagger.io/resources/open-api/
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/hedeqiang/familymed/internal/app"
)

func main() {
	// 创建应用实例
	application, err := app.New()
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}
	defer application.Shutdown()

	// 启动应用
	if err := application.Run(); err != nil {
		log.Fatalf("Failed to start application: %v", err)
	}

	// 等待退出信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
}
