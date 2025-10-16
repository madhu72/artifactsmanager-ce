# Three-Project Structure: Common + CE + EE

## Overview

The Artifact Manager ecosystem will be split into **three separate projects**:

1. **artifactmanager-core** (Common): Shared library with interfaces, models, and utilities
2. **artifactmanager-ce** (Community Edition): BadgerDB implementation, MIT license
3. **artifactmanager-ee** (Enterprise Edition): GORM implementation, Commercial license

This architecture provides maximum code reuse while maintaining clean separation of concerns and licensing.

---

## Project Structure

```
E:\GolandProjects\
├── artifactmanager-core/          # Common library (Apache 2.0 or MIT)
│   ├── LICENSE (Apache 2.0)
│   ├── README.md
│   ├── go.mod (module: github.com/madhu72/artifactmanager-core)
│   ├── models/                    # Shared data models
│   │   ├── user.go
│   │   ├── artifact.go
│   │   ├── blockchain.go
│   │   ├── permission.go
│   │   ├── amendment.go
│   │   ├── group.go
│   │   ├── comment.go
│   │   ├── reaction.go
│   │   └── sharelink.go
│   ├── repositories/              # Repository interfaces
│   │   ├── user_repository.go
│   │   ├── artifact_repository.go
│   │   ├── blockchain_repository.go
│   │   ├── permission_repository.go
│   │   ├── amendment_repository.go
│   │   ├── group_repository.go
│   │   ├── comment_repository.go
│   │   ├── reaction_repository.go
│   │   └── sharelink_repository.go
│   ├── services/                  # Service interfaces & base logic
│   │   ├── interfaces.go          # Service interfaces
│   │   ├── auth_service.go        # Edition-agnostic auth logic
│   │   ├── blockchain_service.go  # Blockchain logic
│   │   └── ...
│   ├── api/                       # API interfaces & DTOs
│   │   ├── requests/              # Request DTOs
│   │   ├── responses/             # Response DTOs
│   │   └── middleware/            # Shared middleware
│   ├── blockchain/                # Blockchain core
│   │   ├── block.go
│   │   ├── chain.go
│   │   └── validation.go
│   ├── crypto/                    # Cryptography utilities
│   │   ├── hash.go
│   │   ├── signature.go
│   │   └── keys.go
│   ├── storage/                   # Storage interfaces
│   │   └── file_storage.go        # Interface + local implementation
│   ├── utils/                     # Utilities
│   │   ├── config.go
│   │   ├── jwt.go
│   │   ├── validators.go
│   │   └── formatters.go
│   └── edition/                   # Edition detection
│       ├── edition.go             # Edition type & feature flags
│       └── features.go            # Feature flag interface
│
├── artifactmanager-ce/            # Community Edition (current repo)
│   ├── LICENSE (MIT)
│   ├── README.md
│   ├── go.mod (module: github.com/madhu72/artifactmanager-ce)
│   │   # imports: github.com/madhu72/artifactmanager-core
│   ├── cmd/
│   │   └── server/
│   │       └── main.go            # CE entry point
│   ├── internal/
│   │   ├── db/
│   │   │   ├── badger.go          # BadgerDB client
│   │   │   └── repositories/      # BadgerDB implementations
│   │   │       ├── user_badger.go
│   │   │       ├── artifact_badger.go
│   │   │       ├── blockchain_badger.go
│   │   │       └── ...
│   │   ├── services/              # CE-specific service implementations
│   │   │   └── artifact_service_ce.go
│   │   ├── api/
│   │   │   ├── handlers/          # HTTP handlers
│   │   │   └── routes.go          # Route setup
│   │   ├── edition/
│   │   │   └── ce_features.go     # CE feature flag implementation
│   │   └── storage/
│   │       └── local_storage.go   # Local file storage
│   ├── frontend/                  # React frontend (CE)
│   │   ├── src/
│   │   └── package.json
│   ├── configs/
│   │   └── config.yaml
│   └── docs/
│       └── ...
│
└── artifactmanager-ee/            # Enterprise Edition (new)
    ├── LICENSE (Commercial)
    ├── README.md
    ├── go.mod (module: github.com/madhu72/artifactmanager-ee)
    │   # imports:
    │   #   - github.com/madhu72/artifactmanager-core
    │   #   - gorm.io/gorm
    │   #   - gorm.io/driver/postgres
    │   #   - gorm.io/driver/mysql
    ├── cmd/
    │   └── server/
    │       └── main.go            # EE entry point
    ├── internal/
    │   ├── db/
    │   │   ├── gorm.go            # GORM client
    │   │   ├── migrations/        # SQL migrations
    │   │   └── repositories/      # GORM implementations
    │   │       ├── user_gorm.go
    │   │       ├── artifact_gorm.go
    │   │       ├── blockchain_gorm.go
    │   │       └── ...
    │   ├── services/              # EE-specific service extensions
    │   │   └── artifact_service_ee.go
    │   ├── features/              # EE-only features
    │   │   ├── analytics/
    │   │   │   ├── models.go
    │   │   │   ├── service.go
    │   │   │   ├── handlers.go
    │   │   │   └── repository.go
    │   │   ├── rbac/
    │   │   │   ├── roles.go
    │   │   │   ├── service.go
    │   │   │   └── middleware.go
    │   │   ├── audit/
    │   │   │   ├── models.go
    │   │   │   ├── service.go
    │   │   │   └── repository.go
    │   │   ├── multi_tenant/
    │   │   │   ├── models.go
    │   │   │   ├── service.go
    │   │   │   └── middleware.go
    │   │   └── external_storage/
    │   │       ├── s3.go
    │   │       ├── azure.go
    │   │       └── gcs.go
    │   ├── api/
    │   │   ├── handlers/          # EE handlers (extends CE)
    │   │   └── routes.go          # EE route setup
    │   └── edition/
    │       └── ee_features.go     # EE feature flag implementation
    ├── frontend/                  # React frontend (EE extensions)
    │   ├── src/
    │   │   ├── components/
    │   │   │   ├── analytics/
    │   │   │   ├── rbac/
    │   │   │   ├── audit/
    │   │   │   └── multi_tenant/
    │   │   └── ...
    │   └── package.json
    ├── configs/
    │   └── config.yaml
    ├── tools/
    │   └── migrate/               # BadgerDB -> GORM migration tool
    │       └── main.go
    └── docs/
        └── ...
```

