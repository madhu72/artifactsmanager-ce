package handlers

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/madhu72/artifactsmanager-ce/internal/services"
)

type ArtifactHandler struct {
	artifactService   *services.ArtifactService
	blockchainService *services.BlockchainService
	searchService     *services.SearchService
}

func NewArtifactHandler(artifactService *services.ArtifactService, blockchainService *services.BlockchainService, searchService *services.SearchService) *ArtifactHandler {
	return &ArtifactHandler{
		artifactService:   artifactService,
		blockchainService: blockchainService,
		searchService:     searchService,
	}
}

// CreateArtifact handles artifact creation
func (h *ArtifactHandler) CreateArtifact(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Parse multipart form
	if err := c.Request.ParseMultipartForm(100 << 20); err != nil { // 100 MB max
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to parse form: " + err.Error()})
		return
	}

	// Get form fields
	name := c.PostForm("name")
	description := c.PostForm("description")
	artifactType := c.PostForm("type")
	tagsStr := c.PostForm("tags")

	// Validate required fields
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name is required"})
		return
	}
	if artifactType == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Type is required"})
		return
	}

	// Get uploaded file
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is required"})
		return
	}

	// Parse tags
	var tags []string
	if tagsStr != "" {
		tags = strings.Split(tagsStr, ",")
		for i := range tags {
			tags[i] = strings.TrimSpace(tags[i])
		}
	}

	// Create artifact
	input := &services.CreateArtifactInput{
		Name:        name,
		Description: description,
		Type:        artifactType,
		Tags:        tags,
		Metadata:    make(map[string]interface{}),
		File:        file,
		CreatorID:   userID.(string),
	}

	artifact, err := h.artifactService.CreateArtifact(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "Artifact created successfully",
		"artifact": artifact,
	})
}

// GetArtifacts lists user's artifacts
func (h *ArtifactHandler) GetArtifacts(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Get query parameters for filtering
	query := c.Query("q")
	artifactType := c.Query("type")
	tagsStr := c.Query("tags")

	var tags []string
	if tagsStr != "" {
		tags = strings.Split(tagsStr, ",")
	}

	// Search artifacts
	artifacts, err := h.artifactService.SearchArtifacts(userID.(string), query, artifactType, tags)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"artifacts": artifacts,
		"count":     len(artifacts),
	})
}

// GetArtifact retrieves a specific artifact
func (h *ArtifactHandler) GetArtifact(c *gin.Context) {
	artifactID := c.Param("id")

	artifact, err := h.artifactService.GetArtifact(artifactID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Artifact not found"})
		return
	}

	// Artifact access is enforced by the route group's middleware.

	c.JSON(http.StatusOK, gin.H{"artifact": artifact})
}

// UpdateArtifact creates a new version of an artifact
func (h *ArtifactHandler) UpdateArtifact(c *gin.Context) {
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

	// Get form fields
	name := c.PostForm("name")
	description := c.PostForm("description")
	tagsStr := c.PostForm("tags")

	// Get uploaded file
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "File is required for update"})
		return
	}

	// Parse tags
	var tags []string
	if tagsStr != "" {
		tags = strings.Split(tagsStr, ",")
		for i := range tags {
			tags[i] = strings.TrimSpace(tags[i])
		}
	}

	// Update artifact
	input := &services.UpdateArtifactInput{
		Name:        name,
		Description: description,
		Tags:        tags,
		Metadata:    make(map[string]interface{}),
		File:        file,
		ActorID:     userID.(string),
	}

	artifact, err := h.artifactService.UpdateArtifact(artifactID, input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Artifact updated successfully",
		"artifact": artifact,
	})
}

