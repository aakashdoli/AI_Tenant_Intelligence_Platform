package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Chat struct {
	ID        uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID  uuid.UUID      `json:"tenant_id" gorm:"type:uuid;not null;index"`
	UserID    uuid.UUID      `json:"user_id" gorm:"type:uuid;not null;index"`
	Title     string         `json:"title" gorm:"not null;default:'New Chat'"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	Messages []Message `json:"messages,omitempty" gorm:"foreignKey:ChatID;constraint:OnDelete:CASCADE"`
}

type Message struct {
	ID         uuid.UUID    `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ChatID     uuid.UUID    `json:"chat_id" gorm:"type:uuid;not null;index"`
	Role       string       `json:"role" gorm:"not null"`
	Content    string       `json:"content" gorm:"type:text;not null"`
	Citations  JSONBArray   `json:"citations" gorm:"type:jsonb;not null;default:'[]'"`
	TokensUsed int          `json:"tokens_used" gorm:"not null;default:0"`
	LatencyMs  int          `json:"latency_ms" gorm:"not null;default:0"`
	ModelUsed  string       `json:"model_used"`
	CreatedAt  time.Time    `json:"created_at"`
}

func (Chat) TableName() string    { return "chats" }
func (Message) TableName() string { return "messages" }

const (
	RoleUserMsg      = "user"
	RoleAssistantMsg = "assistant"
	RoleSystemMsg    = "system"
)

// Citation represents a source document chunk referenced in a response.
type Citation struct {
	DocumentID   string  `json:"document_id"`
	DocumentName string  `json:"document_name"`
	ChunkID      string  `json:"chunk_id"`
	Content      string  `json:"content"`
	Score        float64 `json:"score"`
	PageNumber   int     `json:"page_number,omitempty"`
}
