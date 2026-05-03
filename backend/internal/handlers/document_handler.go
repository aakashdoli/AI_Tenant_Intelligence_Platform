package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/tenantiq/backend/internal/dto"
	"github.com/tenantiq/backend/internal/services"
	"go.uber.org/zap"
)

type DocumentHandler struct {
	docSvc services.DocumentService
	log    *zap.Logger
}

func NewDocumentHandler(docSvc services.DocumentService, log *zap.Logger) *DocumentHandler {
	return &DocumentHandler{docSvc: docSvc, log: log}
}

// Upload godoc
// POST /documents/upload
func (h *DocumentHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
		return
	}

	userID := mustGetUUID(c, "user_id")
	tenantID := mustGetUUID(c, "tenant_id")

	resp, err := h.docSvc.Upload(c.Request.Context(), tenantID, userID, file)
	if err != nil {
		h.log.Error("Upload failed", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, resp)
}

// List godoc
// GET /documents
func (h *DocumentHandler) List(c *gin.Context) {
	var query dto.PaginationQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tenantID := mustGetUUID(c, "tenant_id")

	resp, err := h.docSvc.List(c.Request.Context(), tenantID, query.Page, query.Limit)
	if err != nil {
		h.log.Error("Failed to list documents", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list documents"})
		return
	}

	c.JSON(http.StatusOK, resp)
}

// GetByID godoc
// GET /documents/:id
func (h *DocumentHandler) GetByID(c *gin.Context) {
	docID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid document id"})
		return
	}

	doc, err := h.docSvc.GetByID(c.Request.Context(), docID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "document not found"})
		return
	}

	c.JSON(http.StatusOK, doc)
}

// Delete godoc
// DELETE /documents/:id
func (h *DocumentHandler) Delete(c *gin.Context) {
	docID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid document id"})
		return
	}

	if err := h.docSvc.Delete(c.Request.Context(), docID); err != nil {
		h.log.Error("Failed to delete document", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete document"})
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
