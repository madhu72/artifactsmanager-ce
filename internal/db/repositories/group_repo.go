package repositories

import (
	"encoding/json"
	"fmt"

	"github.com/dgraph-io/badger/v4"
	"github.com/madhu72/artifactsmanager/internal/db"
	"github.com/madhu72/artifactsmanager/internal/db/models"
)

type GroupRepository struct {
	db *db.BadgerDB
}

func NewGroupRepository(database *db.BadgerDB) *GroupRepository {
	return &GroupRepository{db: database}
}

// Create stores a new group
func (r *GroupRepository) Create(group *models.Group) error {
	data, err := json.Marshal(group)
	if err != nil {
		return fmt.Errorf("failed to marshal group: %w", err)
	}

	key := []byte(fmt.Sprintf("group:%s", group.ID))
	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to store group: %w", err)
	}

	// Create index for creator's groups
	idxKey := []byte(fmt.Sprintf("idx:user_groups:%s:%s", group.CreatorID, group.ID))
	if err := r.db.Set(idxKey, []byte(group.ID)); err != nil {
		return fmt.Errorf("failed to create index: %w", err)
	}

	return nil
}

// GetByID retrieves a group by ID
func (r *GroupRepository) GetByID(id string) (*models.Group, error) {
	key := []byte(fmt.Sprintf("group:%s", id))
	data, err := r.db.Get(key)
	if err != nil {
		if err == badger.ErrKeyNotFound {
			return nil, fmt.Errorf("group not found")
		}
		return nil, fmt.Errorf("failed to get group: %w", err)
	}

	var group models.Group
	if err := json.Unmarshal(data, &group); err != nil {
		return nil, fmt.Errorf("failed to unmarshal group: %w", err)
	}

	return &group, nil
}

// Update updates an existing group
func (r *GroupRepository) Update(group *models.Group) error {
	// Check if group exists
	_, err := r.GetByID(group.ID)
	if err != nil {
		return err
	}

	data, err := json.Marshal(group)
	if err != nil {
		return fmt.Errorf("failed to marshal group: %w", err)
	}

	key := []byte(fmt.Sprintf("group:%s", group.ID))
	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to update group: %w", err)
	}

	return nil
}

// Delete removes a group
func (r *GroupRepository) Delete(id string) error {
	group, err := r.GetByID(id)
	if err != nil {
		return err
	}

	// Delete group record
	key := []byte(fmt.Sprintf("group:%s", id))
	if err := r.db.Delete(key); err != nil {
		return fmt.Errorf("failed to delete group: %w", err)
	}

	// Delete creator index
	idxKey := []byte(fmt.Sprintf("idx:user_groups:%s:%s", group.CreatorID, group.ID))
	if err := r.db.Delete(idxKey); err != nil {
		// Log but don't fail if index deletion fails
		fmt.Printf("Warning: failed to delete group index: %v\n", err)
	}

	return nil
}

// GetByCreator retrieves all groups created by a user
func (r *GroupRepository) GetByCreator(creatorID string) ([]*models.Group, error) {
	prefix := []byte(fmt.Sprintf("idx:user_groups:%s:", creatorID))
	groupIDs, err := r.db.GetByPrefix(prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to get group IDs: %w", err)
	}

	var groups []*models.Group
	for _, idData := range groupIDs {
		groupID := string(idData)
		group, err := r.GetByID(groupID)
		if err != nil {
			continue // Skip invalid groups
		}
		groups = append(groups, group)
	}

	return groups, nil
}

// GetByMember retrieves all groups where a user is a member
func (r *GroupRepository) GetByMember(userID string) ([]*models.Group, error) {
	// Get all groups and filter by membership
	results, err := r.db.GetByPrefix([]byte("group:"))
	if err != nil {
		return nil, fmt.Errorf("failed to get groups: %w", err)
	}

	var groups []*models.Group
	for _, data := range results {
		var group models.Group
		if err := json.Unmarshal(data, &group); err != nil {
			continue
		}

		// Check if user is in members list
		for _, memberID := range group.Members {
			if memberID == userID {
				groups = append(groups, &group)
				break
			}
		}
	}

	return groups, nil
}

// IsMember checks if a user is a member of a group
func (r *GroupRepository) IsMember(groupID, userID string) (bool, error) {
	group, err := r.GetByID(groupID)
	if err != nil {
		return false, err
	}

	for _, memberID := range group.Members {
		if memberID == userID {
			return true, nil
		}
	}

	return false, nil
}
