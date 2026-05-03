package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tenantiq/backend/internal/repositories"
	"go.uber.org/zap"
)

type MetricsHandler struct {
	chatRepo repositories.ChatRepository
	docRepo  repositories.DocumentRepository
	log      *zap.Logger
}

func NewMetricsHandler(chatRepo repositories.ChatRepository, docRepo repositories.DocumentRepository, log *zap.Logger) *MetricsHandler {
	return &MetricsHandler{chatRepo: chatRepo, docRepo: docRepo, log: log}
}

// GetAnalytics godoc
// GET /analytics
func (h *MetricsHandler) GetAnalytics(c *gin.Context) {
	tenantID := mustGetUUID(c, "tenant_id")
	ctx := c.Request.Context()

	totalMessages, err := h.chatRepo.CountMessagesByTenant(ctx, tenantID)
	if err != nil {
		h.log.Error("Failed to count messages", zap.Error(err))
		totalMessages = 0
	}

	totalTokens, err := h.chatRepo.GetTokenUsageByTenant(ctx, tenantID)
	if err != nil {
		h.log.Error("Failed to get token usage", zap.Error(err))
		totalTokens = 0
	}

	totalDocs, err := h.docRepo.CountByTenant(ctx, tenantID)
	if err != nil {
		h.log.Error("Failed to count documents", zap.Error(err))
		totalDocs = 0
	}

	c.JSON(http.StatusOK, gin.H{
		"tenant_id":      tenantID,
		"total_messages": totalMessages,
		"total_tokens":   totalTokens,
		"total_documents": totalDocs,
	})
}