---

## Dependency Graph

```
┌────────────────────────────┐
│  artifactmanager-core      │  <- Shared library (no external deps except blockchain, crypto)
│  (Models, Interfaces, Utils)│
└──────────┬─────────────────┘
           │
           │ imports
           │
    ┌──────┴─────────┬─────────────┐
    │                │             │
    ▼                ▼             ▼
┌────────────┐  ┌────────────┐  ┌────────────┐
│   CE       │  │   EE       │  │  Tools     │
│  (BadgerDB)│  │  (GORM)    │  │ (Migration)│
└────────────┘  └────────────┘  └────────────┘
```

**Key Points:**
- **Core** has no dependencies on CE or EE
- **CE** imports Core + BadgerDB
- **EE** imports Core + GORM (and optionally CE for migration tools)
- **Both** CE and EE implement the same Core interfaces

---

## Go Module Structure

### artifactmanager-core/go.mod
```go
module github.com/madhu72/artifactmanager-core

go 1.21

require (
    golang.org/x/crypto v0.17.0  // For bcrypt, etc.
)
```

### artifactmanager-ce/go.mod
```go
module github.com/madhu72/artifactmanager-ce

go 1.21

require (
    github.com/madhu72/artifactmanager-core v1.0.0
    github.com/dgraph-io/badger/v4 v4.2.0
    github.com/gin-gonic/gin v1.9.1
    github.com/blevesearch/bleve/v2 v2.3.10
    // ... other CE deps
)
```

### artifactmanager-ee/go.mod
```go
module github.com/madhu72/artifactmanager-ee

go 1.21

require (
    github.com/madhu72/artifactmanager-core v1.0.0
    gorm.io/gorm v1.25.0
    gorm.io/driver/postgres v1.5.0
    gorm.io/driver/mysql v1.5.0
    gorm.io/driver/sqlite v1.5.0
    github.com/gin-gonic/gin v1.9.1
    // ... other EE deps
)
```

---

## Code Examples