// UpdateArtifactMetadata updates only metadata without creating new version
func (h *ArtifactHandler) UpdateArtifactMetadata(c *gin.Context) {
	artifactID := c.Param("id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var input struct {
		Name        string                 `json:"name"`
		Description string                 `json:"description"`
		Tags        []string               `json:"tags"`
		Metadata    map[string]interface{} `json:"metadata"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	artifact, err := h.artifactService.UpdateArtifactMetadata(
		artifactID,
		userID.(string),
		input.Name,
		input.Description,
		input.Tags,
		input.Metadata,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Metadata updated successfully",
		"artifact": artifact,
	})
}

// DeleteArtifact deletes an artifact
func (h *ArtifactHandler) DeleteArtifact(c *gin.Context) {
	artifactID := c.Param("id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	if err := h.artifactService.DeleteArtifact(artifactID, userID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Artifact deleted successfully"})
}

// GetArtifactHistory retrieves version history
func (h *ArtifactHandler) GetArtifactHistory(c *gin.Context) {
	artifactID := c.Param("id")

	history, err := h.artifactService.GetArtifactHistory(artifactID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"artifact_id": artifactID,
		"history":     history,
		"count":       len(history),
	})
}

// GetArtifactVersion retrieves a specific version
func (h *ArtifactHandler) GetArtifactVersion(c *gin.Context) {
	artifactID := c.Param("id")
	versionStr := c.Param("version")

	version, err := strconv.Atoi(versionStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid version number"})
		return
	}

	block, err := h.artifactService.GetArtifactVersion(artifactID, version)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Version not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"artifact_id": artifactID,
		"version":     version,
		"block":       block,
	})
}

// VerifyArtifact verifies artifact integrity
func (h *ArtifactHandler) VerifyArtifact(c *gin.Context) {
	artifactID := c.Param("id")

	validation, err := h.artifactService.VerifyArtifactIntegrity(artifactID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"artifact_id": artifactID,
		"valid":       validation.Valid,
		"reason":      validation.Reason,
	})
}

// GetArtifactChain retrieves the blockchain for an artifact
func (h *ArtifactHandler) GetArtifactChain(c *gin.Context) {
	artifactID := c.Param("id")

	chain, err := h.blockchainService.GetBlockchain(artifactID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Blockchain not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"artifact_id": artifactID,
		"blockchain":  chain,
	})
}

// ValidateArtifactChain validates blockchain integrity
func (h *ArtifactHandler) ValidateArtifactChain(c *gin.Context) {
	artifactID := c.Param("id")

	validation, err := h.blockchainService.ValidateChain(artifactID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"artifact_id": artifactID,
		"valid":       validation.Valid,
		"reason":      validation.Reason,
	})
}

// GetChainDiagnostics retrieves detailed blockchain diagnostics
func (h *ArtifactHandler) GetChainDiagnostics(c *gin.Context) {
	artifactID := c.Param("id")

	diagnostics, err := h.blockchainService.GetChainDiagnostics(artifactID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"artifact_id": artifactID,
		"diagnostics": diagnostics,
	})
}

// DownloadArtifact serves the artifact file for download
func (h *ArtifactHandler) DownloadArtifact(c *gin.Context) {
	artifactID := c.Param("id")

	// Get artifact
	artifact, err := h.artifactService.GetArtifact(artifactID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Artifact not found"})
		return
	}

	// Artifact access is enforced by the route group's middleware.

	// Serve file
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", "attachment; filename="+artifact.Name)
	c.Header("Content-Type", artifact.MimeType)
	c.File(artifact.FilePath)
}

// GetArtifactStats returns statistics about user's artifacts
func (h *ArtifactHandler) GetArtifactStats(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	stats, err := h.artifactService.GetArtifactStats(userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

// SearchArtifactsAdvanced performs full-text search with advanced filtering
func (h *ArtifactHandler) SearchArtifactsAdvanced(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Parse query parameters
	query := c.Query("q")           // Full-text search query
	artifactType := c.Query("type") // Filter by type
	tagsStr := c.Query("tags")      // Filter by tags (comma-separated)
	mimeType := c.Query("mime")     // Filter by MIME type
	limitStr := c.DefaultQuery("limit", "50")
	offsetStr := c.DefaultQuery("offset", "0")
	sortBy := c.DefaultQuery("sort", "relevance") // relevance, created_at, updated_at, name
	sortOrder := c.DefaultQuery("order", "desc")  // asc, desc

	// Parse limit and offset
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 50
	}
	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	// Parse tags
	var tags []string
	if tagsStr != "" {
		tags = strings.Split(tagsStr, ",")
		for i := range tags {
			tags[i] = strings.TrimSpace(tags[i])
		}
	}

	// Build search request
	searchReq := &services.SearchRequest{
		Query:     query,
		CreatorID: userID.(string),
		Type:      artifactType,
		Tags:      tags,
		MimeType:  mimeType,
		Limit:     limit,
		Offset:    offset,
		SortBy:    sortBy,
		SortOrder: sortOrder,
	}

	// Perform search
	results, err := h.searchService.Search(searchReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, results)
}

// AutoCompleteArtifacts provides search suggestions
func (h *ArtifactHandler) AutoCompleteArtifacts(c *gin.Context) {
	prefix := c.Query("q")
	limitStr := c.DefaultQuery("limit", "10")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 {
		limit = 10
	}
	if limit > 20 {
		limit = 20
	}

	suggestions, err := h.searchService.AutoComplete(prefix, c.GetString("userID"), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"suggestions": suggestions,
		"count":       len(suggestions),
	})
}

// GetSearchStats returns statistics about the search index
func (h *ArtifactHandler) GetSearchStats(c *gin.Context) {
	stats, err := h.searchService.GetIndexStats(c.GetString("userID"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}
