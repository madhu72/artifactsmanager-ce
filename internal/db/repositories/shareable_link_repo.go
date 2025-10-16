package repositories

import (
	"encoding/json"
	"fmt"

	"github.com/dgraph-io/badger/v4"
	"github.com/madhu72/artifactsmanager/internal/db"
	"github.com/madhu72/artifactsmanager/internal/db/models"
)

type ShareableLinkRepository struct {
	db *db.BadgerDB
}

func NewShareableLinkRepository(database *db.BadgerDB) *ShareableLinkRepository {
	return &ShareableLinkRepository{db: database}
}

// Create creates a new shareable link
func (r *ShareableLinkRepository) Create(link *models.ShareableLink) error {
	data, err := json.Marshal(link)
	if err != nil {
		return fmt.Errorf("failed to marshal shareable link: %w", err)
	}

	// Store by token for fast lookup
	tokenKey := []byte(fmt.Sprintf("share_token:%s", link.Token))
	if err := r.db.Set(tokenKey, data); err != nil {
		return fmt.Errorf("failed to store shareable link: %w", err)
	}

	// Store by ID as well
	idKey := []byte(fmt.Sprintf("share_link:%s", link.ID))
	if err := r.db.Set(idKey, data); err != nil {
		return fmt.Errorf("failed to store shareable link by ID: %w", err)
	}

	// Index by artifact ID
	artifactIndexKey := []byte(fmt.Sprintf("idx:artifact_links:%s:%s", link.ArtifactID, link.ID))
	if err := r.db.Set(artifactIndexKey, []byte(link.ID)); err != nil {
		return fmt.Errorf("failed to index shareable link: %w", err)
	}

	// Index by creator
	creatorIndexKey := []byte(fmt.Sprintf("idx:user_links:%s:%s", link.CreatedBy, link.ID))
	if err := r.db.Set(creatorIndexKey, []byte(link.ID)); err != nil {
		return fmt.Errorf("failed to index shareable link by creator: %w", err)
	}

	return nil
}

// GetByToken retrieves a shareable link by its token
func (r *ShareableLinkRepository) GetByToken(token string) (*models.ShareableLink, error) {
	key := []byte(fmt.Sprintf("share_token:%s", token))
	data, err := r.db.Get(key)
	if err != nil {
		if err == badger.ErrKeyNotFound {
			return nil, fmt.Errorf("shareable link not found")
		}
		return nil, fmt.Errorf("failed to get shareable link: %w", err)
	}

	var link models.ShareableLink
	if err := json.Unmarshal(data, &link); err != nil {
		return nil, fmt.Errorf("failed to unmarshal shareable link: %w", err)
	}

	return &link, nil
}

// GetByID retrieves a shareable link by its ID
func (r *ShareableLinkRepository) GetByID(id string) (*models.ShareableLink, error) {
	key := []byte(fmt.Sprintf("share_link:%s", id))
	data, err := r.db.Get(key)
	if err != nil {
		if err == badger.ErrKeyNotFound {
			return nil, fmt.Errorf("shareable link not found")
		}
		return nil, fmt.Errorf("failed to get shareable link: %w", err)
	}

	var link models.ShareableLink
	if err := json.Unmarshal(data, &link); err != nil {
		return nil, fmt.Errorf("failed to unmarshal shareable link: %w", err)
	}

	return &link, nil
}

// GetByArtifact retrieves all shareable links for an artifact
func (r *ShareableLinkRepository) GetByArtifact(artifactID string) ([]*models.ShareableLink, error) {
	prefix := []byte(fmt.Sprintf("idx:artifact_links:%s:", artifactID))
	results, err := r.db.GetByPrefix(prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to get artifact links: %w", err)
	}

	links := make([]*models.ShareableLink, 0)
	for _, idData := range results {
		link, err := r.GetByID(string(idData))
		if err != nil {
			continue
		}
		links = append(links, link)
	}

	return links, nil
}

// GetByCreator retrieves all shareable links created by a user
func (r *ShareableLinkRepository) GetByCreator(userID string) ([]*models.ShareableLink, error) {
	prefix := []byte(fmt.Sprintf("idx:user_links:%s:", userID))
	results, err := r.db.GetByPrefix(prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to get user links: %w", err)
	}

	links := make([]*models.ShareableLink, 0)
	for _, idData := range results {
		link, err := r.GetByID(string(idData))
		if err != nil {
			continue
		}
		links = append(links, link)
	}

	return links, nil
}

// Update updates a shareable link
func (r *ShareableLinkRepository) Update(link *models.ShareableLink) error {
	data, err := json.Marshal(link)
	if err != nil {
		return fmt.Errorf("failed to marshal shareable link: %w", err)
	}

	// Update both keys
	tokenKey := []byte(fmt.Sprintf("share_token:%s", link.Token))
	if err := r.db.Set(tokenKey, data); err != nil {
		return fmt.Errorf("failed to update shareable link: %w", err)
	}

	idKey := []byte(fmt.Sprintf("share_link:%s", link.ID))
	if err := r.db.Set(idKey, data); err != nil {
		return fmt.Errorf("failed to update shareable link by ID: %w", err)
	}

	return nil
}

// Delete deletes a shareable link
func (r *ShareableLinkRepository) Delete(id string) error {
	// Get link first to get token and artifact ID
	link, err := r.GetByID(id)
	if err != nil {
		return err
	}

	// Delete by token
	tokenKey := []byte(fmt.Sprintf("share_token:%s", link.Token))
	if err := r.db.Delete(tokenKey); err != nil {
		return fmt.Errorf("failed to delete shareable link token: %w", err)
	}

	// Delete by ID
	idKey := []byte(fmt.Sprintf("share_link:%s", id))
	if err := r.db.Delete(idKey); err != nil {
		return fmt.Errorf("failed to delete shareable link: %w", err)
	}

	// Delete artifact index
	artifactIndexKey := []byte(fmt.Sprintf("idx:artifact_links:%s:%s", link.ArtifactID, id))
	if err := r.db.Delete(artifactIndexKey); err != nil {
		return fmt.Errorf("failed to delete artifact index: %w", err)
	}

	// Delete creator index
	creatorIndexKey := []byte(fmt.Sprintf("idx:user_links:%s:%s", link.CreatedBy, id))
	if err := r.db.Delete(creatorIndexKey); err != nil {
		return fmt.Errorf("failed to delete creator index: %w", err)
	}

	return nil
}