### 1. Core: Repository Interface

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

### 2. Core: Model

```go
// artifactmanager-core/models/user.go
package models

import "time"

type User struct {
    ID           string     `json:"id"`
    Username     string     `json:"username"`
    Email        string     `json:"email"`
    PasswordHash string     `json:"-"`
    PublicKey    string     `json:"public_key"`
    CreatedAt    time.Time  `json:"created_at"`
    UpdatedAt    time.Time  `json:"updated_at"`
    Profile      UserProfile `json:"profile"`
}

type UserProfile struct {
    FullName string `json:"full_name"`
    Avatar   string `json:"avatar"`
    Bio      string `json:"bio"`
}
```

### 3. CE: BadgerDB Implementation

```go
// artifactmanager-ce/internal/db/repositories/user_badger.go
package repositories

import (
    "github.com/dgraph-io/badger/v4"
    "github.com/madhu72/artifactmanager-core/models"
    "github.com/madhu72/artifactmanager-core/repositories"
)

type UserBadgerRepository struct {
    db *badger.DB
}

// Ensure it implements the interface
var _ repositories.UserRepository = (*UserBadgerRepository)(nil)

func NewUserRepository(db *badger.DB) repositories.UserRepository {
    return &UserBadgerRepository{db: db}
}

func (r *UserBadgerRepository) Create(user *models.User) error {
    // BadgerDB implementation
    return r.db.Update(func(txn *badger.Txn) error {
        key := []byte("user:" + user.ID)
        data, _ := json.Marshal(user)
        return txn.Set(key, data)
    })
}

// ... implement other methods
```

### 4. EE: GORM Implementation

```go
// artifactmanager-ee/internal/db/repositories/user_gorm.go
package repositories

import (
    "gorm.io/gorm"
    "github.com/madhu72/artifactmanager-core/models"
    "github.com/madhu72/artifactmanager-core/repositories"
)

type UserGormRepository struct {
    db *gorm.DB
}

// Ensure it implements the interface
var _ repositories.UserRepository = (*UserGormRepository)(nil)

func NewUserRepository(db *gorm.DB) repositories.UserRepository {
    return &UserGormRepository{db: db}
}

func (r *UserGormRepository) Create(user *models.User) error {
    return r.db.Create(user).Error
}

// ... implement other methods
```

### 5. Core: Service Interface

```go
// artifactmanager-core/services/interfaces.go
package services

import (
    "github.com/madhu72/artifactmanager-core/models"
    "github.com/madhu72/artifactmanager-core/repositories"
)

type ArtifactService interface {
    CreateArtifact(artifact *models.Artifact, file []byte) error
    GetArtifact(id string) (*models.Artifact, error)
    UpdateArtifact(id string, updates map[string]interface{}) error
    DeleteArtifact(id string) error
    ListArtifacts(userID string, limit, offset int) ([]*models.Artifact, error)
}

// Base implementation (shared logic)
type BaseArtifactService struct {
    ArtifactRepo   repositories.ArtifactRepository
    BlockchainSvc  BlockchainService
    // ... other deps
}

func (s *BaseArtifactService) CreateArtifact(artifact *models.Artifact, file []byte) error {
    // Common logic for both CE and EE
    // 1. Validate artifact
    // 2. Store file
    // 3. Create genesis block
    // 4. Save to repository
    return nil
}
```

### 6. EE: Service Extension

```go
// artifactmanager-ee/internal/services/artifact_service_ee.go
package services

import (
    core "github.com/madhu72/artifactmanager-core/services"
    "github.com/madhu72/artifactmanager-ee/internal/features/analytics"
    "github.com/madhu72/artifactmanager-ee/internal/features/audit"
)

type ArtifactServiceEE struct {
    *core.BaseArtifactService  // Embedded
    AnalyticsSvc  *analytics.Service
    AuditSvc      *audit.Service
}

func (s *ArtifactServiceEE) CreateArtifact(artifact *models.Artifact, file []byte) error {
    // Call base implementation
    if err := s.BaseArtifactService.CreateArtifact(artifact, file); err != nil {
        return err
    }

    // Add EE-specific functionality
    s.AnalyticsSvc.TrackArtifactCreation(artifact)
    s.AuditSvc.LogAction("artifact.created", artifact.ID)

    return nil
}
```

