package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Document struct {
	ID           uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TenantID     uuid.UUID      `json:"tenant_id" gorm:"type:uuid;not null;index"`
	UploadedBy   uuid.UUID      `json:"uploaded_by" gorm:"type:uuid;not null"`
	Name         string         `json:"name" gorm:"not null"`
	OriginalName string         `json:"original_name" gorm:"not null"`
	MimeType     string         `json:"mime_type" gorm:"not null"`
	SizeBytes    int64          `json:"size_bytes" gorm:"not null;default:0"`
	StoragePath  string         `json:"storage_path" gorm:"not null"`
	Status       DocumentStatus `json:"status" gorm:"not null;default:'pending'"`
	ChunkCount   int            `json:"chunk_count" gorm:"not null;default:0"`
	ErrorMsg     string         `json:"error_msg,omitempty"`
	Metadata     JSONB          `json:"metadata" gorm:"type:jsonb;not null;default:'{}'"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"-" gorm:"index"`
}

type DocumentStatus string

const (
	DocumentStatusPending    DocumentStatus = "pending"
	DocumentStatusProcessing DocumentStatus = "processing"
	DocumentStatusCompleted  DocumentStatus = "completed"
	DocumentStatusFailed     DocumentStatus = "failed"
)

var AllowedMimeTypes = map[string]bool{
	"application/pdf": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	"text/plain": true,
}

func (Document) TableName() string { return "documents" }
