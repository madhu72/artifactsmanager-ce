# Blockchain Storage Architecture

This document describes how blockchain blocks are stored and managed in the Artifact Manager system.

## Overview

The Artifact Manager uses a blockchain-based version control system to ensure document authenticity, ownership, and tamper-proof version tracking. Each artifact has its own blockchain that records all changes, shares, and amendments throughout its lifecycle.

## Storage Backend: BadgerDB

Blockchain blocks are stored in **BadgerDB**, a fast embedded key-value database written in Go.

### Storage Location
```
./data/badger/
```

Configured in `configs/config.yaml`:
```yaml
database:
  badger_path: ./data/badger

blockchain:
  difficulty: 2
  enable_mining: false
```

## Block Structure

Each block in the blockchain contains the following information:

```go
type Block struct {
    Index         int64               // Block number in chain (0 = genesis)
    Timestamp     int64               // Unix timestamp of block creation
    PreviousHash  string              // Hash of previous block (links blocks)
    Hash          string              // Current block hash (SHA-256)
    Nonce         int64               // Proof of work nonce (if mining enabled)

    // Artifact-specific data
    ArtifactID    string              // Unique artifact identifier
    DocumentHash  string              // SHA-256 checksum of document
    Version       int                 // Version number
    Action        string              // CREATE, UPDATE, SHARE, COMMENT

    // Ownership & Authorization
    CreatorID     string              // Original creator user ID
    ActorID       string              // User who performed this action
    Signature     string              // Digital signature of actor

    // Additional data
    Metadata      map[string]interface{} // Extra metadata
    ApprovalHash  string              // Hash of approval for amendments
}
```

## Storage Key Structure

### 1. Individual Block Storage
Each block is stored with a unique key in BadgerDB:

```
Key Format: chain:{artifact_id}:{block_index}

Examples:
  chain:artifact-123:0  → Genesis block
  chain:artifact-123:1  → Second block
  chain:artifact-123:2  → Third block
```

**Implementation**: `internal/db/repositories/blockchain_repo.go:27`
```go
key := []byte(fmt.Sprintf("chain:%s:%d", artifactID, block.Index))
```

### 2. Chain Metadata
Each artifact's blockchain maintains metadata for quick access:

```
Key Format: idx:artifact_chain:{artifact_id}

Stores:
  - artifact_id: Artifact identifier
  - latest_index: Index of most recent block
  - block_count: Total number of blocks
```

**Implementation**: `internal/db/repositories/blockchain_repo.go:33`
```go
metaKey := []byte(fmt.Sprintf("idx:artifact_chain:%s", artifactID))
chainMeta := map[string]interface{}{
    "artifact_id":  artifactID,
    "latest_index": block.Index,
    "block_count":  block.Index + 1,
}
```

### 3. Blockchain Full Metadata
Complete blockchain information including difficulty and pending blocks:

```
Key Format: blockchain_meta:{artifact_id}

Stores: Complete Blockchain object
  - Blocks: Array of all blocks
  - Difficulty: Mining difficulty level
  - PendingBlocks: Blocks awaiting approval
  - ArtifactID: Associated artifact
```

**Implementation**: `internal/db/repositories/blockchain_repo.go:155`
```go
metaKey := []byte(fmt.Sprintf("blockchain_meta:%s", artifactID))
```

## BadgerDB File Structure

BadgerDB uses an LSM (Log-Structured Merge) tree architecture:

```
data/badger/
├── *.sst            # Sorted String Tables (indexed key-value pairs)
│   ├── 000012.sst   # Immutable sorted files
│   ├── 000013.sst
│   ├── 000014.sst
│   └── ...
├── *.vlog           # Value logs (stores larger values)
│   ├── 000020.vlog
│   └── 000021.vlog  # Can grow to 2GB
├── *.mem            # In-memory write-ahead log
│   └── 00021.mem    # 128MB memory table
├── DISCARD          # Garbage collection metadata
├── KEYREGISTRY      # Encryption key registry
├── LOCK             # Database lock file (prevents concurrent access)
└── MANIFEST         # Database manifest (tracks all files)
```

