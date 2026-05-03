package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/tenantiq/backend/internal/models"
)

type DocumentResponse struct {
	ID           uuid.UUID              `json:"id"`
	TenantID     uuid.UUID              `json:"tenant_id"`
	UploadedBy   uuid.UUID              `json:"uploaded_by"`
	Name         string                 `json:"name"`
	OriginalName string                 `json:"original_name"`
	MimeType     string                 `json:"mime_type"`
	SizeBytes    int64                  `json:"size_bytes"`
	Status       models.DocumentStatus  `json:"status"`
	ChunkCount   int                    `json:"chunk_count"`
	ErrorMsg     string                 `json:"error_msg,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

type DocumentListResponse struct {
	Documents  []DocumentResponse `json:"documents"`
	TotalCount int64              `json:"total_count"`
	Page       int                `json:"page"`
	Limit      int                `json:"limit"`
}
