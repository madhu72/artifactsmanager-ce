package repositories

import (
	"encoding/json"
	"fmt"

	"github.com/dgraph-io/badger/v4"
	"github.com/madhu72/artifactsmanager/internal/db"
	"github.com/madhu72/artifactsmanager/internal/db/models"
)

type ReactionRepository struct {
	db *db.BadgerDB
}

func NewReactionRepository(database *db.BadgerDB) *ReactionRepository {
	return &ReactionRepository{db: database}
}

// Create stores a new reaction
func (r *ReactionRepository) Create(reaction *models.Reaction) error {
	data, err := json.Marshal(reaction)
	if err != nil {
		return fmt.Errorf("failed to marshal reaction: %w", err)
	}

	key := []byte(fmt.Sprintf("reaction:%s", reaction.ID))
	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to store reaction: %w", err)
	}

	// Create index for artifact's reactions
	idxKey := []byte(fmt.Sprintf("idx:artifact_reactions:%s:%s", reaction.ArtifactID, reaction.ID))
	if err := r.db.Set(idxKey, []byte(reaction.ID)); err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}

	// Create index for user's reactions on artifact
	userIdxKey := []byte(fmt.Sprintf("idx:user_artifact_reaction:%s:%s", reaction.UserID, reaction.ArtifactID))
	if err := r.db.Set(userIdxKey, []byte(reaction.ID)); err != nil {
		return fmt.Errorf("failed to create user index: %w", err)
	}

	return nil
}

// GetByID retrieves a reaction by ID
func (r *ReactionRepository) GetByID(id string) (*models.Reaction, error) {
	key := []byte(fmt.Sprintf("reaction:%s", id))
	data, err := r.db.Get(key)
	if err != nil {
		if err == badger.ErrKeyNotFound {
			return nil, fmt.Errorf("reaction not found")
		}
		return nil, fmt.Errorf("failed to get reaction: %w", err)
	}

	var reaction models.Reaction
	if err := json.Unmarshal(data, &reaction); err != nil {
		return nil, fmt.Errorf("failed to unmarshal reaction: %w", err)
	}

	return &reaction, nil
}

// Delete removes a reaction
func (r *ReactionRepository) Delete(id string) error {
	reaction, err := r.GetByID(id)
	if err != nil {
		return err
	}

	// Delete reaction record
	key := []byte(fmt.Sprintf("reaction:%s", id))
	if err := r.db.Delete(key); err != nil {
		return fmt.Errorf("failed to delete reaction: %w", err)
	}

	// Delete artifact index
	idxKey := []byte(fmt.Sprintf("idx:artifact_reactions:%s:%s", reaction.ArtifactID, reaction.ID))
	if err := r.db.Delete(idxKey); err != nil {
		fmt.Printf("Warning: failed to delete reaction index: %v\n", err)
	}

	// Delete user index
	userIdxKey := []byte(fmt.Sprintf("idx:user_artifact_reaction:%s:%s", reaction.UserID, reaction.ArtifactID))
	if err := r.db.Delete(userIdxKey); err != nil {
		fmt.Printf("Warning: failed to delete user reaction index: %v\n", err)
	}

	return nil
}

// GetByArtifact retrieves all reactions for an artifact
func (r *ReactionRepository) GetByArtifact(artifactID string) ([]*models.Reaction, error) {
	prefix := []byte(fmt.Sprintf("idx:artifact_reactions:%s:", artifactID))
	reactionIDs, err := r.db.GetByPrefix(prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to get reaction IDs: %w", err)
	}

	var reactions []*models.Reaction
	for _, idData := range reactionIDs {
		reactionID := string(idData)
		reaction, err := r.GetByID(reactionID)
		if err != nil {
			continue // Skip invalid reactions
		}
		reactions = append(reactions, reaction)
	}

	return reactions, nil
}

// GetByUserAndArtifact retrieves a user's reaction on an artifact
func (r *ReactionRepository) GetByUserAndArtifact(userID, artifactID string) (*models.Reaction, error) {
	userIdxKey := []byte(fmt.Sprintf("idx:user_artifact_reaction:%s:%s", userID, artifactID))
	reactionID, err := r.db.Get(userIdxKey)
	if err != nil {
		if err == badger.ErrKeyNotFound {
			return nil, nil // No reaction found
		}
		return nil, fmt.Errorf("failed to get reaction ID: %w", err)
	}

	return r.GetByID(string(reactionID))
}

// CountByType counts reactions of a specific type for an artifact
func (r *ReactionRepository) CountByType(artifactID string, reactionType models.ReactionType) (int, error) {
	reactions, err := r.GetByArtifact(artifactID)
	if err != nil {
		return 0, err
	}

	count := 0
	for _, reaction := range reactions {
		if reaction.Type == reactionType {
			count++
		}
	}

	return count, nil
}