### File Types Explained

1. **SST Files (.sst)**: Sorted String Tables
   - Immutable files containing sorted key-value pairs
   - Created when memory table is full
   - Provide fast lookups using binary search

2. **Value Logs (.vlog)**:
   - Store large values separately from keys
   - Can grow up to 2GB per file
   - Reduce write amplification

3. **Memory Tables (.mem)**:
   - Write-ahead log in memory
   - Flushed to disk as SST files
   - Typically 128MB in size

## Data Serialization

Blocks are serialized to JSON before storage:

```go
// Storing a block
data, err := json.Marshal(block)
if err := r.db.Set(key, data); err != nil {
    return fmt.Errorf("failed to store block: %w", err)
}

// Retrieving a block
data, err := r.db.Get(key)
var block models.Block
if err := json.Unmarshal(data, &block); err != nil {
    return fmt.Errorf("failed to unmarshal block: %w", err)
}
```

## Blockchain Operations

### Creating a Genesis Block

When an artifact is created, a genesis block (block 0) is automatically generated:

```go
// internal/blockchain/block.go
func CreateGenesisBlock(artifactID, creatorID, documentHash string, metadata map[string]interface{}) *Block {
    block := &Block{
        Index:        0,
        Timestamp:    time.Now().Unix(),
        PreviousHash: "0",
        ArtifactID:   artifactID,
        DocumentHash: documentHash,
        Version:      1,
        Action:       models.ActionCreate,
        CreatorID:    creatorID,
        ActorID:      creatorID,
        Metadata:     metadata,
    }

    block.Hash = CalculateHash(block)
    return block
}
```

### Adding a New Block

When an artifact is updated, shared, or commented on:

```go
// internal/blockchain/chain.go
func AddBlock(bc *Blockchain, action, actorID, documentHash, approvalHash string, metadata map[string]interface{}) (*Block, error) {
    prevBlock := bc.Blocks[len(bc.Blocks)-1]
    newBlock := CreateBlock(prevBlock, action, actorID, documentHash, approvalHash, metadata)

    // Apply mining if difficulty is set
    if bc.Difficulty > 0 {
        MineBlock(newBlock, bc.Difficulty)
    }

    // Validate the new block
    validation := ValidateBlock(newBlock, prevBlock)
    if !validation.Valid {
        return nil, fmt.Errorf("block validation failed: %s", validation.Reason)
    }

    bc.Blocks = append(bc.Blocks, newBlock)
    return newBlock, nil
}
```

### Retrieving Blocks

**Get Single Block**:
```go
// By index
block, err := blockchainRepo.GetBlock(artifactID, 0) // Genesis block

// By version
block, err := GetBlockByVersion(blockchain, 2) // Version 2
```

**Get Full Chain**:
```go
blockchain, err := blockchainRepo.GetChain(artifactID)
// Returns all blocks for the artifact
```

**Get Latest Block**:
```go
latestBlock, err := blockchainRepo.GetLatestBlock(artifactID)
```

### Validating Blocks

Each block is validated against the previous block:

```go
// internal/blockchain/validation.go
func ValidateBlock(block *Block, prevBlock *Block) *BlockValidationResult {
    // Genesis block validation
    if prevBlock == nil {
        if block.Index != 0 {
            return &BlockValidationResult{Valid: false, Reason: "Genesis block must have index 0"}
        }
        if block.PreviousHash != "0" {
            return &BlockValidationResult{Valid: false, Reason: "Genesis block must have previous hash '0'"}
        }
        // Validate hash
        calculatedHash := CalculateHash(block)
        if block.Hash != calculatedHash {
            return &BlockValidationResult{Valid: false, Reason: "Invalid block hash"}
        }
        return &BlockValidationResult{Valid: true}
    }

    // Validate index
    if block.Index != prevBlock.Index+1 {
        return &BlockValidationResult{Valid: false, Reason: "Invalid block index"}
    }

    // Validate previous hash
    if block.PreviousHash != prevBlock.Hash {
        return &BlockValidationResult{Valid: false, Reason: "Invalid previous hash"}
    }

    // Validate timestamp
    if block.Timestamp <= prevBlock.Timestamp {
        return &BlockValidationResult{Valid: false, Reason: "Block timestamp must be after previous block"}
    }

    // Validate hash
    calculatedHash := CalculateHash(block)
    if block.Hash != calculatedHash {
        return &BlockValidationResult{Valid: false, Reason: "Invalid block hash"}
    }

    return &BlockValidationResult{Valid: true}
}
```

