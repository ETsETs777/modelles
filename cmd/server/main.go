package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gobot/internal/api"
	"gobot/internal/config"
	"gobot/internal/database"
	"gobot/internal/logger"
	"gobot/internal/repository"
	"gobot/internal/service"
	"gobot/internal/worker"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize logger
	logger.Init()

	// Load configuration
	if err := config.Load(); err != nil {
		logger.Log.WithError(err).Warn("Failed to load config from YAML, using environment variables")
	}

	// Set Gin mode
	gin.SetMode(config.AppConfig.Server.Mode)

	// Initialize database
	if err := database.InitPostgres(); err != nil {
		logger.Log.WithError(err).Fatal("Failed to connect to PostgreSQL")
	}
	defer database.ClosePostgres()

	// Initialize Redis
	if err := database.InitRedis(); err != nil {
		logger.Log.WithError(err).Warn("Failed to connect to Redis, continuing without cache")
	} else {
		defer database.CloseRedis()
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository()
	monitorRepo := repository.NewMonitorRepository()
	checkRepo := repository.NewCheckRepository()

	// Initialize services
	authService := service.NewAuthService(userRepo)
	monitorService := service.NewMonitorService(monitorRepo, userRepo)
	checkService := service.NewCheckService(checkRepo, monitorRepo)

	// Initialize scheduler
	scheduler := worker.NewScheduler(monitorRepo, checkService)

	// Setup routes
	router := api.SetupRoutes(authService, monitorService, checkRepo)

	// Create HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", config.AppConfig.Server.Host, config.AppConfig.Server.Port),
		Handler:      router,
		ReadTimeout:  config.AppConfig.Server.ReadTimeout,
		WriteTimeout: config.AppConfig.Server.WriteTimeout,
	}

	// Start scheduler in goroutine
	go func() {
		scheduler.Start()
	}()

	// Start server in goroutine
	go func() {
		logger.Log.WithField("address", srv.Addr).Info("Starting server...")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.WithError(err).Fatal("Failed to start server")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Info("Shutting down server...")

	// Stop scheduler
	scheduler.Stop()

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.WithError(err).Fatal("Server forced to shutdown")
	}

	logger.Log.Info("Server exited")
}

