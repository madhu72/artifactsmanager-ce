# CE/EE Split Strategy

## Overview

This document outlines the strategy for splitting the current monolithic Artifact Manager project into two distinct editions:
- **Community Edition (CE)**: Open-source, BadgerDB-based, MIT licensed
- **Enterprise Edition (EE)**: Commercial, GORM-based (PostgreSQL/MySQL/SQLite), advanced features

## Repository Structure

### Option 1: Separate Repositories (RECOMMENDED)

```
artifactmanager/                    # Community Edition (current repo)
├── LICENSE (MIT)
├── README-CE.md
├── cmd/server/
├── internal/
│   ├── api/
│   ├── services/
│   ├── db/
│   │   ├── badger.go
│   │   └── repositories/  (BadgerDB implementations)
│   └── ...
├── pkg/
├── frontend/
└── go.mod (module: github.com/madhu72/artifactmanager)

artifactmanager-ee/                 # Enterprise Edition (new repo)
├── LICENSE (Commercial)
├── README-EE.md
├── cmd/server-ee/
├── internal/
│   ├── api/  (extends CE API)
│   ├── services/  (extends CE services)
│   ├── db/
│   │   └── repositories/  (GORM implementations)
│   ├── features/
│   │   ├── analytics/
│   │   ├── rbac/
│   │   ├── audit/
│   │   ├── multi_tenant/
│   │   └── external_storage/
│   └── ...
├── pkg/
├── frontend-ee/  (extended React app with EE features)
└── go.mod (module: github.com/madhu72/artifactmanager-ee)
    # imports: github.com/madhu72/artifactmanager
```

**Advantages:**
✅ Clean separation of licenses (MIT vs Commercial)
✅ Independent release cycles
✅ EE can import CE as a Go module
✅ No build tag complexity
✅ Easier to maintain separate CI/CD pipelines
✅ Clear intellectual property boundaries

**Disadvantages:**
⚠️ Code duplication for shared functionality
⚠️ Need to keep CE and EE in sync for core features
⚠️ Dependency management between repos

### Option 2: Monorepo with Build Tags

```
artifactmanager/
├── LICENSE-CE (MIT)
├── LICENSE-EE (Commercial)
├── README.md
├── cmd/
│   ├── server-ce/  // +build ce
│   └── server-ee/  // +build ee
├── internal/
│   ├── repositories/
│   │   ├── interfaces/  (shared)
│   │   ├── badger/  // +build ce
│   │   └── gorm/    // +build ee
│   ├── features/
│   │   ├── core/    (shared)
│   │   └── enterprise/  // +build ee
│   └── ...
└── go.mod
```

**Build commands:**
```bash
go build -tags ce -o artifactmanager-ce cmd/server-ce/main.go
go build -tags ee -o artifactmanager-ee cmd/server-ee/main.go
```

**Advantages:**
✅ Single codebase to maintain
✅ Shared core code (no duplication)
✅ Easier to keep features in sync

**Disadvantages:**
⚠️ Complex build tag management
⚠️ Mixed licensing in single repo
⚠️ Risk of accidental CE/EE code mixing
⚠️ More complex CI/CD

---

## Recommended Approach: Option 1 (Separate Repositories)

### Phase 1: Prepare CE Repository (Current Repo)

**Step 1.1: Create Repository Interfaces**
```
internal/repositories/interfaces/
├── user.go
├── artifact.go
├── blockchain.go
├── permission.go
├── amendment.go
├── group.go
├── comment.go
├── reaction.go
└── sharelink.go
```

Each interface defines the contract for data operations.

**Step 1.2: Refactor BadgerDB Repositories**
Move current repositories to implement interfaces explicitly:
```
internal/db/repositories/
├── user_badger.go
├── artifact_badger.go
├── blockchain_badger.go
└── ...
```

**Step 1.3: Update Services**
Modify services to depend on interfaces:
```go
type ArtifactService struct {
    artifactRepo   repositories.ArtifactRepository  // interface, not concrete type
    blockchainSvc  *BlockchainService
    fileStorage    *storage.FileStorage
    searchSvc      *SearchService
}
```

**Step 1.4: Add Edition Detection**
```
internal/edition/
├── edition.go      # Edition type and feature flags
└── ce.go           # CE feature implementation
```

**Step 1.5: Update Documentation**
- Add MIT LICENSE
- Update README to clarify this is CE
- Add CONTRIBUTING.md for open-source community
- Document CE features and limitations

### Phase 2: Create EE Repository

**Step 2.1: Initialize New Repository**
```bash
mkdir ../artifactmanager-ee
cd ../artifactmanager-ee
go mod init github.com/madhu72/artifactmanager-ee
```

