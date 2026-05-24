package main

import (
	"log"

	"blogflow/internal/app"
)

// main 主函数，初始化并启动应用程序
func main() {
	application, err := app.New()
	if err != nil {
		log.Fatalf("failed to initialize app: %v", err)
	}

	if err := application.Run(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
