package repositories

import (
	"context"

	"github.com/google/uuid"
	"github.com/tenantiq/backend/internal/models"
	"gorm.io/gorm"
)

type DocumentRepository interface {
	Create(ctx context.Context, doc *models.Document) error
	GetByID(ctx context.Context, id uuid.UUID) (*models.Document, error)
	GetByTenant(ctx context.Context, tenantID uuid.UUID, page, limit int) ([]*models.Document, int64, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status models.DocumentStatus, chunkCount int, errMsg string) error
	Delete(ctx context.Context, id uuid.UUID) error
	CountByTenant(ctx context.Context, tenantID uuid.UUID) (int64, error)
	CountByStatus(ctx context.Context, tenantID uuid.UUID, status models.DocumentStatus) (int64, error)
}

type documentRepository struct {
	db *gorm.DB
}

func NewDocumentRepository(db *gorm.DB) DocumentRepository {
	return &documentRepository{db: db}
}

func (r *documentRepository) Create(ctx context.Context, doc *models.Document) error {
	return r.db.WithContext(ctx).Create(doc).Error
}

func (r *documentRepository) GetByID(ctx context.Context, id uuid.UUID) (*models.Document, error) {
	var doc models.Document
	err := r.db.WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&doc).Error
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

func (r *documentRepository) GetByTenant(ctx context.Context, tenantID uuid.UUID, page, limit int) ([]*models.Document, int64, error) {
	var docs []*models.Document
	var count int64
	offset := (page - 1) * limit

	query := r.db.WithContext(ctx).Model(&models.Document{}).
		Where("tenant_id = ? AND deleted_at IS NULL", tenantID)

	if err := query.Count(&count).Error; err != nil {
		return nil, 0, err
	}

	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&docs).Error; err != nil {
		return nil, 0, err
	}

	return docs, count, nil
}

func (r *documentRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status models.DocumentStatus, chunkCount int, errMsg string) error {
	updates := map[string]interface{}{
		"status":      status,
		"chunk_count": chunkCount,
		"error_msg":   errMsg,
	}
	return r.db.WithContext(ctx).Model(&models.Document{}).
		Where("id = ?", id).
		Updates(updates).Error
}

func (r *documentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.Document{}, "id = ?", id).Error
}

func (r *documentRepository) CountByTenant(ctx context.Context, tenantID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Document{}).
		Where("tenant_id = ? AND deleted_at IS NULL", tenantID).
		Count(&count).Error
	return count, err
}

func (r *documentRepository) CountByStatus(ctx context.Context, tenantID uuid.UUID, status models.DocumentStatus) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Document{}).
		Where("tenant_id = ? AND status = ? AND deleted_at IS NULL", tenantID, status).
		Count(&count).Error
	return count, err
}