**Step 2.2: Import CE as Dependency**
```go
// go.mod
module github.com/madhu72/artifactmanager-ee

require (
    github.com/madhu72/artifactmanager v1.0.0  // CE dependency
    gorm.io/gorm v1.25.0
    gorm.io/driver/postgres v1.5.0
    gorm.io/driver/mysql v1.5.0
    gorm.io/driver/sqlite v1.5.0
)
```

**Step 2.3: Implement GORM Repositories**
```
internal/db/repositories/
├── user_gorm.go           # implements ce.UserRepository
├── artifact_gorm.go       # implements ce.ArtifactRepository
├── blockchain_gorm.go     # implements ce.BlockchainRepository
└── ...
```

**Step 2.4: Add Enterprise Features**
```
internal/features/
├── analytics/
│   ├── service.go
│   ├── models.go
│   └── handlers.go
├── rbac/
│   ├── roles.go
│   ├── permissions.go
│   └── service.go
├── audit/
│   ├── audit_log.go
│   └── service.go
├── multi_tenant/
│   ├── tenant.go
│   └── middleware.go
└── external_storage/
    ├── s3.go
    ├── azure.go
    └── gcs.go
```

**Step 2.5: Extend Frontend**
```
frontend-ee/
├── src/
│   ├── components/
│   │   ├── analytics/
│   │   ├── rbac/
│   │   ├── audit/
│   │   └── multi_tenant/
│   └── ...
└── package.json
```

**Step 2.6: Add Commercial License**
```
LICENSE (Commercial/Proprietary)
Copyright (c) 2025 Artifact Manager Inc.
All Rights Reserved.
```

---

## Implementation Roadmap

### Week 1: CE Repository Preparation
- [ ] Create repository interfaces
- [ ] Refactor BadgerDB repos to implement interfaces
- [ ] Update all services to use interfaces
- [ ] Add edition detection system
- [ ] Create feature flags framework
- [ ] Update documentation

### Week 2: CE Finalization
- [ ] Add MIT LICENSE
- [ ] Write comprehensive CE README
- [ ] Create CONTRIBUTING.md
- [ ] Set up GitHub Actions for CE builds
- [ ] Tag CE v1.0.0 release
- [ ] Publish CE to GitHub

### Week 3: EE Repository Initialization
- [ ] Create artifactmanager-ee repo
- [ ] Set up Go module with CE dependency
- [ ] Implement GORM database connection
- [ ] Create GORM repository implementations
- [ ] Test compatibility with CE interfaces

### Week 4: EE Core Features
- [ ] Implement database migration system
- [ ] Add PostgreSQL support
- [ ] Add MySQL support
- [ ] Add SQLite support
- [ ] Create EE configuration system
- [ ] Build and test EE edition

### Week 5: EE Analytics Module
- [ ] Design analytics schema
- [ ] Implement usage tracking
- [ ] Create analytics API endpoints
- [ ] Build analytics dashboard UI
- [ ] Add reporting functionality

### Week 6: EE RBAC System
- [ ] Design role hierarchy
- [ ] Implement permission system
- [ ] Create role management API
- [ ] Build RBAC UI components
- [ ] Add team management

### Week 7: EE Audit Logging
- [ ] Design audit log schema
- [ ] Implement audit middleware
- [ ] Create audit log API
- [ ] Build audit viewer UI
- [ ] Add export functionality

### Week 8: EE Multi-Tenancy
- [ ] Design tenant isolation strategy
- [ ] Implement tenant middleware
- [ ] Create tenant management API
- [ ] Build tenant admin UI
- [ ] Add resource quotas

### Week 9: EE External Storage
- [ ] Implement S3 adapter
- [ ] Implement Azure Blob adapter
- [ ] Implement GCS adapter
- [ ] Create storage configuration UI
- [ ] Add CDN integration

### Week 10: EE Testing & Polish
- [ ] Comprehensive testing
- [ ] Performance optimization
- [ ] Security audit
- [ ] Documentation
- [ ] Deployment guides

### Week 11: EE Release Preparation
- [ ] Add commercial LICENSE
- [ ] Create EE-specific documentation
- [ ] Set up private CI/CD
- [ ] Build distribution packages
- [ ] Prepare marketing materials

### Week 12: Launch
- [ ] Tag EE v1.0.0 release
- [ ] Deploy demo instances
- [ ] Launch website
- [ ] Begin customer onboarding

---

## Code Sharing Strategy

### Shared via Go Module Import (EE imports CE)

**What EE Imports from CE:**
- Models (`internal/db/models`)
- Repository interfaces (`internal/repositories/interfaces`)
- Utility functions (`pkg/utils`)
- Crypto utilities (`internal/crypto`)
- Blockchain core (`internal/blockchain`)
- API middleware (base auth, CORS, logging)

