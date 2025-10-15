package models

import "time"

type Comment struct {
	ID         string    `json:"id"`
	ArtifactID string    `json:"artifact_id"`
	UserID     string    `json:"user_id"`
	Content    string    `json:"content"`
	ParentID   string    `json:"parent_id,omitempty"` // For threaded comments
	CreatedAt  time.Time `json:"created_at"`
}

type CreateCommentRequest struct {
	Content  string `json:"content" binding:"required"`
	ParentID string `json:"parent_id,omitempty"`
}

type Reaction struct {
	ID         string    `json:"id"`
	ArtifactID string    `json:"artifact_id"`
	UserID     string    `json:"user_id"`
	Type       string    `json:"type"` // LIKE, DISLIKE, STAR
	CreatedAt  time.Time `json:"created_at"`
}

type CreateReactionRequest struct {
	Type string `json:"type" binding:"required"`
}

// Reaction types
const (
	ReactionLike    = "LIKE"
	ReactionDislike = "DISLIKE"
	ReactionStar    = "STAR"
)
