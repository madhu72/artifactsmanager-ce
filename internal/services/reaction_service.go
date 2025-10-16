package services

import (
	"fmt"
	"time"

	"github.com/madhu72/artifactsmanager/internal/db/models"
	"github.com/madhu72/artifactsmanager/internal/db/repositories"
	"github.com/madhu72/artifactsmanager/pkg/utils"
)

type ReactionService struct {
	reactionRepo *repositories.ReactionRepository
}

func NewReactionService(reactionRepo *repositories.ReactionRepository) *ReactionService {
	return &ReactionService{
		reactionRepo: reactionRepo,
	}
}

// AddReaction adds or updates a user's reaction to an artifact
func (s *ReactionService) AddReaction(artifactID string, req *models.CreateReactionRequest, userID string) (*models.Reaction, error) {
	// Check if user already has a reaction on this artifact
	existingReaction, err := s.reactionRepo.GetByUserAndArtifact(userID, artifactID)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing reaction: %w", err)
	}

	// If reaction exists and is same type, do nothing
	if existingReaction != nil && existingReaction.Type == req.Type {
		return existingReaction, nil
	}

	// If reaction exists but different type, delete old one
	if existingReaction != nil {
		if err := s.reactionRepo.Delete(existingReaction.ID); err != nil {
			return nil, fmt.Errorf("failed to remove old reaction: %w", err)
		}
	}

	// Create new reaction
	reaction := &models.Reaction{
		ID:         utils.GenerateID(),
		ArtifactID: artifactID,
		UserID:     userID,
		Type:       req.Type,
		CreatedAt:  time.Now(),
	}

	if err := s.reactionRepo.Create(reaction); err != nil {
		return nil, fmt.Errorf("failed to create reaction: %w", err)
	}

	return reaction, nil
}

// RemoveReaction removes a user's reaction from an artifact
func (s *ReactionService) RemoveReaction(artifactID string, userID string) error {
	existingReaction, err := s.reactionRepo.GetByUserAndArtifact(userID, artifactID)
	if err != nil {
		return fmt.Errorf("failed to check existing reaction: %w", err)
	}

	if existingReaction == nil {
		return fmt.Errorf("no reaction found")
	}

	return s.reactionRepo.Delete(existingReaction.ID)
}

// GetArtifactReactionSummary retrieves a summary of reactions for an artifact
func (s *ReactionService) GetArtifactReactionSummary(artifactID string, userID string) (*models.ReactionSummary, error) {
	reactions, err := s.reactionRepo.GetByArtifact(artifactID)
	if err != nil {
		return nil, fmt.Errorf("failed to get reactions: %w", err)
	}

	// Count reactions by type
	reactionCounts := make(map[string]int)
	likes := 0
	dislikes := 0
	stars := 0
	var userReaction *models.ReactionType

	for _, reaction := range reactions {
		reactionCounts[string(reaction.Type)]++

		switch reaction.Type {
		case models.ReactionLike:
			likes++
		case models.ReactionDislike:
			dislikes++
		case models.ReactionStar:
			stars++
		}

		// Check if this is the current user's reaction
		if reaction.UserID == userID {
			userReaction = &reaction.Type
		}
	}

	summary := &models.ReactionSummary{
		ArtifactID:   artifactID,
		Likes:        likes,
		Dislikes:     dislikes,
		Stars:        stars,
		UserReaction: userReaction,
		Reactions:    reactionCounts,
	}

	return summary, nil
}

// GetUserReaction retrieves a user's reaction on an artifact
func (s *ReactionService) GetUserReaction(artifactID string, userID string) (*models.Reaction, error) {
	return s.reactionRepo.GetByUserAndArtifact(userID, artifactID)
}
