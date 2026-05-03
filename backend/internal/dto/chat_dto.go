package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/tenantiq/backend/internal/models"
)

type CreateChatRequest struct {
	Title string `json:"title" binding:"omitempty,max=500"`
}

type SendMessageRequest struct {
	Content string `json:"content" binding:"required,min=1,max=32000"`
	Stream  bool   `json:"stream"`
}

type ChatResponse struct {
	ID        uuid.UUID `json:"id"`
	TenantID  uuid.UUID `json:"tenant_id"`
	UserID    uuid.UUID `json:"user_id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type MessageResponse struct {
	ID         uuid.UUID              `json:"id"`
	ChatID     uuid.UUID              `json:"chat_id"`
	Role       string                 `json:"role"`
	Content    string                 `json:"content"`
	Citations  []models.Citation      `json:"citations,omitempty"`
	TokensUsed int                    `json:"tokens_used"`
	LatencyMs  int                    `json:"latency_ms"`
	ModelUsed  string                 `json:"model_used"`
	CreatedAt  time.Time              `json:"created_at"`
}

type ChatListResponse struct {
	Chats      []ChatResponse `json:"chats"`
	TotalCount int64          `json:"total_count"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
}

type PaginationQuery struct {
	Page  int `form:"page,default=1" binding:"min=1"`
	Limit int `form:"limit,default=20" binding:"min=1,max=100"`
}
