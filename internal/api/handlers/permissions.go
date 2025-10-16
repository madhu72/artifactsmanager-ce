package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/madhu72/artifactsmanager-ce/internal/db/repositories"
	"github.com/madhu72/artifactsmanager-ce/internal/services"
)

type PermissionHandler struct {
	permissionService *services.PermissionService
	userRepo          *repositories.UserRepository
}

func NewPermissionHandler(permissionService *services.PermissionService, userRepo *repositories.UserRepository) *PermissionHandler {
	return &PermissionHandler{
		permissionService: permissionService,
		userRepo:          userRepo,
	}
}

// ShareArtifact grants permission to a user
func (h *PermissionHandler) ShareArtifact(c *gin.Context) {
	artifactID := c.Param("id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var input struct {
		TargetUserID string `json:"target_user_id" binding:"required"`
		Permission   string `json:"permission" binding:"required"`
		ExpiresAt    int64  `json:"expires_at"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// Validate permission type
	validPermissions := map[string]bool{
		"VIEW":           true,
		"COMMENT":        true,
		"PROPOSE_CHANGE": true,
	}
	if !validPermissions[input.Permission] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid permission type. Must be VIEW, COMMENT, or PROPOSE_CHANGE"})
		return
	}

	permission, err := h.permissionService.GrantPermission(
		artifactID,
		input.TargetUserID,
		userID.(string),
		input.Permission,
		input.ExpiresAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "Permission granted successfully",
		"permission": permission,
	})
}

// ShareArtifactByEmail grants permission to a user by email
func (h *PermissionHandler) ShareArtifactByEmail(c *gin.Context) {
	artifactID := c.Param("id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var input struct {
		TargetEmail string `json:"target_email" binding:"required"`
		Permission  string `json:"permission" binding:"required"`
		ExpiresAt   int64  `json:"expires_at"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// Validate permission type
	validPermissions := map[string]bool{
		"VIEW":           true,
		"COMMENT":        true,
		"PROPOSE_CHANGE": true,
	}
	if !validPermissions[input.Permission] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid permission type. Must be VIEW, COMMENT, or PROPOSE_CHANGE"})
		return
	}

	// Lookup user by email
	targetUser, err := h.userRepo.GetByEmail(input.TargetEmail)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User with that email not found"})
		return
	}

	permission, err := h.permissionService.GrantPermission(
		artifactID,
		targetUser.ID,
		userID.(string),
		input.Permission,
		input.ExpiresAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "Permission granted successfully",
		"permission": permission,
		"shared_with": gin.H{
			"id":       targetUser.ID,
			"email":    targetUser.Email,
			"username": targetUser.Username,
		},
	})
}

// ShareArtifactWithGroup grants permission to all members of a group
func (h *PermissionHandler) ShareArtifactWithGroup(c *gin.Context) {
	artifactID := c.Param("id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var input struct {
		GroupID    string `json:"group_id" binding:"required"`
		Permission string `json:"permission" binding:"required"`
		ExpiresAt  int64  `json:"expires_at"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	// Validate permission type
	validPermissions := map[string]bool{
		"VIEW":           true,
		"COMMENT":        true,
		"PROPOSE_CHANGE": true,
	}
	if !validPermissions[input.Permission] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid permission type. Must be VIEW, COMMENT, or PROPOSE_CHANGE"})
		return
	}

	// Share with group members
	successCount, err := h.permissionService.ShareWithGroup(
		artifactID,
		input.GroupID,
		userID.(string),
		input.Permission,
		input.ExpiresAt,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Artifact shared with group successfully",
		"members_count": successCount,
	})
}

// GetArtifactPermissions retrieves all permissions for an artifact
func (h *PermissionHandler) GetArtifactPermissions(c *gin.Context) {
	artifactID := c.Param("id")

	permissions, err := h.permissionService.GetArtifactPermissions(artifactID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"permissions": permissions,
		"count":       len(permissions),
	})
}

// RevokePermission revokes a user's permission
func (h *PermissionHandler) RevokePermission(c *gin.Context) {
	artifactID := c.Param("id")
	targetUserID := c.Param("user_id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	if err := h.permissionService.RevokePermission(artifactID, targetUserID, userID.(string)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Permission revoked successfully"})
}

// GetSharedArtifacts retrieves all artifacts shared with the user
func (h *PermissionHandler) GetSharedArtifacts(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	artifacts, err := h.permissionService.GetSharedArtifacts(userID.(string))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"artifacts": artifacts,
		"count":     len(artifacts),
	})
}

// CheckPermission checks if user has a specific permission
func (h *PermissionHandler) CheckPermission(c *gin.Context) {
	artifactID := c.Param("id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	permissionType := c.Query("type")
	if permissionType == "" {
		permissionType = "VIEW"
	}

	hasPermission, err := h.permissionService.CheckPermission(artifactID, userID.(string), permissionType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"has_permission": hasPermission,
		"permission":     permissionType,
	})
}
