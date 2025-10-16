# Artifact Manager - CE/EE Architecture

## Overview

This document outlines the architectural strategy for maintaining two editions of Artifact Manager:
- **Community Edition (CE)**: Open-source, BadgerDB-based, MIT licensed
- **Enterprise Edition (EE)**: Commercial, GORM-based (PostgreSQL/MySQL), advanced features

## Design Principles

### 1. Repository Pattern with Interfaces
All data access goes through interface abstractions, allowing swappable implementations.

### 2. Dependency Injection
Services depend on interfaces, not concrete implementations.

### 3. Feature Flags
Runtime toggles for edition-specific features.

### 4. Build Tags
Compile-time separation of CE and EE code.

### 5. Clean Separation
Core business logic is edition-agnostic.

---

## Architecture Layers

```
┌─────────────────────────────────────────────────────────────┐
│                    API Layer (Handlers)                      │
│                     Edition-Agnostic                         │
└───────────────────────────┬─────────────────────────────────┘
                            │
┌───────────────────────────▼─────────────────────────────────┐
│                   Service Layer                              │
│                 (Business Logic)                             │
│                  Edition-Agnostic                            │
└───────────────────────────┬─────────────────────────────────┘
                            │
┌───────────────────────────▼─────────────────────────────────┐
│              Repository Interfaces                           │
│         (internal/repositories/interfaces.go)                │
└───────────┬───────────────────────────────┬─────────────────┘
            │                               │
┌───────────▼──────────┐      ┌────────────▼────────────────┐
│  BadgerDB Impl (CE)  │      │   GORM Impl (EE)            │
│  //go:build ce       │      │   //go:build ee             │
└──────────────────────┘      └─────────────────────────────┘
```

---

## Directory Structure

```
artifactmanager/
├── cmd/
│   ├── server-ce/          # Community Edition entry point
│   │   └── main.go         // +build ce
│   └── server-ee/          # Enterprise Edition entry point
│       └── main.go         // +build ee
│
├── internal/
│   ├── repositories/
│   │   ├── interfaces/     # Repository interfaces (shared)
│   │   │   ├── user.go
│   │   │   ├── artifact.go
│   │   │   ├── blockchain.go
│   │   │   └── ...
│   │   │
│   │   ├── badger/         # BadgerDB implementations (CE)
│   │   │   ├── user_badger.go       // +build ce
│   │   │   ├── artifact_badger.go   // +build ce
│   │   │   └── ...
│   │   │
│   │   └── gorm/           # GORM implementations (EE)
│   │       ├── user_gorm.go         // +build ee
│   │       ├── artifact_gorm.go     // +build ee
│   │       └── ...
│   │
│   ├── services/           # Business logic (edition-agnostic)
│   │   ├── auth_service.go
│   │   ├── artifact_service.go
│   │   └── ...
│   │
│   ├── features/           # Feature-specific modules
│   │   ├── core/           # CE features
│   │   │   ├── search/
│   │   │   └── blockchain/
│   │   │
│   │   └── enterprise/     # EE-only features
│   │       ├── analytics/       // +build ee
│   │       ├── rbac/            // +build ee
│   │       ├── audit/           // +build ee
│   │       ├── multi_tenant/    // +build ee
│   │       └── external_storage/ // +build ee
│   │
│   ├── config/
│   │   ├── config.go       # Shared config structures
│   │   ├── ce_config.go    // +build ce
│   │   └── ee_config.go    // +build ee
│   │
│   └── edition/
│       ├── edition.go      # Edition detection & feature flags
│       ├── ce.go           // +build ce
│       └── ee.go           // +build ee
│
├── pkg/
│   ├── database/
│   │   ├── database.go     # Database interface
│   │   ├── badger.go       // +build ce
│   │   └── gorm.go         // +build ee
│   │
│   └── utils/
│       └── ...
│
├── LICENSE-CE              # MIT License (Community Edition)
├── LICENSE-EE              # Commercial License (Enterprise Edition)
├── README.md
├── README-CE.md
├── README-EE.md
└── ARCHITECTURE.md (this file)
```

---

## Repository Interface Design

### Core Interfaces

