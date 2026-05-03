package middleware

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/tenantiq/backend/internal/config"
)

func NewCORS(cfg *config.Config) gin.HandlerFunc {
	allowOrigins := []string{"http://localhost:3000", "http://localhost"}

	if cfg.Server.Mode == "production" {
		// In production, restrict origins explicitly via environment variable
		// For now, allow the same defaults; extend as needed
		allowOrigins = []string{"http://localhost:3000", "http://localhost"}
	}

	return cors.New(cors.Config{
		AllowOrigins:     allowOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", "X-Request-ID"},
		ExposeHeaders:    []string{"X-Request-ID", "Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	})
}
