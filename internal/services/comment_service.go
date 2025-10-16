package services

import (
	"fmt"
	"time"

	"github.com/madhu72/artifactsmanager/internal/db/models"
	"github.com/madhu72/artifactsmanager/internal/db/repositories"
	"github.com/madhu72/artifactsmanager/pkg/utils"
)

type CommentService struct {
	commentRepo *repositories.CommentRepository
	userRepo    *repositories.UserRepository
}

func NewCommentService(commentRepo *repositories.CommentRepository, userRepo *repositories.UserRepository) *CommentService {
	return &CommentService{
		commentRepo: commentRepo,
		userRepo:    userRepo,
	}
}

// CreateComment creates a new comment on an artifact
func (s *CommentService) CreateComment(artifactID string, req *models.CreateCommentRequest, userID string) (*models.Comment, error) {
	// Get user info
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	// If replying to a comment, verify parent exists
	if req.ParentID != "" {
		parent, err := s.commentRepo.GetByID(req.ParentID)
		if err != nil {
			return nil, fmt.Errorf("parent comment not found")
		}
		// Verify parent belongs to same artifact
		if parent.ArtifactID != artifactID {
			return nil, fmt.Errorf("parent comment belongs to different artifact")
		}
	}

	// Create comment
	comment := &models.Comment{
		ID:         utils.GenerateID(),
		ArtifactID: artifactID,
		UserID:     userID,
		Username:   user.Username,
		Content:    req.Content,
		ParentID:   req.ParentID,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	if err := s.commentRepo.Create(comment); err != nil {
		return nil, fmt.Errorf("failed to create comment: %w", err)
	}

	return comment, nil
}

// GetComment retrieves a comment by ID
func (s *CommentService) GetComment(commentID string) (*models.Comment, error) {
	return s.commentRepo.GetByID(commentID)
}

// UpdateComment updates a comment's content
func (s *CommentService) UpdateComment(commentID string, req *models.UpdateCommentRequest, userID string) (*models.Comment, error) {
	comment, err := s.commentRepo.GetByID(commentID)
	if err != nil {
		return nil, err
	}

	// Only comment author can update
	if comment.UserID != userID {
		return nil, fmt.Errorf("only comment author can update comment")
	}

	comment.Content = req.Content
	comment.UpdatedAt = time.Now()

	if err := s.commentRepo.Update(comment); err != nil {
		return nil, fmt.Errorf("failed to update comment: %w", err)
	}

	return comment, nil
}

// DeleteComment deletes a comment
func (s *CommentService) DeleteComment(commentID string, userID string) error {
	comment, err := s.commentRepo.GetByID(commentID)
	if err != nil {
		return err
	}

	// Only comment author can delete
	if comment.UserID != userID {
		return fmt.Errorf("only comment author can delete comment")
	}

	return s.commentRepo.Delete(commentID)
}

// GetArtifactComments retrieves all comments for an artifact (organized by thread)
func (s *CommentService) GetArtifactComments(artifactID string) ([]*models.Comment, error) {
	return s.commentRepo.GetByArtifact(artifactID)
}

// GetCommentReplies retrieves all replies to a comment
func (s *CommentService) GetCommentReplies(commentID string) ([]*models.Comment, error) {
	return s.commentRepo.GetReplies(commentID)
}
