package services

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/tenantiq/backend/internal/config"
	"github.com/tenantiq/backend/internal/dto"
	"github.com/tenantiq/backend/internal/models"
	"github.com/tenantiq/backend/internal/repositories"
	"go.uber.org/zap"
)

type ChatService interface {
	CreateChat(ctx context.Context, tenantID, userID uuid.UUID, title string) (*models.Chat, error)
	ListChats(ctx context.Context, userID uuid.UUID, page, limit int) ([]*models.Chat, int64, error)
	GetChat(ctx context.Context, chatID uuid.UUID) (*models.Chat, error)
	SendMessage(ctx context.Context, chatID, userID uuid.UUID, tenantID uuid.UUID, content string) (*dto.MessageResponse, error)
	GetMessages(ctx context.Context, chatID uuid.UUID) ([]*models.Message, error)
	DeleteChat(ctx context.Context, chatID uuid.UUID) error
}

type chatService struct {
	chatRepo repositories.ChatRepository
	redis    *redis.Client
	aiClient AIClient
	cfg      *config.Config
	log      *zap.Logger
}

func NewChatService(
	chatRepo repositories.ChatRepository,
	redis *redis.Client,
	aiClient AIClient,
	cfg *config.Config,
	log *zap.Logger,
) ChatService {
	return &chatService{
		chatRepo: chatRepo,
		redis:    redis,
		aiClient: aiClient,
		cfg:      cfg,
		log:      log,
	}
}

func (s *chatService) CreateChat(ctx context.Context, tenantID, userID uuid.UUID, title string) (*models.Chat, error) {
	if title == "" {
		title = "New Chat"
	}
	chat := &models.Chat{
		TenantID: tenantID,
		UserID:   userID,
		Title:    title,
	}
	if err := s.chatRepo.Create(ctx, chat); err != nil {
		return nil, fmt.Errorf("creating chat: %w", err)
	}
	return chat, nil
}

func (s *chatService) ListChats(ctx context.Context, userID uuid.UUID, page, limit int) ([]*models.Chat, int64, error) {
	return s.chatRepo.GetByUser(ctx, userID, page, limit)
}

func (s *chatService) GetChat(ctx context.Context, chatID uuid.UUID) (*models.Chat, error) {
	return s.chatRepo.GetByID(ctx, chatID)
}

func (s *chatService) SendMessage(ctx context.Context, chatID, userID, tenantID uuid.UUID, content string) (*dto.MessageResponse, error) {
	// Persist user message
	userMsg := &models.Message{
		ChatID:  chatID,
		Role:    models.RoleUserMsg,
		Content: content,
	}
	if err := s.chatRepo.CreateMessage(ctx, userMsg); err != nil {
		return nil, fmt.Errorf("saving user message: %w", err)
	}

	// Load recent conversation history from Redis (short-term memory)
	history, err := s.loadMemory(ctx, chatID)
	if err != nil {
		s.log.Warn("Failed to load conversation memory", zap.Error(err))
		history = []HistoryMessage{}
	}

	// Call AI service for RAG response
	start := time.Now()
	aiResp, err := s.aiClient.Chat(ctx, &ChatRAGRequest{
		Query:    content,
		TenantID: tenantID,
		ChatID:   chatID,
		History:  history,
	})
	if err != nil {
		return nil, fmt.Errorf("ai service: %w", err)
	}
	latency := int(time.Since(start).Milliseconds())

	// Build citations for storage
	citations := make(models.JSONBArray, len(aiResp.Citations))
	for i, c := range aiResp.Citations {
		b, _ := json.Marshal(c)
		var m interface{}
		_ = json.Unmarshal(b, &m)
		citations[i] = m
	}

	// Persist assistant message
	assistantMsg := &models.Message{
		ChatID:     chatID,
		Role:       models.RoleAssistantMsg,
		Content:    aiResp.Answer,
		Citations:  citations,
		TokensUsed: aiResp.TokensUsed,
		LatencyMs:  latency,
		ModelUsed:  aiResp.ModelUsed,
	}
	if err := s.chatRepo.CreateMessage(ctx, assistantMsg); err != nil {
		return nil, fmt.Errorf("saving assistant message: %w", err)
	}

	// Update short-term memory in Redis
	s.updateMemory(ctx, chatID, content, aiResp.Answer)

	return &dto.MessageResponse{
		ID:         assistantMsg.ID,
		ChatID:     chatID,
		Role:       assistantMsg.Role,
		Content:    assistantMsg.Content,
		Citations:  aiResp.Citations,
		TokensUsed: assistantMsg.TokensUsed,
		LatencyMs:  latency,
		ModelUsed:  assistantMsg.ModelUsed,
		CreatedAt:  assistantMsg.CreatedAt,
	}, nil
}

func (s *chatService) GetMessages(ctx context.Context, chatID uuid.UUID) ([]*models.Message, error) {
	return s.chatRepo.GetMessages(ctx, chatID, 0)
}

func (s *chatService) DeleteChat(ctx context.Context, chatID uuid.UUID) error {
	return s.chatRepo.DeleteChat(ctx, chatID)
}

const memoryTTL = 2 * time.Hour
const maxMemoryMessages = 20

func (s *chatService) redisKey(chatID uuid.UUID) string {
	return fmt.Sprintf("memory:chat:%s", chatID.String())
}

func (s *chatService) loadMemory(ctx context.Context, chatID uuid.UUID) ([]HistoryMessage, error) {
	data, err := s.redis.Get(ctx, s.redisKey(chatID)).Bytes()
	if err != nil {
		if err == redis.Nil {
			return []HistoryMessage{}, nil
		}
		return nil, err
	}
	var history []HistoryMessage
	if err := json.Unmarshal(data, &history); err != nil {
		return nil, err
	}
	return history, nil
}

func (s *chatService) updateMemory(ctx context.Context, chatID uuid.UUID, userContent, assistantContent string) {
	history, _ := s.loadMemory(ctx, chatID)
	history = append(history,
		HistoryMessage{Role: "user", Content: userContent},
		HistoryMessage{Role: "assistant", Content: assistantContent},
	)
	// Keep only the most recent messages to stay within token budget
	if len(history) > maxMemoryMessages {
		history = history[len(history)-maxMemoryMessages:]
	}
	data, _ := json.Marshal(history)
	s.redis.Set(ctx, s.redisKey(chatID), data, memoryTTL)
}
