package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/khabar-dabar/mill-api/internal/config"
	"github.com/khabar-dabar/mill-api/internal/middleware"
	"github.com/khabar-dabar/mill-api/internal/repository"
	"github.com/khabar-dabar/mill-api/internal/service"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func SetupRoutes(router *gin.Engine, db *gorm.DB, cfg *config.Config, logger *zap.Logger) {
	// Initialize repositories
	userRepo := repository.NewUserRepository(db)

	// Initialize services
	authService := service.NewAuthService(userRepo, cfg, logger)

	// Initialize handlers
	authHandler := NewAuthHandler(authService, logger)
	healthHandler := NewHealthHandler(db)

	// Initialize rate limiters
	authRateLimiter := middleware.NewAuthRateLimiter()      // 5 req/15min
	apiRateLimiter := middleware.NewAPIRateLimiter()        // 100 req/min

	// Apply global middleware
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.ErrorMiddleware(logger))
	router.Use(middleware.RequestIDMiddleware())
	router.Use(middleware.SecurityHeadersMiddleware())

	// Public routes
	router.GET("/health", healthHandler.Health)

	// Auth routes (public, with rate limiting)
	auth := router.Group("/api/v1/auth")
	auth.Use(middleware.RateLimitMiddleware(authRateLimiter))
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.Refresh)
		auth.POST("/logout", authHandler.Logout)
	}

	// Protected routes (require authentication)
	protected := router.Group("/api/v1")
	protected.Use(middleware.AuthMiddleware(cfg, logger))
	{
		// User routes (admin only)
		users := protected.Group("/users")
		users.Use(middleware.AdminMiddleware())
		{
			// TODO: Add user management endpoints
			// users.GET("", userHandler.GetAll)
			// users.GET("/:id", userHandler.GetByID)
			// users.PUT("/:id", userHandler.Update)
			// users.DELETE("/:id", userHandler.Deactivate)
		}

		// Lunch routes
		lunch := protected.Group("/lunch")
		{
			// TODO: Add lunch endpoints
			// lunch.GET("/today", lunchHandler.GetToday)
			// lunch.GET("/month", lunchHandler.GetMonth)
			// lunch.POST("/:id/cancel", lunchHandler.Cancel)
		}

		// Admin routes
		admin := protected.Group("/admin")
		admin.Use(middleware.AdminMiddleware())
		{
			// TODO: Add admin endpoints
			// admin.POST("/lunch-automation/create", adminHandler.CreateDailyLunches)
			// admin.POST("/pricing", adminHandler.CreatePricing)
			// admin.POST("/payments/calculate", adminHandler.CalculatePayments)
		}
	}

	// System/Scheduler routes (admin token or JWT)
	system := router.Group("/api/v1/admin")
	system.Use(middleware.AdminOrSystemMiddleware(cfg, logger))
	{
		// TODO: Add system endpoints
		// system.POST("/lunch-automation/create", adminHandler.CreateDailyLunches)
		// system.POST("/payments/calculate", adminHandler.CalculatePayments)
	}
}
