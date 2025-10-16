# Implementation Roadmap: CE/EE Split

## Current Status

✅ Created `artifactmanager-core` directory at `E:\GolandProjects\artifactmanager-core`
✅ Initialized Go module: `github.com/madhu72/artifactmanager-core`
✅ Created strategy documents:
   - `THREE_PROJECT_STRUCTURE.md` - Complete 3-project architecture
   - `CE_EE_SPLIT_STRATEGY.md` - Original 2-project strategy
   - `ARCHITECTURE.md` - General architecture principles

## Files to Extract to Core

### Models (9 files)
All located in `internal/db/models/`:
- ✅ `user.go` - User, UserProfile, Login/RegisterRequest, LoginResponse, UpdateProfileRequest
- ✅ `artifact.go` - Artifact, CreateArtifactRequest, UpdateArtifactMetadataRequest, ArtifactListResponse
- ✅ `blockchain.go` - Block, Blockchain, BlockValidationResult, Action constants
- ⏳ `permission.go` - ArtifactPermission, ShareArtifactRequest
- ⏳ `amendment.go` - Amendment, ProposeAmendmentRequest
- ⏳ `group.go` - Group, CreateGroupRequest
- ⏳ `comment.go` - Comment, CreateCommentRequest
- ⏳ `reaction.go` - Reaction, ReactionType constants
- ⏳ `shareable_link.go` - ShareableLink, CreateLinkRequest

### Blockchain Logic
Located in `internal/blockchain/`:
- ⏳ `block.go` - Block operations
- ⏳ `chain.go` - Blockchain operations
- ⏳ `validation.go` - Chain validation

### Crypto Utilities
Located in `internal/crypto/`:
- ⏳ Need to check if exists (not seen in codebase yet)
- Will implement: hash.go, signature.go, keys.go

### Storage Interfaces
Located in `internal/storage/`:
- ⏳ `filesystem.go` - File storage implementation

### Utilities
Located in `pkg/utils/`:
- ⏳ `config.go` - Configuration structures
- ⏳ Need to create: `jwt.go`, `validators.go`, `formatters.go`

## Repository Interfaces to Create

Located in `artifactmanager-core/repositories/`:

1. ⏳ `user_repository.go` - UserRepository interface
2. ⏳ `artifact_repository.go` - ArtifactRepository interface
3. ⏳ `blockchain_repository.go` - BlockchainRepository interface
4. ⏳ `permission_repository.go` - PermissionRepository interface
5. ⏳ `amendment_repository.go` - AmendmentRepository interface
6. ⏳ `group_repository.go` - GroupRepository interface
7. ⏳ `comment_repository.go` - CommentRepository interface
8. ⏳ `reaction_repository.go` - ReactionRepository interface
9. ⏳ `sharelink_repository.go` - ShareableLinkRepository interface

### Example Interface Structure:

```go
// artifactmanager-core/repositories/user_repository.go
package repositories

import "github.com/madhu72/artifactmanager-core/models"

type UserRepository interface {
    Create(user *models.User) error
    GetByID(id string) (*models.User, error)
    GetByUsername(username string) (*models.User, error)
    GetByEmail(email string) (*models.User, error)
    Update(user *models.User) error
    Delete(id string) error
    List(limit, offset int) ([]*models.User, error)
}
```

## Feature Flags to Create

Located in `artifactmanager-core/edition/`:

1. ⏳ `edition.go` - Edition type, FeatureFlag constants, Features interface
2. ⏳ `features.go` - Feature flag utilities

```go
// artifactmanager-core/edition/edition.go
package edition

type Edition string

const (
    Community  Edition = "ce"
    Enterprise Edition = "ee"
)

type FeatureFlag string

const (
    FeatureAnalytics      FeatureFlag = "analytics"
    FeatureRBAC           FeatureFlag = "rbac"
    FeatureAudit          FeatureFlag = "audit"
    FeatureMultiTenant    FeatureFlag = "multi_tenant"
    FeatureExternalStore  FeatureFlag = "external_storage"
    FeatureAdvancedSearch FeatureFlag = "advanced_search"
)

type Features interface {
    IsEnabled(flag FeatureFlag) bool
    GetEdition() Edition
}
```