**What EE Extends:**
- Services (composition over inheritance)
- API handlers (additional endpoints)
- Database implementations (GORM instead of BadgerDB)
- Frontend (additional components and pages)

### Example: EE Service Composition

```go
// artifactmanager-ee/internal/services/artifact_service_ee.go
package services

import (
    ce "github.com/madhu72/artifactmanager/internal/services"
    "github.com/madhu72/artifactmanager-ee/internal/features/analytics"
)

type ArtifactServiceEE struct {
    *ce.ArtifactService  // Embedded CE service
    analyticsSvc  *analytics.Service
    auditSvc      *audit.Service
}

func (s *ArtifactServiceEE) CreateArtifact(artifact *models.Artifact) error {
    // Call CE logic
    if err := s.ArtifactService.CreateArtifact(artifact); err != nil {
        return err
    }

    // Add EE functionality
    s.analyticsSvc.TrackArtifactCreation(artifact)
    s.auditSvc.LogAction("artifact.created", artifact.ID)

    return nil
}
```

---

## Configuration Strategy

### CE Configuration (config.yaml)
```yaml
edition: "ce"

database:
  type: "badger"
  badger:
    path: ./data/badger

storage:
  type: "local"
  file_path: ./data/files

features:
  # All false in CE
  analytics: false
  rbac: false
  audit: false
  multi_tenant: false
```

### EE Configuration (config.yaml)
```yaml
edition: "ee"

database:
  type: "postgres"  # or mysql, sqlite
  postgres:
    host: localhost
    port: 5432
    database: artifactmanager_ee
    username: postgres
    password: secret
    ssl_mode: disable

storage:
  type: "s3"  # or local, azure, gcs
  s3:
    bucket: my-artifacts
    region: us-east-1
    access_key: xxx
    secret_key: xxx

features:
  analytics: true
  rbac: true
  audit: true
  multi_tenant: true
  external_storage: true

enterprise:
  license_key: "EE-LICENSE-KEY-HERE"
  tenant_isolation: "schema"  # schema, database, row
  max_tenants: 100
  audit_retention_days: 90
```

---

## Database Schema Evolution

### CE (BadgerDB Key-Value)
```
users:         user:{user_id} -> User
artifacts:     artifact:{artifact_id} -> Artifact
chains:        chain:{artifact_id}:{block_index} -> Block
permissions:   perm:{artifact_id}:{user_id} -> Permission
```

### EE (GORM Relational)
```sql
-- PostgreSQL/MySQL schema
CREATE TABLE users (
    id UUID PRIMARY KEY,
    username VARCHAR(255) UNIQUE,
    email VARCHAR(255) UNIQUE,
    password_hash VARCHAR(255),
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);

CREATE TABLE artifacts (
    id UUID PRIMARY KEY,
    name VARCHAR(255),
    description TEXT,
    creator_id UUID REFERENCES users(id),
    current_hash VARCHAR(64),
    current_version INT,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);

CREATE TABLE blockchain_blocks (
    id UUID PRIMARY KEY,
    artifact_id UUID REFERENCES artifacts(id),
    block_index INT,
    previous_hash VARCHAR(64),
    hash VARCHAR(64),
    document_hash VARCHAR(64),
    timestamp BIGINT,
    nonce BIGINT,
    version INT,
    action VARCHAR(50),
    creator_id UUID REFERENCES users(id),
    actor_id UUID REFERENCES users(id),
    signature TEXT,
    metadata JSONB
);

-- EE-specific tables
CREATE TABLE tenants (
    id UUID PRIMARY KEY,
    name VARCHAR(255),
    slug VARCHAR(255) UNIQUE,
    created_at TIMESTAMP
);

CREATE TABLE audit_logs (
    id UUID PRIMARY KEY,
    tenant_id UUID REFERENCES tenants(id),
    user_id UUID REFERENCES users(id),
    action VARCHAR(255),
    resource_type VARCHAR(100),
    resource_id UUID,
    metadata JSONB,
    ip_address INET,
    timestamp TIMESTAMP
);

CREATE TABLE analytics_events (
    id UUID PRIMARY KEY,
    tenant_id UUID REFERENCES tenants(id),
    event_type VARCHAR(100),
    user_id UUID,
    artifact_id UUID,
    metadata JSONB,
    timestamp TIMESTAMP
);
```

---

## Testing Strategy

### CE Testing
```
internal/db/repositories/
├── user_badger_test.go
├── artifact_badger_test.go
└── ...

internal/services/
├── auth_service_test.go
├── artifact_service_test.go
└── ...
```

### EE Testing
```
internal/db/repositories/
├── user_gorm_test.go
├── artifact_gorm_test.go
└── ...

internal/features/
├── analytics/service_test.go
├── rbac/service_test.go
└── ...

# Integration tests
tests/integration/
├── ce_compatibility_test.go  # Ensure EE works with CE interfaces
├── migration_test.go         # Test BadgerDB -> GORM migration
└── ...
```

