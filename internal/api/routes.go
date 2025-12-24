package api

import (
	"gobot/internal/api/handlers"
	"gobot/internal/middleware"
	"gobot/internal/repository"
	"gobot/internal/service"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(
	authService *service.AuthService,
	monitorService *service.MonitorService,
	checkRepo *repository.CheckRepository,
) *gin.Engine {
	router := gin.Default()

	// Middleware
	router.Use(middleware.CORSMiddleware())

	// Auth handlers
	authHandler := handlers.NewAuthHandler(authService)

	// Monitor handlers
	monitorHandler := handlers.NewMonitorHandler(monitorService)

	// Check handlers
	checkHandler := handlers.NewCheckHandler(checkRepo, monitorService)

	// Public routes
	api := router.Group("/api/v1")
	{
		api.POST("/register", authHandler.Register)
		api.POST("/login", authHandler.Login)
	}

	// Protected routes
	protected := api.Group("")
	protected.Use(middleware.AuthMiddleware())
	{
		// Monitors
		protected.POST("/monitors", monitorHandler.Create)
		protected.GET("/monitors", monitorHandler.List)
		protected.GET("/monitors/:id", monitorHandler.Get)
		protected.PUT("/monitors/:id", monitorHandler.Update)
		protected.DELETE("/monitors/:id", monitorHandler.Delete)

		// Checks
		protected.GET("/monitors/:id/checks", checkHandler.GetHistory)
		protected.GET("/monitors/:id/stats", checkHandler.GetStats)
	}

	return router
}