## Step-by-Step Implementation Plan

### Phase 1A: Core Models (Day 1)
1. Copy all 9 model files to `artifactmanager-core/models/`
2. Ensure package name is `models`
3. Test compilation: `cd artifactmanager-core && go build ./models`

### Phase 1B: Core Repositories (Day 1)
1. Create 9 repository interface files in `artifactmanager-core/repositories/`
2. Define interface methods based on current repository implementations
3. Test compilation: `go build ./repositories`

### Phase 1C: Core Blockchain (Day 2)
1. Copy blockchain logic from `internal/blockchain/` to `artifactmanager-core/blockchain/`
2. Update import paths to use `artifactmanager-core/models`
3. Test compilation: `go build ./blockchain`

### Phase 1D: Core Utilities (Day 2)
1. Copy `pkg/utils/config.go` to `artifactmanager-core/utils/`
2. Create JWT utility functions in `utils/jwt.go`
3. Create validators in `utils/validators.go`
4. Test compilation: `go build ./utils`

### Phase 1E: Core Storage (Day 3)
1. Copy `internal/storage/filesystem.go` to `artifactmanager-core/storage/`
2. Extract interface for storage
3. Test compilation: `go build ./storage`

### Phase 1F: Core Edition/Features (Day 3)
1. Create `edition/edition.go` with types and constants
2. Create `edition/features.go` with feature flag interface
3. Test compilation: `go build ./edition`

### Phase 1G: Core Testing (Day 4)
1. Add `go.mod` dependencies (only minimal: time, crypto)
2. Run `go mod tidy`
3. Build entire core: `go build ./...`
4. Tag and commit: `v1.0.0`

### Phase 2: Refactor CE (Days 5-7)

1. Update `go.mod` in current repo:
   ```go
   module github.com/madhu72/artifactmanager-ce
   require github.com/madhu72/artifactmanager-core v1.0.0
   ```

2. Update all imports:
   ```go
   // Before
   import "github.com/madhu72/artifactsmanager/internal/db/models"

   // After
   import "github.com/madhu72/artifactmanager-core/models"
   ```

3. Update BadgerDB repositories to implement core interfaces:
   ```go
   import (
       "github.com/madhu72/artifactmanager-core/models"
       "github.com/madhu72/artifactmanager-core/repositories"
   )

   type UserBadgerRepository struct {
       db *badger.DB
   }

   var _ repositories.UserRepository = (*UserBadgerRepository)(nil)

   func NewUserRepository(db *badger.DB) repositories.UserRepository {
       return &UserBadgerRepository{db: db}
   }
   ```

4. Update services to use core interfaces
5. Update handlers to use core models
6. Test CE build
7. Add MIT LICENSE
8. Update README to clarify CE edition
9. Tag and commit: `v1.0.0-ce`

### Phase 3: Create EE (Days 8-14)

1. Create `E:\GolandProjects\artifactmanager-ee`
2. Initialize: `go mod init github.com/madhu72/artifactmanager-ee`
3. Add dependencies:
   ```bash
   go get github.com/madhu72/artifactmanager-core@v1.0.0
   go get gorm.io/gorm
   go get gorm.io/driver/postgres
   go get gorm.io/driver/mysql
   go get gorm.io/driver/sqlite
   ```

4. Create GORM repository implementations
5. Create EE features (analytics, RBAC, audit, multi-tenancy, external storage)
6. Create EE main.go
7. Create EE frontend extensions
8. Add Commercial LICENSE
9. Test EE build
10. Tag and commit: `v1.0.0-ee`

## Critical Files to Track

### Current Repo (will become CE)
- `go.mod` - Need to change module name
- `internal/db/repositories/*.go` - Need to implement core interfaces
- `internal/services/*.go` - Need to use core interfaces
- `internal/api/handlers/*.go` - Need to use core models
- `cmd/server/main.go` - Need to update imports
- `LICENSE` - Need to add MIT license

