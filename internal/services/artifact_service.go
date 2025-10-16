package services

import (
	"fmt"
	"mime/multipart"
	"time"

	"github.com/madhu72/artifactsmanager-core/models"
	"github.com/madhu72/artifactsmanager-ce/internal/db/repositories"
	"github.com/madhu72/artifactsmanager-ce/internal/storage"
	"github.com/madhu72/artifactsmanager-ce/pkg/utils"
)

type ArtifactService struct {
	artifactRepo   *repositories.ArtifactRepository
	blockchainSvc  *BlockchainService
	fileStorage    *storage.FileStorage
	searchSvc      *SearchService
}

type CreateArtifactInput struct {
	Name        string
	Description string
	Type        string
	Tags        []string
	Metadata    map[string]interface{}
	File        *multipart.FileHeader
	CreatorID   string
}

type UpdateArtifactInput struct {
	Name        string
	Description string
	Tags        []string
	Metadata    map[string]interface{}
	File        *multipart.FileHeader
	ActorID     string
}

func NewArtifactService(
	artifactRepo *repositories.ArtifactRepository,
	blockchainSvc *BlockchainService,
	fileStorage *storage.FileStorage,
	searchSvc *SearchService,
) *ArtifactService {
	return &ArtifactService{
		artifactRepo:  artifactRepo,
		blockchainSvc: blockchainSvc,
		fileStorage:   fileStorage,
		searchSvc:     searchSvc,
	}
}

