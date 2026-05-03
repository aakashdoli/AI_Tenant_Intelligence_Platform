package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/tenantiq/backend/internal/config"
	"github.com/tenantiq/backend/internal/models"
	"go.uber.org/zap"
)

// AIClient communicates with the Python AI service.
type AIClient interface {
	IngestDocument(ctx context.Context, req *IngestRequest) (*IngestResponse, error)
	Chat(ctx context.Context, req *ChatRAGRequest) (*ChatRAGResponse, error)
}

type IngestRequest struct {
	DocumentID   uuid.UUID `json:"document_id"`
	TenantID     uuid.UUID `json:"tenant_id"`
	StoragePath  string    `json:"storage_path"`
	MimeType     string    `json:"mime_type"`
	DocumentName string    `json:"document_name"`
}

type IngestResponse struct {
	DocumentID uuid.UUID              `json:"document_id"`
	Status     models.DocumentStatus  `json:"status"`
	ChunkCount int                    `json:"chunk_count"`
	Error      string                 `json:"error,omitempty"`
}

type HistoryMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRAGRequest struct {
	Query    string           `json:"query"`
	TenantID uuid.UUID        `json:"tenant_id"`
	ChatID   uuid.UUID        `json:"chat_id"`
	History  []HistoryMessage `json:"history"`
}

type ChatRAGResponse struct {
	Answer     string            `json:"answer"`
	Citations  []models.Citation `json:"citations"`
	TokensUsed int               `json:"tokens_used"`
	LatencyMs  int               `json:"latency_ms"`
	ModelUsed  string            `json:"model_used"`
}

type aiClient struct {
	baseURL    string
	httpClient *http.Client
	log        *zap.Logger
}

func NewAIClient(cfg *config.Config, log *zap.Logger) AIClient {
	return &aiClient{
		baseURL: cfg.AIService.BaseURL,
		httpClient: &http.Client{
			Timeout: time.Duration(cfg.AIService.Timeout) * time.Second,
		},
		log: log,
	}
}

func (c *aiClient) IngestDocument(ctx context.Context, req *IngestRequest) (*IngestResponse, error) {
	var resp IngestResponse
	if err := c.post(ctx, "/api/v1/ingest", req, &resp); err != nil {
		return nil, fmt.Errorf("ingest document: %w", err)
	}
	return &resp, nil
}

func (c *aiClient) Chat(ctx context.Context, req *ChatRAGRequest) (*ChatRAGResponse, error) {
	var resp ChatRAGResponse
	if err := c.post(ctx, "/api/v1/chat", req, &resp); err != nil {
		return nil, fmt.Errorf("chat: %w", err)
	}
	return &resp, nil
}

func (c *aiClient) post(ctx context.Context, path string, body, dst interface{}) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return fmt.Errorf("ai service error %d: %s", resp.StatusCode, string(respBody))
	}

	if err := json.Unmarshal(respBody, dst); err != nil {
		return fmt.Errorf("unmarshal response: %w", err)
	}

	return nil
}
