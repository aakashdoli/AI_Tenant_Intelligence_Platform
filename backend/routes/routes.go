package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/tenantiq/backend/internal/handlers"
	"github.com/tenantiq/backend/middleware"
)

func Setup(
	authHandler *handlers.AuthHandler,
	chatHandler *handlers.ChatHandler,
	docHandler *handlers.DocumentHandler,
	healthHandler *handlers.HealthHandler,
	metricsHandler *handlers.MetricsHandler,
	authMiddleware *middleware.AuthMiddleware,
	rateLimiter *middleware.RateLimiter,
	requestID gin.HandlerFunc,
	logger gin.HandlerFunc,
	cors gin.HandlerFunc,
) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(requestID)
	router.Use(logger)
	router.Use(cors)
	router.Use(rateLimiter.Limit())

	// ──────────────────────────────────────────────────────────
	// Health / Readiness
	// ──────────────────────────────────────────────────────────
	router.GET("/health", healthHandler.Health)
	router.GET("/ready", healthHandler.Ready)

	// ──────────────────────────────────────────────────────────
	// API v1
	// ──────────────────────────────────────────────────────────
	v1 := router.Group("/v1")

	// Auth — public
	auth := v1.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
		auth.POST("/refresh", authHandler.RefreshToken)
	}

	// Protected routes
	protected := v1.Group("")
	protected.Use(authMiddleware.Authenticate())
	{
		// Profile
		protected.GET("/auth/me", authHandler.Me)

		// Chats
		chats := protected.Group("/chats")
		{
			chats.POST("", chatHandler.CreateChat)
			chats.GET("", chatHandler.ListChats)
			chats.GET("/:id", chatHandler.GetChat)
			chats.DELETE("/:id", chatHandler.DeleteChat)
			chats.POST("/:id/messages", chatHandler.SendMessage)
			chats.GET("/:id/messages", chatHandler.GetMessages)
		}

		// Documents
		docs := protected.Group("/documents")
		{
			docs.POST("/upload", docHandler.Upload)
			docs.GET("", docHandler.List)
			docs.GET("/:id", docHandler.GetByID)
			docs.DELETE("/:id", docHandler.Delete)
		}

		// Analytics (admin only)
		analytics := protected.Group("/analytics")
		analytics.Use(authMiddleware.RequireRole("admin", "user"))
		{
			analytics.GET("", metricsHandler.GetAnalytics)
		}
	}

	return router
}
