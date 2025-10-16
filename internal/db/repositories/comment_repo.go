package repositories

import (
	"encoding/json"
	"fmt"

	"github.com/dgraph-io/badger/v4"
	"github.com/madhu72/artifactsmanager/internal/db"
	"github.com/madhu72/artifactsmanager/internal/db/models"
)

type CommentRepository struct {
	db *db.BadgerDB
}

func NewCommentRepository(database *db.BadgerDB) *CommentRepository {
	return &CommentRepository{db: database}
}

// Create stores a new comment
func (r *CommentRepository) Create(comment *models.Comment) error {
	data, err := json.Marshal(comment)
	if err != nil {
		return fmt.Errorf("failed to marshal comment: %w", err)
	}

	key := []byte(fmt.Sprintf("comment:%s", comment.ID))
	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to store comment: %w", err)
	}

	// Create index for artifact's comments
	idxKey := []byte(fmt.Sprintf("idx:artifact_comments:%s:%s", comment.ArtifactID, comment.ID))
	if err := r.db.Set(idxKey, []byte(comment.ID)); err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}

	return nil
}

// GetByID retrieves a comment by ID
func (r *CommentRepository) GetByID(id string) (*models.Comment, error) {
	key := []byte(fmt.Sprintf("comment:%s", id))
	data, err := r.db.Get(key)
	if err != nil {
		if err == badger.ErrKeyNotFound {
			return nil, fmt.Errorf("comment not found")
		}
		return nil, fmt.Errorf("failed to get comment: %w", err)
	}

	var comment models.Comment
	if err := json.Unmarshal(data, &comment); err != nil {
		return nil, fmt.Errorf("failed to unmarshal comment: %w", err)
	}

	return &comment, nil
}

// Update updates an existing comment
func (r *CommentRepository) Update(comment *models.Comment) error {
	// Check if comment exists
	_, err := r.GetByID(comment.ID)
	if err != nil {
		return err
	}

	data, err := json.Marshal(comment)
	if err != nil {
		return fmt.Errorf("failed to marshal comment: %w", err)
	}

	key := []byte(fmt.Sprintf("comment:%s", comment.ID))
	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to update comment: %w", err)
	}

	return nil
}

// Delete removes a comment
func (r *CommentRepository) Delete(id string) error {
	comment, err := r.GetByID(id)
	if err != nil {
		return err
	}

	// Delete comment record
	key := []byte(fmt.Sprintf("comment:%s", id))
	if err := r.db.Delete(key); err != nil {
		return fmt.Errorf("failed to delete comment: %w", err)
	}

	// Delete artifact index
	idxKey := []byte(fmt.Sprintf("idx:artifact_comments:%s:%s", comment.ArtifactID, comment.ID))
	if err := r.db.Delete(idxKey); err != nil {
		fmt.Printf("Warning: failed to delete comment index: %v\n", err)
	}

	return nil
}

// GetByArtifact retrieves all comments for an artifact
func (r *CommentRepository) GetByArtifact(artifactID string) ([]*models.Comment, error) {
	prefix := []byte(fmt.Sprintf("idx:artifact_comments:%s:", artifactID))
	commentIDs, err := r.db.GetByPrefix(prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to get comment IDs: %w", err)
	}

	var comments []*models.Comment
	for _, idData := range commentIDs {
		commentID := string(idData)
		comment, err := r.GetByID(commentID)
		if err != nil {
			continue // Skip invalid comments
		}
		comments = append(comments, comment)
	}

	return comments, nil
}

// GetReplies retrieves all replies to a comment
func (r *CommentRepository) GetReplies(parentID string) ([]*models.Comment, error) {
	// Get parent comment to find artifact ID
	parent, err := r.GetByID(parentID)
	if err != nil {
		return nil, err
	}

	// Get all comments for the artifact and filter by parent
	allComments, err := r.GetByArtifact(parent.ArtifactID)
	if err != nil {
		return nil, err
	}

	var replies []*models.Comment
	for _, comment := range allComments {
		if comment.ParentID == parentID {
			replies = append(replies, comment)
		}
	}

	return replies, nil
}
