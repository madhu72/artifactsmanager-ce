package repositories

import (
	"encoding/json"
	"fmt"

	"github.com/dgraph-io/badger/v4"
	"github.com/madhu72/artifactsmanager/internal/db"
	"github.com/madhu72/artifactsmanager/internal/db/models"
)

type ArtifactRepository struct {
	db *db.BadgerDB
}

func NewArtifactRepository(database *db.BadgerDB) *ArtifactRepository {
	return &ArtifactRepository{db: database}
}

// Create stores a new artifact
func (r *ArtifactRepository) Create(artifact *models.Artifact) error {
	data, err := json.Marshal(artifact)
	if err != nil {
		return fmt.Errorf("failed to marshal artifact: %w", err)
	}

	key := []byte(fmt.Sprintf("artifact:%s", artifact.ID))
	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to store artifact: %w", err)
	}

	// Add to user's artifact index
	indexKey := []byte(fmt.Sprintf("idx:user_artifacts:%s:%s", artifact.CreatorID, artifact.ID))
	if err := r.db.Set(indexKey, []byte(artifact.ID)); err != nil {
		return fmt.Errorf("failed to update user artifact index: %w", err)
	}

	return nil
}

// GetByID retrieves an artifact by ID
func (r *ArtifactRepository) GetByID(id string) (*models.Artifact, error) {
	key := []byte(fmt.Sprintf("artifact:%s", id))
	data, err := r.db.Get(key)
	if err != nil {
		if err == badger.ErrKeyNotFound {
			return nil, fmt.Errorf("artifact not found")
		}
		return nil, fmt.Errorf("failed to get artifact: %w", err)
	}

	var artifact models.Artifact
	if err := json.Unmarshal(data, &artifact); err != nil {
		return nil, fmt.Errorf("failed to unmarshal artifact: %w", err)
	}

	return &artifact, nil
}

// Update updates an existing artifact
func (r *ArtifactRepository) Update(artifact *models.Artifact) error {
	// Check if artifact exists
	_, err := r.GetByID(artifact.ID)
	if err != nil {
		return err
	}

	data, err := json.Marshal(artifact)
	if err != nil {
		return fmt.Errorf("failed to marshal artifact: %w", err)
	}

	key := []byte(fmt.Sprintf("artifact:%s", artifact.ID))
	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to update artifact: %w", err)
	}

	return nil
}

// Delete removes an artifact
func (r *ArtifactRepository) Delete(id string) error {
	artifact, err := r.GetByID(id)
	if err != nil {
		return err
	}

	// Delete artifact record
	key := []byte(fmt.Sprintf("artifact:%s", id))
	if err := r.db.Delete(key); err != nil {
		return fmt.Errorf("failed to delete artifact: %w", err)
	}

	// Delete from user's artifact index
	indexKey := []byte(fmt.Sprintf("idx:user_artifacts:%s:%s", artifact.CreatorID, id))
	if err := r.db.Delete(indexKey); err != nil {
		return fmt.Errorf("failed to delete artifact index: %w", err)
	}

	return nil
}

// GetByCreator retrieves all artifacts created by a user
func (r *ArtifactRepository) GetByCreator(creatorID string) ([]*models.Artifact, error) {
	prefix := []byte(fmt.Sprintf("idx:user_artifacts:%s:", creatorID))
	results, err := r.db.GetByPrefix(prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to get user artifacts: %w", err)
	}

	artifacts := make([]*models.Artifact, 0)
	for _, artifactID := range results {
		artifact, err := r.GetByID(string(artifactID))
		if err != nil {
			continue // Skip if artifact not found
		}
		artifacts = append(artifacts, artifact)
	}

	return artifacts, nil
}

// GetAll retrieves all artifacts (admin use)
func (r *ArtifactRepository) GetAll() ([]*models.Artifact, error) {
	results, err := r.db.GetByPrefix([]byte("artifact:"))
	if err != nil {
		return nil, fmt.Errorf("failed to get artifacts: %w", err)
	}

	artifacts := make([]*models.Artifact, 0)
	for _, data := range results {
		var artifact models.Artifact
		if err := json.Unmarshal(data, &artifact); err != nil {
			continue
		}
		artifacts = append(artifacts, &artifact)
	}

	return artifacts, nil
}