```go
// internal/repositories/interfaces/user.go
package interfaces

type UserRepository interface {
    Create(user *models.User) error
    GetByID(id string) (*models.User, error)
    GetByUsername(username string) (*models.User, error)
    GetByEmail(email string) (*models.User, error)
    Update(user *models.User) error
    Delete(id string) error
    List(limit, offset int) ([]*models.User, error)
}

// internal/repositories/interfaces/artifact.go
type ArtifactRepository interface {
    Create(artifact *models.Artifact) error
    GetByID(id string) (*models.Artifact, error)
    GetByCreator(creatorID string) ([]*models.Artifact, error)
    Update(artifact *models.Artifact) error
    Delete(id string) error
    List(limit, offset int) ([]*models.Artifact, error)
    Search(query string, filters map[string]interface{}) ([]*models.Artifact, error)
}

// Similar for other entities...
```

---

## Build Tags Strategy

### CE Build
```bash
go build -tags ce -o artifactmanager-ce cmd/server-ce/main.go
```

### EE Build
```bash
go build -tags ee -o artifactmanager-ee cmd/server-ee/main.go
```

### File Headers
```go
// CE files
//go:build ce
// +build ce

// EE files
//go:build ee
// +build ee
```

---

## Feature Flags System

### Runtime Feature Detection

```go
// internal/edition/edition.go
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
    GetFeatures() []FeatureFlag
}
```

### CE Implementation
```go
//go:build ce
// +build ce

package edition

func NewFeatures() Features {
    return &ceFeatures{}
}

type ceFeatures struct{}

func (f *ceFeatures) IsEnabled(flag FeatureFlag) bool {
    // Only basic features in CE
    return false
}

func (f *ceFeatures) GetEdition() Edition {
    return Community
}
```

### EE Implementation
```go
//go:build ee
// +build ee

package edition

func NewFeatures() Features {
    return &eeFeatures{
        enabled: map[FeatureFlag]bool{
            FeatureAnalytics:      true,
            FeatureRBAC:           true,
            FeatureAudit:          true,
            FeatureMultiTenant:    true,
            FeatureExternalStore:  true,
            FeatureAdvancedSearch: true,
        },
    }
}
```

---

## Configuration Strategy

### Flexible Config Structure

```yaml
# config.yaml
edition: "ce"  # or "ee"

database:
  type: "badger"  # CE: badger, EE: postgres, mysql, sqlite

  # BadgerDB config (CE)
  badger:
    path: ./data/badger

  # GORM config (EE)
  postgres:
    host: localhost
    port: 5432
    database: artifactmanager
    username: postgres
    password: secret
    ssl_mode: disable

  mysql:
    host: localhost
    port: 3306
    database: artifactmanager
    username: root
    password: secret

features:
  analytics: false      # EE only
  rbac: false          # EE only
  audit: false         # EE only
  multi_tenant: false  # EE only
  external_storage: false  # EE only

# EE-specific configs
enterprise:
  license_key: ""
  tenant_isolation: "schema"  # schema, database, row
  max_tenants: 100
  audit_retention_days: 90

storage:
  # CE: local filesystem only
  # EE: S3, Azure, GCS support
  type: "local"  # local, s3, azure, gcs

  s3:
    bucket: ""
    region: ""
    access_key: ""
    secret_key: ""
```

---

## Enterprise Features

### 1. Analytics & Reporting
- Usage statistics
- Performance metrics
- User activity tracking
- Custom reports
- Dashboard analytics

### 2. Role-Based Access Control (RBAC)
- Custom roles
- Fine-grained permissions
- Organization hierarchy
- Team management
- Permission inheritance

### 3. Audit Logging
- Complete audit trail
- Compliance reporting
- Change history
- User actions tracking
- Export capabilities

### 4. Multi-Tenancy
- Tenant isolation (schema/database/row level)
- Tenant management
- Resource quotas
- Billing integration
- Custom branding per tenant

### 5. External Storage
- S3 integration
- Azure Blob Storage
- Google Cloud Storage
- Custom storage backends
- CDN integration

### 6. Advanced Search
- Elasticsearch integration
- Advanced filters
- Saved searches
- Search analytics
- Faceted search

### 7. Enterprise Security
- SSO/SAML integration
- LDAP/Active Directory
- 2FA/MFA
- IP whitelisting
- Advanced encryption