### Validating Entire Chain

```go
func ValidateChain(bc *Blockchain) *BlockValidationResult {
    if len(bc.Blocks) == 0 {
        return &BlockValidationResult{Valid: false, Reason: "Blockchain is empty"}
    }

    // Validate genesis block
    genesisBlock := bc.Blocks[0]
    validation := ValidateBlock(genesisBlock, nil)
    if !validation.Valid {
        return validation
    }

    // Validate subsequent blocks
    for i := 1; i < len(bc.Blocks); i++ {
        currentBlock := bc.Blocks[i]
        prevBlock := bc.Blocks[i-1]

        validation := ValidateBlock(currentBlock, prevBlock)
        if !validation.Valid {
            validation.Reason = fmt.Sprintf("Block %d validation failed: %s", i, validation.Reason)
            return validation
        }
    }

    return &BlockValidationResult{Valid: true}
}
```

## Block Actions

Different types of actions that create new blocks:

| Action | Description | Version Increment |
|--------|-------------|-------------------|
| `CREATE` | Genesis block when artifact is created | Sets version to 1 |
| `UPDATE` | Amendment approved, artifact updated | Increments version |
| `SHARE` | Artifact shared with user/group | No change |
| `COMMENT` | Comment added to artifact | No change |

## Proof of Work (Optional)

If mining is enabled (`blockchain.difficulty > 0`), blocks must find a nonce that satisfies the difficulty:

```go
// internal/blockchain/mining.go
func MineBlock(block *Block, difficulty int) {
    target := strings.Repeat("0", difficulty)
    nonce := int64(0)

    for {
        block.Nonce = nonce
        hash := CalculateHash(block)

        if strings.HasPrefix(hash, target) {
            block.Hash = hash
            return
        }

        nonce++
    }
}
```

**Current Configuration**: `difficulty: 2`, `enable_mining: false`

## Hash Calculation

Blocks are hashed using SHA-256:

```go
// internal/blockchain/block.go
func CalculateHash(block *Block) string {
    record := fmt.Sprintf("%d%d%s%s%s%d%s",
        block.Index,
        block.Timestamp,
        block.PreviousHash,
        block.DocumentHash,
        block.ArtifactID,
        block.Nonce,
        block.ActorID,
    )

    h := sha256.New()
    h.Write([]byte(record))
    hashed := h.Sum(nil)
    return hex.EncodeToString(hashed)
}
```

## Pending Blocks (Amendment Workflow)

When a collaborator proposes an amendment, a pending block is created:

```go
// Add pending block (not yet on chain)
AddPendingBlock(blockchain, proposedBlock)

// If creator approves
approvedBlock, err := ApprovePendingBlock(blockchain, 0) // Index in pending array

// If creator rejects
err := RemovePendingBlock(blockchain, 0) // Remove from pending
```

## Blockchain Statistics

Get comprehensive statistics about a blockchain:

```go
stats := GetChainStats(blockchain)
// Returns:
// {
//   "artifact_id": "artifact-123",
//   "total_blocks": 5,
//   "current_version": 3,
//   "difficulty": 2,
//   "pending_blocks": 1,
//   "action_counts": {
//     "CREATE": 1,
//     "UPDATE": 2,
//     "SHARE": 1,
//     "COMMENT": 1
//   },
//   "latest_block_index": 4,
//   "latest_block_hash": "00a1b2c3...",
//   "latest_block_timestamp": 1729123456
// }
```

## API Endpoints

### Get Blockchain for Artifact
```
GET /api/artifacts/:id/chain
```

Returns complete blockchain with all blocks.

### Verify Blockchain Integrity
```
GET /api/blockchain/verify/:artifact_id
```

