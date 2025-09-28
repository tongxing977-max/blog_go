package main

import (
	"log"
	"star_blog/config"
	"star_blog/services"
	"star_blog/utils"

	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()

	logger, err := utils.InitLogger(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	queueService := services.NewQueueService(cfg, logger)

	logger.Info("Starting Asynq worker...")
	if err := queueService.Start(); err != nil {
		logger.Fatal("Failed to start Asynq worker", zap.Error(err))
	}
}