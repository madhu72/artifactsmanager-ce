package repositories

import (
	"encoding/json"
	"fmt"

	"github.com/dgraph-io/badger/v4"
	"github.com/madhu72/artifactsmanager/internal/db"
	"github.com/madhu72/artifactsmanager/internal/db/models"
)

type BlockchainRepository struct {
	db *db.BadgerDB
}

func NewBlockchainRepository(database *db.BadgerDB) *BlockchainRepository {
	return &BlockchainRepository{db: database}
}

// AddBlock adds a new block to an artifact's blockchain
func (r *BlockchainRepository) AddBlock(artifactID string, block *models.Block) error {
	data, err := json.Marshal(block)
	if err != nil {
		return fmt.Errorf("failed to marshal block: %w", err)
	}

	key := []byte(fmt.Sprintf("chain:%s:%d", artifactID, block.Index))
	if err := r.db.Set(key, data); err != nil {
		return fmt.Errorf("failed to store block: %w", err)
	}

	// Update chain metadata
	metaKey := []byte(fmt.Sprintf("idx:artifact_chain:%s", artifactID))
	chainMeta := map[string]interface{}{
		"artifact_id":  artifactID,
		"latest_index": block.Index,
		"block_count":  block.Index + 1,
	}
	metaData, err := json.Marshal(chainMeta)
	if err != nil {
		return fmt.Errorf("failed to marshal chain metadata: %w", err)
	}
	if err := r.db.Set(metaKey, metaData); err != nil {
		return fmt.Errorf("failed to update chain metadata: %w", err)
	}

	return nil
}

// GetBlock retrieves a specific block from a blockchain
func (r *BlockchainRepository) GetBlock(artifactID string, index int64) (*models.Block, error) {
	key := []byte(fmt.Sprintf("chain:%s:%d", artifactID, index))
	data, err := r.db.Get(key)
	if err != nil {
		if err == badger.ErrKeyNotFound {
			return nil, fmt.Errorf("block not found")
		}
		return nil, fmt.Errorf("failed to get block: %w", err)
	}

	var block models.Block
	if err := json.Unmarshal(data, &block); err != nil {
		return nil, fmt.Errorf("failed to unmarshal block: %w", err)
	}

	return &block, nil
}

// GetChain retrieves the entire blockchain for an artifact
func (r *BlockchainRepository) GetChain(artifactID string) (*models.Blockchain, error) {
	prefix := []byte(fmt.Sprintf("chain:%s:", artifactID))
	results, err := r.db.GetByPrefix(prefix)
	if err != nil {
		return nil, fmt.Errorf("failed to get blockchain: %w", err)
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("blockchain not found")
	}

	blocks := make([]*models.Block, 0, len(results))
	for _, data := range results {
		var block models.Block
		if err := json.Unmarshal(data, &block); err != nil {
			continue
		}
		blocks = append(blocks, &block)
	}

	// Sort blocks by index (should already be sorted by key)
	blockchain := &models.Blockchain{
		ArtifactID: artifactID,
		Blocks:     blocks,
		Difficulty: 2, // Default difficulty
	}

	return blockchain, nil
}

// GetLatestBlock retrieves the most recent block in an artifact's chain
func (r *BlockchainRepository) GetLatestBlock(artifactID string) (*models.Block, error) {
	// Get chain metadata to find latest index
	metaKey := []byte(fmt.Sprintf("idx:artifact_chain:%s", artifactID))
	metaData, err := r.db.Get(metaKey)
	if err != nil {
		if err == badger.ErrKeyNotFound {
			return nil, fmt.Errorf("blockchain not found")
		}
		return nil, fmt.Errorf("failed to get chain metadata: %w", err)
	}

	var chainMeta map[string]interface{}
	if err := json.Unmarshal(metaData, &chainMeta); err != nil {
		return nil, fmt.Errorf("failed to unmarshal chain metadata: %w", err)
	}

	latestIndex := int64(chainMeta["latest_index"].(float64))
	return r.GetBlock(artifactID, latestIndex)
}

// DeleteChain removes an entire blockchain (cascade delete with artifact)
func (r *BlockchainRepository) DeleteChain(artifactID string) error {
	prefix := []byte(fmt.Sprintf("chain:%s:", artifactID))
	results, err := r.db.GetByPrefix(prefix)
	if err != nil {
		return fmt.Errorf("failed to get blockchain: %w", err)
	}

	// Delete all blocks
	for key := range results {
		if err := r.db.Delete([]byte(key)); err != nil {
			return fmt.Errorf("failed to delete block: %w", err)
		}
	}

	// Delete chain metadata
	metaKey := []byte(fmt.Sprintf("idx:artifact_chain:%s", artifactID))
	if err := r.db.Delete(metaKey); err != nil {
		return fmt.Errorf("failed to delete chain metadata: %w", err)
	}

	return nil
}

// SaveBlockchain saves/updates an entire blockchain
func (r *BlockchainRepository) SaveBlockchain(blockchain *models.Blockchain) error {
	// Save all blocks
	for _, block := range blockchain.Blocks {
		if err := r.AddBlock(blockchain.ArtifactID, block); err != nil {
			return fmt.Errorf("failed to save block: %w", err)
		}
	}

	// Save blockchain metadata including difficulty and pending blocks
	metaKey := []byte(fmt.Sprintf("blockchain_meta:%s", blockchain.ArtifactID))
	metaData, err := json.Marshal(blockchain)
	if err != nil {
		return fmt.Errorf("failed to marshal blockchain metadata: %w", err)
	}
	if err := r.db.Set(metaKey, metaData); err != nil {
		return fmt.Errorf("failed to save blockchain metadata: %w", err)
	}

	return nil
}

// GetBlockchain retrieves the full blockchain (alias for GetChain)
func (r *BlockchainRepository) GetBlockchain(artifactID string) (*models.Blockchain, error) {
	// Try to get full metadata first
	metaKey := []byte(fmt.Sprintf("blockchain_meta:%s", artifactID))
	metaData, err := r.db.Get(metaKey)
	if err == nil {
		var blockchain models.Blockchain
		if err := json.Unmarshal(metaData, &blockchain); err == nil {
			return &blockchain, nil
		}
	}

	// Fallback to GetChain if metadata not found
	return r.GetChain(artifactID)
}
