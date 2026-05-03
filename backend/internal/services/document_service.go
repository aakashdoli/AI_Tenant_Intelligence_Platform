package services

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/tenantiq/backend/internal/config"
	"github.com/tenantiq/backend/internal/dto"
	"github.com/tenantiq/backend/internal/models"
	"github.com/tenantiq/backend/internal/repositories"
	"go.uber.org/zap"
)

type DocumentService interface {
	Upload(ctx context.Context, tenantID, userID uuid.UUID, file *multipart.FileHeader) (*dto.DocumentResponse, error)
	List(ctx context.Context, tenantID uuid.UUID, page, limit int) (*dto.DocumentListResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.DocumentResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type documentService struct {
	docRepo  repositories.DocumentRepository
	aiClient AIClient
	cfg      *config.Config
	log      *zap.Logger
}

func NewDocumentService(
	docRepo repositories.DocumentRepository,
	aiClient AIClient,
	cfg *config.Config,
	log *zap.Logger,
) DocumentService {
	return &documentService{docRepo: docRepo, aiClient: aiClient, cfg: cfg, log: log}
}

func (s *documentService) Upload(ctx context.Context, tenantID, userID uuid.UUID, file *multipart.FileHeader) (*dto.DocumentResponse, error) {
	// Validate MIME type
	if !models.AllowedMimeTypes[file.Header.Get("Content-Type")] {
		return nil, fmt.Errorf("unsupported file type: %s", file.Header.Get("Content-Type"))
	}

	// Validate size
	maxBytes := s.cfg.Upload.MaxSizeMB * 1024 * 1024
	if file.Size > maxBytes {
		return nil, fmt.Errorf("file too large: %d bytes (max %d MB)", file.Size, s.cfg.Upload.MaxSizeMB)
	}

	docID := uuid.New()
	mimeType := file.Header.Get("Content-Type")
	ext := filepath.Ext(file.Filename)
	storageName := fmt.Sprintf("%s%s", docID.String(), ext)
	storagePath := filepath.Join(s.cfg.Upload.StoragePath, tenantID.String(), storageName)

	// Ensure tenant directory exists
	if err := os.MkdirAll(filepath.Dir(storagePath), 0755); err != nil {
		return nil, fmt.Errorf("creating storage directory: %w", err)
	}

	// Write file to storage
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("opening upload: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(storagePath)
	if err != nil {
		return nil, fmt.Errorf("creating storage file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		return nil, fmt.Errorf("writing file: %w", err)
	}

	// Persist document record
	doc := &models.Document{
		ID:           docID,
		TenantID:     tenantID,
		UploadedBy:   userID,
		Name:         storageName,
		OriginalName: file.Filename,
		MimeType:     mimeType,
		SizeBytes:    file.Size,
		StoragePath:  storagePath,
		Status:       models.DocumentStatusPending,
	}

	if err := s.docRepo.Create(ctx, doc); err != nil {
		return nil, fmt.Errorf("persisting document: %w", err)
	}

	// Trigger async ingestion (fire-and-forget with detached context)
	go s.triggerIngestion(doc)

	return toDocumentResponse(doc), nil
}

func (s *documentService) triggerIngestion(doc *models.Document) {
	bgCtx := context.Background()

	// Mark as processing
	_ = s.docRepo.UpdateStatus(bgCtx, doc.ID, models.DocumentStatusProcessing, 0, "")

	resp, err := s.aiClient.IngestDocument(bgCtx, &IngestRequest{
		DocumentID:   doc.ID,
		TenantID:     doc.TenantID,
		StoragePath:  doc.StoragePath,
		MimeType:     doc.MimeType,
		DocumentName: doc.OriginalName,
	})

	if err != nil {
		s.log.Error("Ingestion failed", zap.String("doc_id", doc.ID.String()), zap.Error(err))
		_ = s.docRepo.UpdateStatus(bgCtx, doc.ID, models.DocumentStatusFailed, 0, err.Error())
		return
	}

	_ = s.docRepo.UpdateStatus(bgCtx, doc.ID, resp.Status, resp.ChunkCount, resp.Error)
}

func (s *documentService) List(ctx context.Context, tenantID uuid.UUID, page, limit int) (*dto.DocumentListResponse, error) {
	docs, count, err := s.docRepo.GetByTenant(ctx, tenantID, page, limit)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.DocumentResponse, len(docs))
	for i, d := range docs {
		responses[i] = *toDocumentResponse(d)
	}

	return &dto.DocumentListResponse{
		Documents:  responses,
		TotalCount: count,
		Page:       page,
		Limit:      limit,
	}, nil
}

func (s *documentService) GetByID(ctx context.Context, id uuid.UUID) (*dto.DocumentResponse, error) {
	doc, err := s.docRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toDocumentResponse(doc), nil
}

func (s *documentService) Delete(ctx context.Context, id uuid.UUID) error {
	doc, err := s.docRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if err := s.docRepo.Delete(ctx, id); err != nil {
		return err
	}
	// Best-effort file removal
	_ = os.Remove(doc.StoragePath)
	return nil
}

func toDocumentResponse(d *models.Document) *dto.DocumentResponse {
	return &dto.DocumentResponse{
		ID:           d.ID,
		TenantID:     d.TenantID,
		UploadedBy:   d.UploadedBy,
		Name:         d.Name,
		OriginalName: d.OriginalName,
		MimeType:     d.MimeType,
		SizeBytes:    d.SizeBytes,
		Status:       d.Status,
		ChunkCount:   d.ChunkCount,
		ErrorMsg:     d.ErrorMsg,
		CreatedAt:    d.CreatedAt,
		UpdatedAt:    d.UpdatedAt,
	}
}
