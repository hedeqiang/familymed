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
