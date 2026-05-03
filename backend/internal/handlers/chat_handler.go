package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tenantiq/backend/internal/dto"
	"github.com/tenantiq/backend/internal/services"
	"go.uber.org/zap"
)

type ChatHandler struct {
	chatSvc services.ChatService
	log     *zap.Logger
}

func NewChatHandler(chatSvc services.ChatService, log *zap.Logger) *ChatHandler {
	return &ChatHandler{chatSvc: chatSvc, log: log}
}

// CreateChat godoc
// POST /chats
func (h *ChatHandler) CreateChat(c *gin.Context) {
	var req dto.CreateChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := mustGetUUID(c, "user_id")
	tenantID := mustGetUUID(c, "tenant_id")

	chat, err := h.chatSvc.CreateChat(c.Request.Context(), tenantID, userID, req.Title)
	if err != nil {
		h.log.Error("Failed to create chat", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create chat"})
		return
	}

	c.JSON(http.StatusCreated, chat)
}

// ListChats godoc
// GET /chats
func (h *ChatHandler) ListChats(c *gin.Context) {
	var query dto.PaginationQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := mustGetUUID(c, "user_id")

	chats, count, err := h.chatSvc.ListChats(c.Request.Context(), userID, query.Page, query.Limit)
	if err != nil {
		h.log.Error("Failed to list chats", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list chats"})
		return
	}

	responses := make([]dto.ChatResponse, len(chats))
	for i, ch := range chats {
		responses[i] = dto.ChatResponse{
			ID:        ch.ID,
			TenantID:  ch.TenantID,
			UserID:    ch.UserID,
			Title:     ch.Title,
			CreatedAt: ch.CreatedAt,
			UpdatedAt: ch.UpdatedAt,
		}
	}

	c.JSON(http.StatusOK, dto.ChatListResponse{
		Chats:      responses,
		TotalCount: count,
		Page:       query.Page,
		Limit:      query.Limit,
	})
}

// GetChat godoc
// GET /chats/:id
func (h *ChatHandler) GetChat(c *gin.Context) {
	chatID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat id"})
		return
	}

	chat, err := h.chatSvc.GetChat(c.Request.Context(), chatID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "chat not found"})
		return
	}

	c.JSON(http.StatusOK, chat)
}

// SendMessage godoc
// POST /chats/:id/messages
func (h *ChatHandler) SendMessage(c *gin.Context) {
	chatID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat id"})
		return
	}

	var req dto.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := mustGetUUID(c, "user_id")
	tenantID := mustGetUUID(c, "tenant_id")

	resp, err := h.chatSvc.SendMessage(c.Request.Context(), chatID, userID, tenantID, req.Content)
	if err != nil {
		h.log.Error("Failed to send message", zap.String("chat_id", chatID.String()), zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to process message"})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetMessages godoc
// GET /chats/:id/messages
func (h *ChatHandler) GetMessages(c *gin.Context) {
	chatID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat id"})
		return
	}

	messages, err := h.chatSvc.GetMessages(c.Request.Context(), chatID)
	if err != nil {
		h.log.Error("Failed to get messages", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get messages"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"messages": messages, "count": len(messages)})
}

// DeleteChat godoc
// DELETE /chats/:id
func (h *ChatHandler) DeleteChat(c *gin.Context) {
	chatID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid chat id"})
		return
	}

	if err := h.chatSvc.DeleteChat(c.Request.Context(), chatID); err != nil {
		h.log.Error("Failed to delete chat", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete chat"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func mustGetUUID(c *gin.Context, key string) uuid.UUID {
	val, _ := c.Get(key)
	id, _ := val.(uuid.UUID)
	return id
}
