package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/madhu72/artifactsmanager-ce/internal/services"
)

type AmendmentHandler struct {
	amendmentService *services.AmendmentService
}

func NewAmendmentHandler(amendmentService *services.AmendmentService) *AmendmentHandler {
	return &AmendmentHandler{
		amendmentService: amendmentService,
	}
}

// ProposeAmendment handles amendment proposal creation
func (h *AmendmentHandler) ProposeAmendment(c *gin.Context) {
	artifactID := c.Param("id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Parse multipart form
	if err := c.Request.ParseMultipartForm(100 << 20); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form"})
		return
	}

	title := c.PostForm("title")
	description := c.PostForm("description")

	if title == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Title is required"})
		return
	}

	// Get uploaded file
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
		return
	}

	amendment, err := h.amendmentService.ProposeAmendment(artifactID, userID.(string), title, description, file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":   "Amendment proposed successfully",
		"amendment": amendment,
	})
}

// GetAmendments retrieves all amendments for an artifact
func (h *AmendmentHandler) GetAmendments(c *gin.Context) {
	artifactID := c.Param("id")

	amendments, err := h.amendmentService.GetArtifactAmendments(artifactID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"amendments": amendments,
		"count":      len(amendments),
	})
}

// GetAmendment retrieves a specific amendment
func (h *AmendmentHandler) GetAmendment(c *gin.Context) {
	amendmentID := c.Param("amendment_id")

	amendment, err := h.amendmentService.GetAmendment(amendmentID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Amendment not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"amendment": amendment})
}

// ApproveAmendment handles amendment approval
func (h *AmendmentHandler) ApproveAmendment(c *gin.Context) {
	amendmentID := c.Param("amendment_id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	if err := h.amendmentService.ApproveAmendment(amendmentID, userID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Amendment approved and applied successfully"})
}

// RejectAmendment handles amendment rejection
func (h *AmendmentHandler) RejectAmendment(c *gin.Context) {
	amendmentID := c.Param("amendment_id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	if err := h.amendmentService.RejectAmendment(amendmentID, userID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Amendment rejected successfully"})
}

// DeleteAmendment handles amendment deletion
func (h *AmendmentHandler) DeleteAmendment(c *gin.Context) {
	amendmentID := c.Param("amendment_id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	if err := h.amendmentService.DeleteAmendment(amendmentID, userID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Amendment deleted successfully"})
}

// DownloadAmendment handles downloading an amendment file
func (h *AmendmentHandler) DownloadAmendment(c *gin.Context) {
	amendmentID := c.Param("amendment_id")

	amendment, filePath, fileName, err := h.amendmentService.GetAmendmentFile(amendmentID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// Set headers for file download
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Type", "application/octet-stream")
	c.Header("X-Amendment-ID", amendment.ID)
	c.Header("X-Amendment-Hash", amendment.FileHash)

	c.File(filePath)
}
