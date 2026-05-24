package main

import (
	"context"
	"fmt"
	"log"

	"blogflow/internal/seed"
	"blogflow/pkg/config"
	"blogflow/pkg/database"
)

func main() {
	cfg, err := config.Load("configs/config.yaml")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := database.NewMySQL(cfg.MySQL)
	if err != nil {
		log.Fatalf("connect mysql: %v", err)
	}

	summary, err := seed.ApplyCommunityContent(context.Background(), db)
	if err != nil {
		log.Fatalf("seed community content: %v", err)
	}

	fmt.Printf("seeded community content: %d categories, %d posts\n", summary.Categories, summary.Posts)
}