---

## Migration Tools

### BadgerDB to GORM Migration Utility

```go
// artifactmanager-ee/tools/migrate/main.go
package main

import (
    "github.com/madhu72/artifactmanager/internal/db"
    ce_repos "github.com/madhu72/artifactmanager/internal/db/repositories"
    ee_repos "github.com/madhu72/artifactmanager-ee/internal/db/repositories"
)

func main() {
    // Open BadgerDB (CE)
    badgerDB := db.NewBadgerDB("./data/badger")
    ceUserRepo := ce_repos.NewUserRepository(badgerDB)

    // Open GORM (EE)
    gormDB := setupGORM()
    eeUserRepo := ee_repos.NewUserRepository(gormDB)

    // Migrate users
    users, _ := ceUserRepo.List(1000, 0)
    for _, user := range users {
        eeUserRepo.Create(user)
    }

    // Migrate artifacts, blockchain, etc.
    // ...
}
```

---

## CI/CD Strategy

### CE (GitHub Actions - Public)
```yaml
# .github/workflows/ce-build.yml
name: CE Build

on: [push, pull_request]

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
      - run: go test ./...
      - run: go build -o artifactmanager-ce cmd/server/main.go
      - uses: actions/upload-artifact@v3
        with:
          name: artifactmanager-ce
          path: artifactmanager-ce
```

### EE (Private CI - GitLab/Jenkins)
```yaml
# .gitlab-ci.yml (private repo)
stages:
  - test
  - build
  - package

test:
  script:
    - go test ./...

build:
  script:
    - go build -o artifactmanager-ee cmd/server-ee/main.go

package:
  script:
    - docker build -t artifactmanager-ee:$CI_COMMIT_TAG .
    - docker push registry.company.com/artifactmanager-ee:$CI_COMMIT_TAG
```

---

## Versioning Strategy

### Semantic Versioning
- **CE**: v1.0.0, v1.1.0, v2.0.0 (public releases)
- **EE**: v1.0.0-ee, v1.1.0-ee, v2.0.0-ee (private releases)
- **Core compatibility**: EE v1.x.x-ee compatible with CE v1.x.x

### Release Cadence
- **CE**: Monthly releases (open-source community driven)
- **EE**: Quarterly releases with LTS options
- **Patches**: Security/critical bugs released immediately for both

### Git Branching
```
CE Repository:
main          - stable CE releases
develop       - CE development
feature/*     - CE features
hotfix/*      - urgent CE fixes

EE Repository:
main          - stable EE releases
develop       - EE development
feature/*     - EE-specific features
hotfix/*      - urgent EE fixes
```

---

## Licensing

### CE License (MIT)
```
MIT License

Copyright (c) 2025 Artifact Manager Contributors

Permission is hereby granted, free of charge, to any person obtaining a copy...
```

### EE License (Commercial)
```
Artifact Manager Enterprise Edition License

Copyright (c) 2025 Artifact Manager Inc.
All Rights Reserved.

This software is licensed under a commercial license.
Unauthorized copying, modification, distribution, or use is strictly prohibited.
```

---

## Next Steps

1. **Immediate (Week 1)**
   - Create repository interfaces
   - Refactor BadgerDB repos to implement interfaces
   - Update services to use interfaces

2. **Short-term (Weeks 2-3)**
   - Finalize CE repository
   - Initialize EE repository
   - Implement GORM repositories

3. **Medium-term (Weeks 4-8)**
   - Implement EE features (analytics, RBAC, audit, multi-tenancy)
   - Build EE frontend extensions
   - Comprehensive testing

4. **Long-term (Weeks 9-12)**
   - Performance optimization
   - Security audit
   - Documentation
   - Launch both editions

---

## Success Metrics

### CE Success
- ✅ 100% open-source (MIT)
- ✅ Active community contributions
- ✅ Stars/forks on GitHub
- ✅ Docker pulls
- ✅ Documentation quality

### EE Success
- ✅ Commercial customers onboarded
- ✅ Enterprise features working flawlessly
- ✅ Multi-database support (PostgreSQL, MySQL, SQLite)
- ✅ SLA compliance (99.9% uptime)
- ✅ Customer satisfaction (CSAT > 4.5/5)

---

## Conclusion

The separate repository approach (Option 1) provides the cleanest separation between CE and EE while allowing code reuse through Go module imports. This strategy ensures:

1. **Clear IP boundaries** (MIT vs Commercial)
2. **Independent release cycles** (community vs enterprise cadence)
3. **Simplified maintenance** (no build tag complexity)
4. **Professional positioning** (separate brands/products)

By following this phased approach, we can successfully split the project while maintaining code quality and ensuring both editions thrive.