### 7. Core: Feature Flags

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
)

type Features interface {
    IsEnabled(flag FeatureFlag) bool
    GetEdition() Edition
}
```

### 8. CE: Feature Implementation

```go
// artifactmanager-ce/internal/edition/ce_features.go
package edition

import core_edition "github.com/madhu72/artifactmanager-core/edition"

type CEFeatures struct{}

func NewFeatures() core_edition.Features {
    return &CEFeatures{}
}

func (f *CEFeatures) IsEnabled(flag core_edition.FeatureFlag) bool {
    // All enterprise features disabled in CE
    return false
}

func (f *CEFeatures) GetEdition() core_edition.Edition {
    return core_edition.Community
}
```

### 9. EE: Feature Implementation

```go
// artifactmanager-ee/internal/edition/ee_features.go
package edition

import core_edition "github.com/madhu72/artifactmanager-core/edition"

type EEFeatures struct {
    enabled map[core_edition.FeatureFlag]bool
}

func NewFeatures() core_edition.Features {
    return &EEFeatures{
        enabled: map[core_edition.FeatureFlag]bool{
            core_edition.FeatureAnalytics:     true,
            core_edition.FeatureRBAC:          true,
            core_edition.FeatureAudit:         true,
            core_edition.FeatureMultiTenant:   true,
            core_edition.FeatureExternalStore: true,
        },
    }
}

func (f *EEFeatures) IsEnabled(flag core_edition.FeatureFlag) bool {
    return f.enabled[flag]
}

func (f *EEFeatures) GetEdition() core_edition.Edition {
    return core_edition.Enterprise
}
```

---

## Migration Steps

### Phase 1: Create Core Library (Week 1)

**Step 1.1: Create artifactmanager-core directory**
```bash
cd E:\GolandProjects
mkdir artifactmanager-core
cd artifactmanager-core
go mod init github.com/madhu72/artifactmanager-core
```

**Step 1.2: Extract models from current project**
- Copy `internal/db/models/` → `artifactmanager-core/models/`
- Update import paths

**Step 1.3: Create repository interfaces**
- Create `artifactmanager-core/repositories/`
- Define interfaces for all repositories

**Step 1.4: Extract blockchain logic**
- Copy `internal/blockchain/` → `artifactmanager-core/blockchain/`

**Step 1.5: Extract utilities**
- Copy `pkg/utils/` → `artifactmanager-core/utils/`
- Copy `internal/crypto/` → `artifactmanager-core/crypto/`

**Step 1.6: Create service interfaces**
- Create `artifactmanager-core/services/interfaces.go`
- Define service interfaces

**Step 1.7: Tag and publish**
```bash
git init
git add .
git commit -m "Initial commit: Core library v1.0.0"
git tag v1.0.0
git push origin main --tags
```

### Phase 2: Refactor CE (Current Repo) (Week 2)

**Step 2.1: Rename module**
```bash
# In go.mod
module github.com/madhu72/artifactmanager-ce  # was artifactsmanager
```

**Step 2.2: Add core dependency**
```bash
go get github.com/madhu72/artifactmanager-core@v1.0.0
```

**Step 2.3: Update imports**
```go
// Before
import "github.com/madhu72/artifactsmanager/internal/db/models"

// After
import "github.com/madhu72/artifactmanager-core/models"
```

**Step 2.4: Implement interfaces**
Update BadgerDB repositories to explicitly implement core interfaces

**Step 2.5: Update main.go**
```go
// artifactmanager-ce/cmd/server/main.go
package main

import (
    core_repos "github.com/madhu72/artifactmanager-core/repositories"
    ce_repos "github.com/madhu72/artifactmanager-ce/internal/db/repositories"
    // ...
)