### 8. High Availability
- Database replication
- Load balancing
- Clustering support
- Backup automation
- Disaster recovery

---

## Migration Path

### Phase 1: Abstraction Layer (Current)
1. Create repository interfaces
2. Refactor existing BadgerDB repos to implement interfaces
3. Update services to use interfaces
4. Add feature flag system

### Phase 2: GORM Implementation
1. Implement GORM-based repositories
2. Create database migration system
3. Add multi-DB support in config
4. Test both implementations

### Phase 3: Build System
1. Add build tags to all files
2. Create separate entry points
3. Set up CI/CD for both editions
4. Automated testing for both

### Phase 4: EE Features
1. Implement analytics module
2. Add RBAC system
3. Create audit logging
4. Build multi-tenancy
5. Integrate external storage

### Phase 5: Documentation & Release
1. Separate documentation
2. Version management
3. License files
4. Release automation
5. Update marketing materials

---

## Testing Strategy

### Unit Tests
- Test interfaces, not implementations
- Mock repositories for service tests
- Both CE and EE implementations tested independently

### Integration Tests
```go
//go:build integration
// +build integration

func TestUserRepository_CE(t *testing.T) {
    repo := badger.NewUserRepository(setupBadgerDB(t))
    runUserRepositoryTests(t, repo)
}

func TestUserRepository_EE(t *testing.T) {
    repo := gorm.NewUserRepository(setupGORM(t))
    runUserRepositoryTests(t, repo)
}

func runUserRepositoryTests(t *testing.T, repo interfaces.UserRepository) {
    // Shared test suite
}
```

---

## Versioning Strategy

### Semantic Versioning
- **CE**: v1.0.0, v1.1.0, v2.0.0
- **EE**: v1.0.0-ee, v1.1.0-ee, v2.0.0-ee
- **LTS**: v1.0.0-lts (long-term support)

### Release Cadence
- **CE**: Monthly releases
- **EE**: Quarterly releases with LTS options
- **Patches**: As needed for security/critical bugs

### Git Strategy
```
main          - stable releases
develop       - development branch
feature/*     - feature branches
release/ce/*  - CE release prep
release/ee/*  - EE release prep
hotfix/*      - urgent fixes
```

---

## Licensing

### Community Edition (CE)
- **License**: MIT
- **File**: LICENSE-CE
- **Code**: All core features
- **Support**: Community forums, GitHub issues

### Enterprise Edition (EE)
- **License**: Commercial (proprietary)
- **File**: LICENSE-EE
- **Code**: Core + Enterprise features
- **Support**: Dedicated support, SLA

### License Headers
```go
// CE files
/*
 * Artifact Manager - Community Edition
 * Copyright (c) 2025 Artifact Manager Contributors
 * Licensed under MIT License
 * See LICENSE-CE for details
 */

// EE files
/*
 * Artifact Manager - Enterprise Edition
 * Copyright (c) 2025 Artifact Manager Inc.
 * Commercial License - All Rights Reserved
 * See LICENSE-EE for details
 */
```

---

## Deployment

### CE Deployment
- Docker image: `artifactmanager/ce:latest`
- Binary releases for major platforms
- Helm charts for Kubernetes
- Docker Compose for development

### EE Deployment
- Docker image: `artifactmanager/ee:latest` (private registry)
- Licensed binaries with activation
- Enterprise Kubernetes operator
- HA deployment templates
- Cloud marketplace listings (AWS, Azure, GCP)

---

## Backwards Compatibility

### Data Migration
- Tools to migrate CE → EE
- BadgerDB → PostgreSQL migration utility
- Schema versioning
- Zero-downtime migrations

### API Compatibility
- Same API for both editions
- EE endpoints return 403 in CE
- Feature detection endpoint

---

## Summary

This architecture provides:
✅ **Clean separation** between CE and EE code
✅ **Swappable storage backends** via interfaces
✅ **Feature flags** for runtime control
✅ **Build tags** for compile-time separation
✅ **Scalable** to add new features
✅ **Testable** with shared test suites
✅ **Maintainable** with clear boundaries
✅ **Commercially viable** dual-licensing

The repository pattern ensures that adding GORM support later won't require major refactoring of business logic. All services depend on interfaces, making the database layer truly pluggable.