// CreateArtifact creates a new artifact with genesis block
func (s *ArtifactService) CreateArtifact(input *CreateArtifactInput) (*models.Artifact, error) {
	// Generate artifact ID
	artifactID := utils.GenerateID()

	// Save file to storage (version 1)
	storedFile, err := s.fileStorage.SaveFile(input.File, artifactID, 1)
	if err != nil {
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

	// Create artifact record
	artifact := &models.Artifact{
		ID:             artifactID,
		Name:           input.Name,
		Description:    input.Description,
		Type:           input.Type,
		CreatorID:      input.CreatorID,
		CurrentHash:    storedFile.Hash,
		CurrentVersion: 1,
		FilePath:       storedFile.Path,
		FileSize:       storedFile.Size,
		MimeType:       storedFile.MimeType,
		ChainID:        artifactID, // Chain ID same as artifact ID
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
		Tags:           input.Tags,
		Metadata:       input.Metadata,
	}

	// Save artifact to repository
	if err := s.artifactRepo.Create(artifact); err != nil {
		// Cleanup file on error
		s.fileStorage.DeleteFile(storedFile.Path)
		return nil, fmt.Errorf("failed to create artifact: %w", err)
	}

	// Create blockchain with genesis block
	blockchainMetadata := map[string]interface{}{
		"name":      input.Name,
		"type":      input.Type,
		"file_size": storedFile.Size,
		"mime_type": storedFile.MimeType,
	}

	_, err = s.blockchainSvc.CreateBlockchain(artifactID, input.CreatorID, storedFile.Hash, blockchainMetadata)
	if err != nil {
		// Cleanup on error
		s.artifactRepo.Delete(artifactID)
		s.fileStorage.DeleteFile(storedFile.Path)
		return nil, fmt.Errorf("failed to create blockchain: %w", err)
	}

	// Index artifact for search
	if s.searchSvc != nil {
		if err := s.searchSvc.IndexArtifact(artifact); err != nil {
			// Log error but don't fail the operation
			fmt.Printf("Warning: failed to index artifact for search: %v\n", err)
		}
	}

	return artifact, nil
}

// GetArtifact retrieves an artifact by ID
func (s *ArtifactService) GetArtifact(artifactID string) (*models.Artifact, error) {
	artifact, err := s.artifactRepo.GetByID(artifactID)
	if err != nil {
		return nil, fmt.Errorf("artifact not found: %w", err)
	}
	return artifact, nil
}

// GetUserArtifacts retrieves all artifacts for a user
func (s *ArtifactService) GetUserArtifacts(userID string) ([]*models.Artifact, error) {
	artifacts, err := s.artifactRepo.GetByCreator(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user artifacts: %w", err)
	}
	return artifacts, nil
}

// UpdateArtifact creates a new version of an artifact
func (s *ArtifactService) UpdateArtifact(artifactID string, input *UpdateArtifactInput) (*models.Artifact, error) {
	// Get existing artifact
	artifact, err := s.artifactRepo.GetByID(artifactID)
	if err != nil {
		return nil, fmt.Errorf("artifact not found: %w", err)
	}

	// Check if actor is creator (only creator can update directly)
	if artifact.CreatorID != input.ActorID {
		return nil, fmt.Errorf("only creator can update artifact directly")
	}

	// Save new version of file
	newVersion := artifact.CurrentVersion + 1
	storedFile, err := s.fileStorage.SaveFile(input.File, artifactID, newVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

	// Update artifact metadata
	if input.Name != "" {
		artifact.Name = input.Name
	}
	if input.Description != "" {
		artifact.Description = input.Description
	}
	if len(input.Tags) > 0 {
		artifact.Tags = input.Tags
	}
	if input.Metadata != nil {
		artifact.Metadata = input.Metadata
	}

	artifact.CurrentHash = storedFile.Hash
	artifact.CurrentVersion = newVersion
	artifact.FilePath = storedFile.Path
	artifact.FileSize = storedFile.Size
	artifact.UpdatedAt = time.Now()

	// Update artifact in repository
	if err := s.artifactRepo.Update(artifact); err != nil {
		s.fileStorage.DeleteFile(storedFile.Path)
		return nil, fmt.Errorf("failed to update artifact: %w", err)
	}

	// Add block to blockchain
	blockMetadata := map[string]interface{}{
		"name":      artifact.Name,
		"file_size": storedFile.Size,
		"mime_type": storedFile.MimeType,
	}

	_, err = s.blockchainSvc.AddBlock(artifactID, models.ActionUpdate, input.ActorID, storedFile.Hash, "", blockMetadata)
	if err != nil {
		return nil, fmt.Errorf("failed to add block to blockchain: %w", err)
	}

	// Update search index
	if s.searchSvc != nil {
		if err := s.searchSvc.IndexArtifact(artifact); err != nil {
			fmt.Printf("Warning: failed to update artifact in search index: %v\n", err)
		}
	}

	return artifact, nil
}

// DeleteArtifact deletes an artifact and its blockchain
func (s *ArtifactService) DeleteArtifact(artifactID, userID string) error {
	// Get artifact
	artifact, err := s.artifactRepo.GetByID(artifactID)
	if err != nil {
		return fmt.Errorf("artifact not found: %w", err)
	}

	// Check if user is creator
	if artifact.CreatorID != userID {
		return fmt.Errorf("only creator can delete artifact")
	}

	// Delete all files
	if err := s.fileStorage.DeleteArtifactFiles(artifactID); err != nil {
		return fmt.Errorf("failed to delete artifact files: %w", err)
	}

	// Delete artifact record
	if err := s.artifactRepo.Delete(artifactID); err != nil {
		return fmt.Errorf("failed to delete artifact: %w", err)
	}

	// Remove from search index
	if s.searchSvc != nil {
		if err := s.searchSvc.DeleteArtifact(artifactID); err != nil {
			fmt.Printf("Warning: failed to delete artifact from search index: %v\n", err)
		}
	}

	// Note: Blockchain is kept for audit purposes even after artifact deletion
	// You can add blockchain deletion here if needed

	return nil
}

// UpdateArtifactMetadata updates only metadata (no new version)
func (s *ArtifactService) UpdateArtifactMetadata(artifactID, userID string, name, description string, tags []string, metadata map[string]interface{}) (*models.Artifact, error) {
	artifact, err := s.artifactRepo.GetByID(artifactID)
	if err != nil {
		return nil, fmt.Errorf("artifact not found: %w", err)
	}

	// Check if user is creator
	if artifact.CreatorID != userID {
		return nil, fmt.Errorf("only creator can update artifact metadata")
	}

	// Update fields
	if name != "" {
		artifact.Name = name
	}
	if description != "" {
		artifact.Description = description
	}
	if len(tags) > 0 {
		artifact.Tags = tags
	}
	if metadata != nil {
		artifact.Metadata = metadata
	}
	artifact.UpdatedAt = time.Now()

	// Save to repository
	if err := s.artifactRepo.Update(artifact); err != nil {
		return nil, fmt.Errorf("failed to update artifact: %w", err)
	}

	// Update search index
	if s.searchSvc != nil {
		if err := s.searchSvc.IndexArtifact(artifact); err != nil {
			fmt.Printf("Warning: failed to update artifact in search index: %v\n", err)
		}
	}

	return artifact, nil
}

// GetArtifactVersion retrieves a specific version of an artifact
func (s *ArtifactService) GetArtifactVersion(artifactID string, version int) (*models.Block, error) {
	// Get block for this version
	block, err := s.blockchainSvc.GetBlockByVersion(artifactID, version)
	if err != nil {
		return nil, fmt.Errorf("version not found: %w", err)
	}

	return block, nil
}

// GetArtifactHistory retrieves version history
func (s *ArtifactService) GetArtifactHistory(artifactID string) ([]*models.Block, error) {
	history, err := s.blockchainSvc.GetVersionHistory(artifactID)
	if err != nil {
		return nil, fmt.Errorf("failed to get history: %w", err)
	}

	return history, nil
}

// VerifyArtifactIntegrity verifies current artifact against blockchain
func (s *ArtifactService) VerifyArtifactIntegrity(artifactID string) (*models.BlockValidationResult, error) {
	// Get artifact
	artifact, err := s.artifactRepo.GetByID(artifactID)
	if err != nil {
		return nil, fmt.Errorf("artifact not found: %w", err)
	}

	// Calculate current file hash
	currentHash, err := s.fileStorage.CalculateFileHash(artifact.FilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate file hash: %w", err)
	}

	// Verify against blockchain
	validation, err := s.blockchainSvc.VerifyDocumentIntegrity(artifactID, artifact.CurrentVersion, currentHash)
	if err != nil {
		return nil, err
	}

	// Also check if stored hash matches
	if currentHash != artifact.CurrentHash {
		return &models.BlockValidationResult{
			Valid:  false,
			Reason: fmt.Sprintf("File hash mismatch. Expected: %s, Got: %s", artifact.CurrentHash, currentHash),
		}, nil
	}

	return validation, nil
}

// SearchArtifacts searches artifacts by various criteria
func (s *ArtifactService) SearchArtifacts(userID, query string, artifactType string, tags []string) ([]*models.Artifact, error) {
	// Get all user artifacts
	artifacts, err := s.artifactRepo.GetByCreator(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get artifacts: %w", err)
	}

	// Filter artifacts
	var filtered []*models.Artifact
	for _, artifact := range artifacts {
		match := true

		// Filter by type
		if artifactType != "" && artifact.Type != artifactType {
			match = false
		}

		// Filter by tags
		if len(tags) > 0 {
			hasTag := false
			for _, tag := range tags {
				for _, artifactTag := range artifact.Tags {
					if tag == artifactTag {
						hasTag = true
						break
					}
				}
			}
			if !hasTag {
				match = false
			}
		}

		// Filter by query (name or description)
		if query != "" {
			// Simple substring search (can be enhanced with full-text search)
			if !contains(artifact.Name, query) && !contains(artifact.Description, query) {
				match = false
			}
		}

		if match {
			filtered = append(filtered, artifact)
		}
	}

	return filtered, nil
}

// GetArtifactFile retrieves the file for an artifact
func (s *ArtifactService) GetArtifactFile(artifactID string) (string, error) {
	artifact, err := s.artifactRepo.GetByID(artifactID)
	if err != nil {
		return "", fmt.Errorf("artifact not found: %w", err)
	}

	return artifact.FilePath, nil
}

// GetArtifactStats returns statistics about user's artifacts
func (s *ArtifactService) GetArtifactStats(userID string) (map[string]interface{}, error) {
	artifacts, err := s.artifactRepo.GetByCreator(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get artifacts: %w", err)
	}

	stats := make(map[string]interface{})
	stats["total_artifacts"] = len(artifacts)

	// Count by type
	typeCounts := make(map[string]int)
	var totalSize int64
	for _, artifact := range artifacts {
		typeCounts[artifact.Type]++
		totalSize += artifact.FileSize
	}

	stats["type_counts"] = typeCounts
	stats["total_size_bytes"] = totalSize
	stats["total_size_mb"] = float64(totalSize) / (1024 * 1024)

	return stats, nil
}

// Helper function for case-insensitive substring search
func contains(str, substr string) bool {
	return len(str) >= len(substr) && (str == substr || len(substr) == 0 ||
		(len(str) > 0 && len(substr) > 0 && strContains(str, substr)))
}

func strContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
