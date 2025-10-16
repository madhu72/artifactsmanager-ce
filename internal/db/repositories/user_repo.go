package repositories

import (
	"encoding/json"
	"fmt"

	"github.com/dgraph-io/badger/v4"
	"github.com/madhu72/artifactsmanager-ce/internal/db"
	"github.com/madhu72/artifactsmanager-core/models"
)

type UserRepository struct {
	db *db.BadgerDB
}

func NewUserRepository(database *db.BadgerDB) *UserRepository {
	return &UserRepository{db: database}
}

// Create stores a new user
func (r *UserRepository) Create(user *models.User) error {
	// Create a storage-safe version that includes password hash
	storageUser := struct {
		*models.User
		PasswordHash string `json:"password_hash"`
	}{
		User:         user,
		PasswordHash: user.PasswordHash,
	}

	data, err := json.Marshal(storageUser)
	if err != nil {
		return fmt.Errorf("failed to marshal user: %w", err)
	}

	// Check if username already exists
	exists, err := r.GetByUsername(user.Username)
	if err == nil && exists != nil {
		return fmt.Errorf("username already exists")
	}

	// Store user by ID
	userKey := []byte(fmt.Sprintf("user:%s", user.ID))
	if err := r.db.Set(userKey, data); err != nil {
		return fmt.Errorf("failed to store user: %w", err)
	}

	// Store username -> ID mapping for quick lookup
	authKey := []byte(fmt.Sprintf("auth:%s", user.Username))
	if err := r.db.Set(authKey, []byte(user.ID)); err != nil {
		return fmt.Errorf("failed to store auth mapping: %w", err)
	}

	return nil
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(id string) (*models.User, error) {
	key := []byte(fmt.Sprintf("user:%s", id))
	data, err := r.db.Get(key)
	if err != nil {
		if err == badger.ErrKeyNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Unmarshal into a temporary struct that includes password_hash
	var storageUser struct {
		models.User
		PasswordHash string `json:"password_hash"`
	}
	if err := json.Unmarshal(data, &storageUser); err != nil {
		return nil, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	// Copy password hash to the user object
	storageUser.User.PasswordHash = storageUser.PasswordHash
	return &storageUser.User, nil
}

// GetByUsername retrieves a user by username
func (r *UserRepository) GetByUsername(username string) (*models.User, error) {
	// First get the user ID from auth mapping
	authKey := []byte(fmt.Sprintf("auth:%s", username))
	userID, err := r.db.Get(authKey)
	if err != nil {
		if err == badger.ErrKeyNotFound {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get auth mapping: %w", err)
	}

	// Then get the user by ID
	return r.GetByID(string(userID))
}

// Update updates an existing user
func (r *UserRepository) Update(user *models.User) error {
	// Check if user exists
	_, err := r.GetByID(user.ID)
	if err != nil {
		return err
	}

	// Create a storage-safe version that includes password hash
	storageUser := struct {
		*models.User
		PasswordHash string `json:"password_hash"`
	}{
		User:         user,
		PasswordHash: user.PasswordHash,
	}

	data, err := json.Marshal(storageUser)
	if err != nil {
		return fmt.Errorf("failed to marshal user: %w", err)
	}

	key := []byte(fmt.Sprintf("user:%s", user.ID))
	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

// Delete removes a user
func (r *UserRepository) Delete(id string) error {
	user, err := r.GetByID(id)
	if err != nil {
		return err
	}

	// Delete user record
	userKey := []byte(fmt.Sprintf("user:%s", id))
	if err := r.db.Delete(userKey); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	// Delete auth mapping
	authKey := []byte(fmt.Sprintf("auth:%s", user.Username))
	if err := r.db.Delete(authKey); err != nil {
		return fmt.Errorf("failed to delete auth mapping: %w", err)
	}

	return nil
}

// GetByEmail retrieves a user by email
func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	// Get all users with "user:" prefix
	results, err := r.db.GetByPrefix([]byte("user:"))
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	for _, data := range results {
		var storageUser struct {
			models.User
			PasswordHash string `json:"password_hash"`
		}
		if err := json.Unmarshal(data, &storageUser); err != nil {
			continue
		}
		if storageUser.User.Email == email {
			// Copy password hash to the user object
			storageUser.User.PasswordHash = storageUser.PasswordHash
			return &storageUser.User, nil
		}
	}

	return nil, fmt.Errorf("user not found")
}

// List retrieves users with pagination
func (r *UserRepository) List(limit, offset int) ([]*models.User, error) {
	// Get all users with "user:" prefix
	results, err := r.db.GetByPrefix([]byte("user:"))
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}

	var users []*models.User
	for _, data := range results {
		var storageUser struct {
			models.User
			PasswordHash string `json:"password_hash"`
		}
		if err := json.Unmarshal(data, &storageUser); err != nil {
			continue
		}
		// Copy password hash to the user object
		storageUser.User.PasswordHash = storageUser.PasswordHash
		users = append(users, &storageUser.User)
	}

	// Apply pagination
	if offset >= len(users) {
		return []*models.User{}, nil
	}

	end := offset + limit
	if end > len(users) {
		end = len(users)
	}

	return users[offset:end], nil
}
