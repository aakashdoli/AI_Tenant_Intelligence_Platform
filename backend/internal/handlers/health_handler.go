package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type HealthHandler struct {
	db    *gorm.DB
	redis *redis.Client
	log   *zap.Logger
}

func NewHealthHandler(db *gorm.DB, redis *redis.Client, log *zap.Logger) *HealthHandler {
	return &HealthHandler{db: db, redis: redis, log: log}
}

type healthStatus struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Version   string            `json:"version"`
	Services  map[string]string `json:"services"`
}

// Health godoc
// GET /health
func (h *HealthHandler) Health(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	status := healthStatus{
		Timestamp: time.Now().UTC(),
		Version:   "1.0.0",
		Services:  make(map[string]string),
	}

	allHealthy := true

	// Check PostgreSQL
	sqlDB, err := h.db.DB()
	if err != nil || sqlDB.PingContext(ctx) != nil {
		status.Services["postgres"] = "unhealthy"
		allHealthy = false
	} else {
		status.Services["postgres"] = "healthy"
	}

	// Check Redis
	if err := h.redis.Ping(ctx).Err(); err != nil {
		status.Services["redis"] = "unhealthy"
		allHealthy = false
	} else {
		status.Services["redis"] = "healthy"
	}

	if allHealthy {
		status.Status = "healthy"
		c.JSON(http.StatusOK, status)
	} else {
		status.Status = "degraded"
		c.JSON(http.StatusServiceUnavailable, status)
	}
}

// Ready godoc
// GET /ready
func (h *HealthHandler) Ready(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"ready": true})
}
