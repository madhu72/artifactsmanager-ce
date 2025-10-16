package repositories

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/dgraph-io/badger/v4"
	"github.com/madhu72/artifactsmanager/internal/db"
	"github.com/madhu72/artifactsmanager/internal/db/models"
)

type PermissionRepository struct {
	db *db.BadgerDB
}

func NewPermissionRepository(database *db.BadgerDB) *PermissionRepository {
	return &PermissionRepository{db: database}
}

// Create stores a new permission
func (r *PermissionRepository) Create(permission *models.ArtifactPermission) error {
	data, err := json.Marshal(permission)
	if err != nil {
		return fmt.Errorf("failed to marshal permission: %w", err)
	}

	key := []byte(fmt.Sprintf("perm:%s:%s", permission.ArtifactID, permission.ID))
	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to store permission: %w", err)
	}

	// Add to artifact permissions index
	indexKey := []byte(fmt.Sprintf("idx:artifact_perms:%s:%s", permission.ArtifactID, permission.ID))
	if err := r.db.Set(indexKey, []byte(permission.ID)); err != nil {
		return fmt.Errorf("failed to update permissions index: %w", err)
	}

	// Add to user permissions index
	userIndexKey := []byte(fmt.Sprintf("idx:user_perms:%s:%s", permission.UserID, permission.ID))
	if err := r.db.Set(userIndexKey, []byte(permission.ID)); err != nil {
		return fmt.Errorf("failed to update user permissions index: %w", err)
	}

	return nil
}

// GetByID retrieves a permission by ID
func (r *PermissionRepository) GetByID(artifactID, permissionID string) (*models.ArtifactPermission, error) {
	key := []byte(fmt.Sprintf("perm:%s:%s", artifactID, permissionID))
	data, err := r.db.Get(key)
	if err != nil {
		if err == badger.ErrKeyNotFound {
			return nil, fmt.Errorf("permission not found")
		}
		return nil, fmt.Errorf("failed to get permission: %w", err)
	}

	var permission models.ArtifactPermission
	if err := json.Unmarshal(data, &permission); err != nil {
		return nil, fmt.Errorf("failed to unmarshal permission: %w", err)
	}

	return &permission, nil
}

// GetByArtifact retrieves all permissions for an artifact
func (r *PermissionRepository) GetByArtifact(artifactID string) ([]*models.ArtifactPermission, error) {
	prefix := []byte(fmt.Sprintf("idx:artifact_perms:%s:", artifactID))
	results, err := r.db.GetByPrefix(prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to get artifact permissions: %w", err)
	}

	permissions := make([]*models.ArtifactPermission, 0)
	for _, permID := range results {
		permission, err := r.GetByID(artifactID, string(permID))
		if err != nil {
			continue
		}
		permissions = append(permissions, permission)
	}

	return permissions, nil
}

// GetByUser retrieves all permissions for a user
func (r *PermissionRepository) GetByUser(userID string) ([]*models.ArtifactPermission, error) {
	prefix := []byte(fmt.Sprintf("idx:user_perms:%s:", userID))
	results, err := r.db.GetByPrefix(prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to get user permissions: %w", err)
	}

	permissions := make([]*models.ArtifactPermission, 0)
	for _, permIDBytes := range results {
		permID := string(permIDBytes)
		// We need to find the artifact ID - scan all artifact permissions
		// This is less efficient but works with our key structure
		allPerms, _ := r.db.GetByPrefix([]byte("perm:"))
		for _, data := range allPerms {
			var perm models.ArtifactPermission
			if err := json.Unmarshal(data, &perm); err != nil {
				continue
			}
			if perm.ID == permID && perm.UserID == userID {
				permissions = append(permissions, &perm)
				break
			}
		}
	}

	return permissions, nil
}

// GetUserPermissionForArtifact gets specific permission for user on artifact
func (r *PermissionRepository) GetUserPermissionForArtifact(artifactID, userID string) (*models.ArtifactPermission, error) {
	prefix := []byte(fmt.Sprintf("perm:%s:", artifactID))
	results, err := r.db.GetByPrefix(prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to get permissions: %w", err)
	}

	for _, data := range results {
		var permission models.ArtifactPermission
		if err := json.Unmarshal(data, &permission); err != nil {
			continue
		}
		if permission.UserID == userID {
			// Check if permission is expired
			if permission.ExpiresAt != nil && permission.ExpiresAt.Before(time.Now()) {
				continue
			}
			return &permission, nil
		}
	}

	return nil, fmt.Errorf("permission not found")
}

// Delete removes a permission
func (r *PermissionRepository) Delete(artifactID, permissionID string) error {
	permission, err := r.GetByID(artifactID, permissionID)
	if err != nil {
		return err
	}

	// Delete permission record
	key := []byte(fmt.Sprintf("perm:%s:%s", artifactID, permissionID))
	if err := r.db.Delete(key); err != nil {
		return fmt.Errorf("failed to delete permission: %w", err)
	}

	// Delete from artifact permissions index
	indexKey := []byte(fmt.Sprintf("idx:artifact_perms:%s:%s", artifactID, permissionID))
	if err := r.db.Delete(indexKey); err != nil {
		return fmt.Errorf("failed to delete permissions index: %w", err)
	}

	// Delete from user permissions index
	userIndexKey := []byte(fmt.Sprintf("idx:user_perms:%s:%s", permission.UserID, permissionID))
	if err := r.db.Delete(userIndexKey); err != nil {
		return fmt.Errorf("failed to delete user permissions index: %w", err)
	}

	return nil
}

// DeleteByArtifact removes all permissions for an artifact
func (r *PermissionRepository) DeleteByArtifact(artifactID string) error {
	permissions, err := r.GetByArtifact(artifactID)
	if err != nil {
		return err
	}

	for _, permission := range permissions {
		if err := r.Delete(artifactID, permission.ID); err != nil {
			return err
		}
	}

	return nil
}

// Update updates an existing permission
func (r *PermissionRepository) Update(permission *models.ArtifactPermission) error {
	data, err := json.Marshal(permission)
	if err != nil {
		return fmt.Errorf("failed to marshal permission: %w", err)
	}

	key := []byte(fmt.Sprintf("perm:%s:%s", permission.ArtifactID, permission.ID))
	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to update permission: %w", err)
	}

	return nil
}