### Core Library
- `go.mod` - Already created
- `models/*.go` - To be created
- `repositories/*.go` - To be created
- `blockchain/*.go` - To be created
- `edition/*.go` - To be created
- `utils/*.go` - To be created
- `storage/*.go` - To be created
- `LICENSE` - Need to add Apache 2.0 or MIT

### EE (new project)
- Everything from scratch
- Will import core library
- Implement GORM repositories
- Add enterprise features
- Commercial license

## Dependency Tree

```
artifactmanager-core (v1.0.0)
    ↑
    ├── artifactmanager-ce (v1.0.0-ce)
    │       imports: core@v1.0.0
    │       + BadgerDB
    │       + CE-specific code
    │
    └── artifactmanager-ee (v1.0.0-ee)
            imports: core@v1.0.0
            + GORM
            + PostgreSQL/MySQL/SQLite
            + EE features
```

## Testing Checkpoints

### Core Library Tests
- [ ] All models compile
- [ ] All repository interfaces compile
- [ ] Blockchain logic compiles
- [ ] Utilities compile
- [ ] Edition/features compile
- [ ] `go build ./...` succeeds
- [ ] `go test ./...` passes (when tests added)

### CE Tests
- [ ] All imports updated
- [ ] BadgerDB repos implement core interfaces
- [ ] Services use core interfaces
- [ ] Handlers use core models
- [ ] `go build cmd/server/main.go` succeeds
- [ ] Server starts successfully
- [ ] Frontend connects successfully
- [ ] All API endpoints work

### EE Tests
- [ ] GORM repos implement core interfaces
- [ ] EE services extend core
- [ ] EE features work
- [ ] `go build cmd/server/main.go` succeeds
- [ ] Server starts successfully
- [ ] Database migrations work
- [ ] All enterprise features accessible

## Documentation Needed

### Core Library
- [ ] README.md - How to use core library
- [ ] CONTRIBUTING.md - How to contribute to core
- [ ] API.md - Interface documentation
- [ ] LICENSE - Apache 2.0 or MIT

### CE Edition
- [ ] README-CE.md - CE-specific features
- [ ] INSTALL.md - Installation instructions
- [ ] CONTRIBUTING.md - Open-source contribution guide
- [ ] LICENSE - MIT

### EE Edition
- [ ] README-EE.md - EE-specific features
- [ ] INSTALL-EE.md - Enterprise installation
- [ ] ENTERPRISE_FEATURES.md - Feature documentation
- [ ] LICENSE - Commercial

## Rollback Plan

If something goes wrong:

1. **Core library issues**:
   - Revert core library changes
   - Fix issues
   - Re-tag with patch version (v1.0.1)

2. **CE refactoring issues**:
   - Current repo is still intact
   - Can work in a branch first
   - Only merge when fully working

3. **EE creation issues**:
   - EE is brand new, no risk to existing code
   - Can delete and restart

## Success Criteria

✅ **Core Library**
- Compiles successfully
- Tagged as v1.0.0
- All interfaces documented
- No external dependencies (except Go stdlib, crypto)

✅ **CE Edition**
- Imports core successfully
- All existing functionality works
- BadgerDB still works
- Frontend still works
- Tagged as v1.0.0-ce
- MIT licensed

✅ **EE Edition**
- Imports core successfully
- GORM works with PostgreSQL/MySQL/SQLite
- Enterprise features functional
- Tagged as v1.0.0-ee
- Commercially licensed

## Timeline Estimate

- **Week 1 (Days 1-4)**: Create core library
- **Week 2 (Days 5-7)**: Refactor CE
- **Week 3-4 (Days 8-14)**: Create EE

**Total: 2-4 weeks** for complete split

## Next Immediate Steps

1. ✅ Create core directory structure
2. ⏳ Copy models to core
3. ⏳ Create repository interfaces
4. ⏳ Test core compilation
5. ⏳ Tag core v1.0.0
6. ⏳ Update CE to use core
7. ⏳ Test CE
8. ⏳ Create EE
9. ⏳ Test EE
10. ⏳ Document everything

---

**Current Focus**: Phase 1A - Extract models to core library

Let's proceed systematically, one phase at a time, ensuring each step works before moving to the next.
