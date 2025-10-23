package main

import (
	"context"
	"log"

	"go-contact/internal/infrastructure/di"
	"go-contact/internal/infrastructure/http"
)

func main() {
	ctx := context.Background()

	// 1. DIコンテナの初期化
	container, err := di.NewContainer(ctx)
	if err != nil {
		log.Fatalf("Failed to initialize container: %v", err)
	}

	// 2. Ginルーターの作成
	router := http.NewGinRouter(container.ContactController)

	// 3. サーバー起動
	port := container.Config.Port
	log.Printf("🚀 Server starting on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