Validates entire chain and returns validation result.

### Get Blockchain Statistics
```
GET /api/blockchain/stats
```

Returns statistics for all blockchains in the system.

## Benefits of Blockchain Storage

### 1. **Immutability**
Once a block is added, it cannot be modified without breaking the chain. Any tampering is immediately detectable.

### 2. **Auditability**
Complete history of all changes, who made them, and when. Perfect for compliance and tracking.

### 3. **Tamper Detection**
SHA-256 checksums ensure document integrity. Any modification to document content is detected.

### 4. **Version Control**
Blockchain provides cryptographically-verified version history. Revert to any previous version with confidence.

### 5. **Ownership Proof**
Digital signatures and creator IDs prove document ownership and authenticity.

### 6. **Performance**
BadgerDB's LSM tree provides O(1) key lookups and efficient storage.

### 7. **Persistence**
All blocks survive server restarts and are stored durably on disk.

## Storage Considerations

### Disk Usage
- **Blocks**: ~1-2 KB per block (JSON serialized)
- **Metadata**: ~500 bytes per artifact
- **BadgerDB Overhead**: ~2-3x data size (due to LSM compaction)

### Example Calculation
- 1,000 artifacts
- Average 10 blocks per artifact
- ~10,000 total blocks
- Estimated storage: 20-30 MB (uncompressed)

### Compaction
BadgerDB automatically compacts data to optimize storage:
```go
// Periodic compaction (handled by BadgerDB)
db.RunValueLogGC(0.5) // Runs garbage collection
```

## Backup and Recovery

### Backup BadgerDB
```bash
# Full backup
cp -r ./data/badger ./backups/badger-$(date +%Y%m%d)

# Or use BadgerDB's backup API
db.Backup(writer, since)
```

### Recovery
```bash
# Restore from backup
cp -r ./backups/badger-20251017 ./data/badger

# Verify integrity
# Application will validate chains on startup
```

## Security Considerations

### 1. **Hash Collision Resistance**
SHA-256 provides 256-bit security, making collisions computationally infeasible.

### 2. **Chain Integrity**
Each block links to previous block via hash. Breaking one block invalidates entire chain.

### 3. **Digital Signatures**
Actor signatures prove authenticity of actions (implementation pending).

### 4. **Access Control**
Only authorized users can propose changes. Only creator can approve amendments.

### 5. **Checksum Verification**
Document hashes ensure file integrity across versions.

## Implementation Files

| File | Purpose |
|------|---------|
| `internal/blockchain/block.go` | Block creation and hashing |
| `internal/blockchain/chain.go` | Blockchain operations |
| `internal/blockchain/validation.go` | Block and chain validation |
| `internal/blockchain/mining.go` | Proof of work (optional) |
| `internal/db/repositories/blockchain_repo.go` | BadgerDB persistence layer |
| `internal/services/blockchain_service.go` | Business logic layer |
| `internal/api/handlers/artifacts.go` | API endpoints |

## Future Enhancements

### 1. **Distributed Blockchain**
Store blockchain across multiple nodes for decentralization.

### 2. **Smart Contracts**
Automated approval workflows based on predefined rules.

### 3. **IPFS Integration**
Store actual file content on IPFS, keep hashes in blockchain.

### 4. **Merkle Trees**
Efficient verification of large sets of blocks.

### 5. **Zero-Knowledge Proofs**
Prove block validity without revealing content.

### 6. **Public Blockchain Explorer**
Web interface to view and verify any blockchain.

## Conclusion

The blockchain storage architecture provides a robust, tamper-proof system for tracking artifact versions and changes. BadgerDB's embedded key-value store offers excellent performance while maintaining the immutability and auditability benefits of blockchain technology. Each artifact's complete history is preserved and cryptographically verified, ensuring document integrity and ownership throughout its lifecycle.

For questions or issues, refer to:
- BadgerDB documentation: https://dgraph.io/docs/badger/
- Blockchain implementation: `internal/blockchain/`
- Storage layer: `internal/db/repositories/blockchain_repo.go`
