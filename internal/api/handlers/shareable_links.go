package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/madhu72/artifactsmanager/internal/db/models"
	"github.com/madhu72/artifactsmanager/internal/services"
)

type ShareableLinkHandler struct {
	linkService *services.ShareableLinkService
}

func NewShareableLinkHandler(linkService *services.ShareableLinkService) *ShareableLinkHandler {
	return &ShareableLinkHandler{
		linkService: linkService,
	}
}

// CreateLink creates a new shareable download link
func (h *ShareableLinkHandler) CreateLink(c *gin.Context) {
	artifactID := c.Param("id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req models.CreateShareableLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// Override artifact ID from URL
	req.ArtifactID = artifactID

	// Default expiry: 7 days if not specified
	if req.ExpiresIn == 0 {
		req.ExpiresIn = 7 * 24 * 60 * 60 // 7 days in seconds
	}

	link, err := h.linkService.CreateLink(
		req.ArtifactID,
		req.AmendmentID,
		req.Version,
		userID.(string),
		req.ExpiresIn,
		req.MaxDownloads,
		req.Description,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Build full URL for the shareable link - point to backend download endpoint
	// Get the scheme and host from the request
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	host := c.Request.Host
	if host == "" {
		host = "localhost:8080" // Fallback to default backend port
	}
	shareableURL := scheme + "://" + host + "/share/" + link.Token

	c.JSON(http.StatusCreated, gin.H{
		"message":       "Shareable link created successfully",
		"link":          link,
		"shareable_url": shareableURL,
	})
}

// GetArtifactLinks retrieves all links for an artifact
func (h *ShareableLinkHandler) GetArtifactLinks(c *gin.Context) {
	artifactID := c.Param("id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	links, err := h.linkService.GetArtifactLinks(artifactID, userID.(string))
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"links": links,
		"count": len(links),
	})
}

// GetUserLinks retrieves all links created by the user
func (h *ShareableLinkHandler) GetUserLinks(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	links, err := h.linkService.GetUserLinks(userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"links": links,
		"count": len(links),
	})
}

// DownloadViaLink handles downloading a file via shareable link (NO AUTH REQUIRED)
func (h *ShareableLinkHandler) DownloadViaLink(c *gin.Context) {
	token := c.Param("token")

	// Get file info using the token
	artifact, amendment, fileName, err := h.linkService.GetFileInfo(token)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	// Determine which file to serve
	var filePath string
	if amendment != nil {
		filePath = amendment.FilePath
	} else {
		filePath = artifact.FilePath
	}

	// Increment download count
	if err := h.linkService.IncrementDownloadCount(token); err != nil {
		// Log error but don't fail the download
		c.Writer.Header().Add("X-Warning", "Failed to update download count")
	}

	// Set headers for file download
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", "attachment; filename="+fileName)
	c.Header("Content-Type", "application/octet-stream")
	c.Header("X-Artifact-ID", artifact.ID)

	// Prevent caching to ensure revoked links are immediately invalid
	c.Header("Cache-Control", "no-store, no-cache, must-revalidate, max-age=0")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	if amendment != nil {
		c.Header("X-Amendment-ID", amendment.ID)
	}

	c.File(filePath)
}

// RevokeLink deactivates a shareable link
func (h *ShareableLinkHandler) RevokeLink(c *gin.Context) {
	linkID := c.Param("link_id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	if err := h.linkService.RevokeLink(linkID, userID.(string)); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Link revoked successfully"})
}

// ReactivateLink re-enables a previously revoked shareable link
func (h *ShareableLinkHandler) ReactivateLink(c *gin.Context) {
	linkID := c.Param("link_id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	if err := h.linkService.ReactivateLink(linkID, userID.(string)); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Link reactivated successfully"})
}

// DeleteLink permanently deletes a shareable link
func (h *ShareableLinkHandler) DeleteLink(c *gin.Context) {
	linkID := c.Param("link_id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	if err := h.linkService.DeleteLink(linkID, userID.(string)); err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Link deleted successfully"})
}

// GetLinkInfo retrieves information about a shareable link (NO AUTH REQUIRED)
func (h *ShareableLinkHandler) GetLinkInfo(c *gin.Context) {
	token := c.Param("token")

	link, err := h.linkService.GetLinkByToken(token)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
		return
	}

	// Return limited information (don't expose creator details)
	c.JSON(http.StatusOK, gin.H{
		"valid":           link.CanDownload(),
		"expires_at":      link.ExpiresAt,
		"max_downloads":   link.MaxDownloads,
		"download_count":  link.DownloadCount,
		"downloads_left":  link.MaxDownloads - link.DownloadCount,
		"description":     link.Description,
	})
}
