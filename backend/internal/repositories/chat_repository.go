package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/tenantiq/backend/internal/models"
	"gorm.io/gorm"
)

type ChatRepository interface {
	Create(ctx context.Context, chat *models.Chat) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Chat, error)
	GetByUser(ctx context.Context, userID uuid.UUID, page, limit int) ([]*models.Chat, int64, error)
	CreateMessage(ctx context.Context, message *models.Message) error
	GetMessages(ctx context.Context, chatID uuid.UUID, limit int) ([]*models.Message, error)
	DeleteChat(ctx context.Context, id uuid.UUID) error
	CountMessagesByTenant(ctx context.Context, tenantID uuid.UUID) (int64, error)
	GetTokenUsageByTenant(ctx context.Context, tenantID uuid.UUID) (int64, error)
}

type chatRepository struct {
	db *gorm.DB
}

func NewChatRepository(db *gorm.DB) ChatRepository {
	return &chatRepository{db: db}
}

func (r *chatRepository) Create(ctx context.Context, chat *models.Chat) error {
	return r.db.WithContext(ctx).Create(chat).Error
}

func (r *chatRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Chat, error) {
	var chat models.Chat
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&chat).Error
	if err != nil {
		return nil, err
	}
	return &chat, nil
}

func (r *chatRepository) GetByUser(ctx context.Context, userID uuid.UUID, page, limit int) ([]*models.Chat, int64, error) {
	var chats []*models.Chat
	var count int64
	offset := (page - 1) * limit

	query := r.db.WithContext(ctx).Model(&models.Chat{}).
		Where("user_id = ? AND deleted_at IS NULL", userID)

	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("updated_at DESC").Find(&chats).Error; err != nil {
		return nil, 0, err
	}

	return chats, count, nil
}

func (r *chatRepository) CreateMessage(ctx context.Context, message *models.Message) error {
	if err := r.db.WithContext(ctx).Create(message).Error; err != nil {
		return err
	}
	// Update chat's updated_at timestamp
	return r.db.WithContext(ctx).Model(&models.Chat{}).
		Where("id = ?", message.ChatID).
		Update("updated_at", gorm.Expr("NOW()")).Error
}

func (r *chatRepository) GetMessages(ctx context.Context, chatID uuid.UUID, limit int) ([]*models.Message, error) {
	var messages []*models.Message
	query := r.db.WithContext(ctx).
		Where("chat_id = ?", chatID).
		Order("created_at ASC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	if err := query.Find(&messages).Error; err != nil {
		return nil, err
	}
	return messages, nil
}

func (r *chatRepository) DeleteChat(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Chat{}, "id = ?", id).Error
}

func (r *chatRepository) CountMessagesByTenant(ctx context.Context, tenantID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Message{}).
		Joins("JOIN chats ON chats.id = messages.chat_id").
		Where("chats.tenant_id = ? AND chats.deleted_at IS NULL", tenantID).
		Count(&count).Error
	return count, err
}

func (r *chatRepository) GetTokenUsageByTenant(ctx context.Context, tenantID uuid.UUID) (int64, error) {
	var total int64
	err := r.db.WithContext(ctx).Model(&models.Message{}).
		Select("COALESCE(SUM(tokens_used), 0)").
		Joins("JOIN chats ON chats.id = messages.chat_id").
		Where("chats.tenant_id = ? AND chats.deleted_at IS NULL", tenantID).
		Scan(&total).Error
	return total, err
}