func main() {
    // ...
    var userRepo core_repos.UserRepository = ce_repos.NewUserRepository(badgerDB)
    var artifactRepo core_repos.ArtifactRepository = ce_repos.NewArtifactRepository(badgerDB)
    // ...
}
```

**Step 2.6: Add MIT LICENSE**

**Step 2.7: Test and commit**
```bash
go build cmd/server/main.go
git commit -m "Refactor to use artifactmanager-core"
git tag v1.0.0-ce
```

### Phase 3: Create EE Project (Week 3-4)

**Step 3.1: Create EE directory**
```bash
cd E:\GolandProjects
mkdir artifactmanager-ee
cd artifactmanager-ee
go mod init github.com/madhu72/artifactmanager-ee
```

**Step 3.2: Add dependencies**
```bash
go get github.com/madhu72/artifactmanager-core@v1.0.0
go get gorm.io/gorm
go get gorm.io/driver/postgres
go get gorm.io/driver/mysql
go get gorm.io/driver/sqlite
```

**Step 3.3: Implement GORM repositories**
Create `internal/db/repositories/` with GORM implementations

**Step 3.4: Create EE features**
Implement analytics, RBAC, audit, multi-tenancy

**Step 3.5: Create main.go**
```go
// artifactmanager-ee/cmd/server/main.go
package main

import (
    core_repos "github.com/madhu72/artifactmanager-core/repositories"
    ee_repos "github.com/madhu72/artifactmanager-ee/internal/db/repositories"
    // ...
)

func main() {
    // GORM setup
    db := setupGORM(config)

    var userRepo core_repos.UserRepository = ee_repos.NewUserRepository(db)
    var artifactRepo core_repos.ArtifactRepository = ee_repos.NewArtifactRepository(db)
    // ...
}
```

**Step 3.6: Add Commercial LICENSE**

**Step 3.7: Test and commit**
```bash
go build cmd/server/main.go
git commit -m "Initial EE implementation"
git tag v1.0.0-ee
```

---

## Version Management

### Core Library Versioning
- **v1.0.0**: Initial stable release
- **v1.1.0**: New features (backward compatible)
- **v2.0.0**: Breaking changes

### CE Versioning
- **v1.0.0-ce**: Matches core v1.x.x
- **v1.1.0-ce**: CE improvements
- **v2.0.0-ce**: Major CE changes

### EE Versioning
- **v1.0.0-ee**: Matches core v1.x.x
- **v1.1.0-ee**: EE improvements
- **v2.0.0-ee**: Major EE changes

**Compatibility Matrix:**
| Core  | CE        | EE        |
|-------|-----------|-----------|
| v1.0  | v1.0-ce   | v1.0-ee   |
| v1.1  | v1.1-ce   | v1.1-ee   |
| v2.0  | v2.0-ce   | v2.0-ee   |

---

## Licensing

### Core (Apache 2.0 or MIT)
Permissive license that allows both commercial and open-source use.

### CE (MIT)
```
MIT License
Copyright (c) 2025 Artifact Manager Contributors
```

### EE (Commercial)
```
Commercial License
Copyright (c) 2025 Artifact Manager Inc.
All Rights Reserved
```

---

## Testing Strategy

### Core Tests
```
artifactmanager-core/
├── models/models_test.go
├── blockchain/chain_test.go
├── crypto/hash_test.go
└── utils/jwt_test.go
```

### CE Tests
```
artifactmanager-ce/
├── internal/db/repositories/user_badger_test.go
├── internal/services/artifact_service_test.go
└── integration_test.go
```

### EE Tests
```
artifactmanager-ee/
├── internal/db/repositories/user_gorm_test.go
├── internal/features/analytics/service_test.go
├── internal/features/rbac/service_test.go
└── integration_test.go
```

---

## CI/CD

### Core CI
```yaml
# .github/workflows/core-ci.yml
name: Core CI
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
      - run: go test ./...
      - run: go build ./...
```

### CE CI
```yaml
# .github/workflows/ce-ci.yml
name: CE CI
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
      - run: go test ./...
      - run: go build cmd/server/main.go
```

### EE CI (Private)
Similar to CE but in private GitLab/Jenkins

---

## Summary

This three-project structure provides:

✅ **Maximum code reuse** via shared core library
✅ **Clean separation** of concerns and licensing
✅ **Easy maintenance** - fix bugs in one place (core)
✅ **Independent releases** for CE and EE
✅ **Type safety** - both editions implement same interfaces
✅ **Testability** - test core, CE, and EE independently
✅ **Scalability** - add features to EE without touching CE

Next step: Start Phase 1 by creating the core library.
