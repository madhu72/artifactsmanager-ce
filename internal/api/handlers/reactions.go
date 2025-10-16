package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/madhu72/artifactsmanager/internal/db/models"
	"github.com/madhu72/artifactsmanager/internal/services"
)

type ReactionHandler struct {
	reactionService *services.ReactionService
}

func NewReactionHandler(reactionService *services.ReactionService) *ReactionHandler {
	return &ReactionHandler{reactionService: reactionService}
}

// AddReaction adds or updates a user's reaction to an artifact
func (h *ReactionHandler) AddReaction(c *gin.Context) {
	artifactID := c.Param("id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req models.CreateReactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	reaction, err := h.reactionService.AddReaction(artifactID, &req, userID.(string))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Reaction added successfully",
		"reaction": reaction,
	})
}

// RemoveReaction removes a user's reaction from an artifact
func (h *ReactionHandler) RemoveReaction(c *gin.Context) {
	artifactID := c.Param("id")
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	if err := h.reactionService.RemoveReaction(artifactID, userID.(string)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Reaction removed successfully"})
}

// GetArtifactReactionSummary retrieves a summary of reactions for an artifact
func (h *ReactionHandler) GetArtifactReactionSummary(c *gin.Context) {
	artifactID := c.Param("id")
	userID, _ := c.Get("userID") // Optional - if not logged in, userReaction will be nil

	var userIDStr string
	if userID != nil {
		userIDStr = userID.(string)
	}

	summary, err := h.reactionService.GetArtifactReactionSummary(artifactID, userIDStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"summary": summary})
}
