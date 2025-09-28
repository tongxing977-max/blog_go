package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"star_blog/api"
	"star_blog/config"
	"star_blog/services"
	"star_blog/utils"
	"syscall"
	"time"

	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()

	logger, err := utils.InitLogger(cfg)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	db, err := utils.InitDatabase(cfg)
	if err != nil {
		logger.Fatal("Failed to initialize database", zap.Error(err))
	}

	rdb, err := utils.InitRedis(cfg)
	if err != nil {
		logger.Fatal("Failed to initialize Redis", zap.Error(err))
	}

	cacheService := services.NewCacheService(rdb, logger, cfg)
	queueService := services.NewQueueService(cfg, logger)

	go func() {
		logger.Info("Starting Asynq worker...")
		if err := queueService.Start(); err != nil {
			logger.Error("Failed to start Asynq server", zap.Error(err))
		}
	}()

	router := api.SetupRoutes(db, rdb, cfg, logger)

	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler: router,
	}

	go func() {
		logger.Info("Starting HTTP server",
			zap.String("host", cfg.Server.Host),
			zap.String("port", cfg.Server.Port))

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	queueService.Stop()
	logger.Info("Server exited")

	_ = cacheService
}