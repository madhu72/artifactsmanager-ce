package repositories

import (
	"encoding/json"
	"fmt"

	"github.com/dgraph-io/badger/v4"
	"github.com/madhu72/artifactsmanager/internal/db"
	"github.com/madhu72/artifactsmanager/internal/db/models"
)

type AmendmentRepository struct {
	db *db.BadgerDB
}

func NewAmendmentRepository(database *db.BadgerDB) *AmendmentRepository {
	return &AmendmentRepository{db: database}
}

// Create stores a new amendment
func (r *AmendmentRepository) Create(amendment *models.Amendment) error {
	data, err := json.Marshal(amendment)
	if err != nil {
		return fmt.Errorf("failed to marshal amendment: %w", err)
	}

	key := []byte(fmt.Sprintf("amend:%s", amendment.ID))
	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to store amendment: %w", err)
	}

	// Add to artifact amendments index
	indexKey := []byte(fmt.Sprintf("idx:artifact_amendments:%s:%s", amendment.ArtifactID, amendment.ID))
	if err := r.db.Set(indexKey, []byte(amendment.ID)); err != nil {
		return fmt.Errorf("failed to update amendments index: %w", err)
	}

	return nil
}

// GetByID retrieves an amendment by ID
func (r *AmendmentRepository) GetByID(id string) (*models.Amendment, error) {
	key := []byte(fmt.Sprintf("amend:%s", id))
	data, err := r.db.Get(key)
	if err != nil {
		if err == badger.ErrKeyNotFound {
			return nil, fmt.Errorf("amendment not found")
		}
		return nil, fmt.Errorf("failed to get amendment: %w", err)
	}

	var amendment models.Amendment
	if err := json.Unmarshal(data, &amendment); err != nil {
		return nil, fmt.Errorf("failed to unmarshal amendment: %w", err)
	}

	return &amendment, nil
}

// GetByArtifact retrieves all amendments for an artifact
func (r *AmendmentRepository) GetByArtifact(artifactID string) ([]*models.Amendment, error) {
	prefix := []byte(fmt.Sprintf("idx:artifact_amendments:%s:", artifactID))
	results, err := r.db.GetByPrefix(prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to get amendments: %w", err)
	}

	amendments := make([]*models.Amendment, 0)
	for _, amendID := range results {
		amendment, err := r.GetByID(string(amendID))
		if err != nil {
			continue
		}
		amendments = append(amendments, amendment)
	}

	return amendments, nil
}

// GetPendingByArtifact retrieves pending amendments for an artifact
func (r *AmendmentRepository) GetPendingByArtifact(artifactID string) ([]*models.Amendment, error) {
	all, err := r.GetByArtifact(artifactID)
	if err != nil {
		return nil, err
	}

	pending := make([]*models.Amendment, 0)
	for _, amendment := range all {
		if amendment.Status == "PENDING" {
			pending = append(pending, amendment)
		}
	}

	return pending, nil
}

// Update updates an existing amendment
func (r *AmendmentRepository) Update(amendment *models.Amendment) error {
	data, err := json.Marshal(amendment)
	if err != nil {
		return fmt.Errorf("failed to marshal amendment: %w", err)
	}

	key := []byte(fmt.Sprintf("amend:%s", amendment.ID))
	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to update amendment: %w", err)
	}

	return nil
}

// Delete removes an amendment
func (r *AmendmentRepository) Delete(id string) error {
	amendment, err := r.GetByID(id)
	if err != nil {
		return err
	}

	// Delete amendment record
	key := []byte(fmt.Sprintf("amend:%s", id))
	if err := r.db.Delete(key); err != nil {
		return fmt.Errorf("failed to delete amendment: %w", err)
	}

	// Delete from amendments index
	indexKey := []byte(fmt.Sprintf("idx:artifact_amendments:%s:%s", amendment.ArtifactID, id))
	if err := r.db.Delete(indexKey); err != nil {
		return fmt.Errorf("failed to delete amendments index: %w", err)
	}

	return nil
}
