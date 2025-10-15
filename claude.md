# Artifact Manager - Blockchain-Based Document Management System

## Executive Summary

A decentralized artifact management system that leverages blockchain technology to ensure document authenticity, ownership, and tamper-proof version control. The system enables creators to maintain complete control over their digital artifacts while allowing collaborative feedback and approved amendments.

## System Overview

### Core Concept
- **Blockchain-based version control** for digital artifacts
- **Creator-centric ownership model** with approval-based amendments
- **Tamper-proof checksums** for document state preservation
- **Collaborative feedback system** without direct editing permissions
- **Multi-format support** for IT-related documents and media

### Technology Stack

#### Backend
- **Language**: Go 1.21+
- **Framework**: Gin Gonic (HTTP web framework)
- **Database**: BadgerDB (embedded key-value store)
- **Blockchain**: Custom implementation using Go
- **Cryptography**: SHA-256 for checksums, RSA/ECDSA for signatures

#### Frontend
- **Framework**: React 18+
- **Styling**: TailwindCSS
- **State Management**: React Context API / Redux Toolkit
- **HTTP Client**: Axios
- **UI Components**: Headless UI / Radix UI

#### Storage
- **Metadata & Blockchain**: BadgerDB
- **File Storage**: Local filesystem with path references (or S3-compatible storage)
- **User Data**: BadgerDB with encrypted passwords

---

## Architecture Design

### 1. System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                      Frontend (React)                        │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐   │
│  │   Auth   │  │ Artifacts│  │  Groups  │  │ Comments │   │
│  │   UI     │  │    UI    │  │    UI    │  │    UI    │   │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘   │
└─────────────────────────┬───────────────────────────────────┘
                          │ REST API
┌─────────────────────────▼───────────────────────────────────┐
│                   Backend (Go + Gin)                         │
│  ┌──────────────────────────────────────────────────────┐   │
│  │              API Layer (Gin Routes)                   │   │
│  └───────┬──────────────────────────────────────┬────────┘   │
│          │                                      │            │
│  ┌───────▼────────┐  ┌────────────┐  ┌────────▼────────┐   │
│  │  Auth Service  │  │ Blockchain │  │ Artifact Service│   │
│  │  - JWT tokens  │  │   Engine   │  │  - Upload       │   │
│  │  - User mgmt   │  │  - Mining  │  │  - Versioning   │   │
│  └────────┬───────┘  │  - Validation│  │  - Sharing     │   │
│           │          └──────┬──────┘  └────────┬────────┘   │
│           │                 │                  │            │
│  ┌────────▼─────────────────▼──────────────────▼────────┐   │
│  │              BadgerDB (Key-Value Store)              │   │
│  │  - Users      - Blockchain    - Artifacts            │   │
│  │  - Groups     - Permissions   - Comments             │   │
│  └──────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
                          │
                  ┌───────▼────────┐
                  │  File Storage  │
                  │  (Filesystem)  │
                  └────────────────┘
```

### 2. Blockchain Structure

#### Block Schema
```go
type Block struct {
    Index         int64     // Block number in chain
    Timestamp     int64     // Unix timestamp
    PreviousHash  string    // Hash of previous block
    Hash          string    // Current block hash
    Nonce         int64     // Proof of work nonce

    // Document-specific data
    ArtifactID    string    // Unique artifact identifier
    DocumentHash  string    // SHA-256 checksum of document
    Version       int       // Version number
    Action        string    // CREATE, UPDATE, SHARE, COMMENT

    // Ownership & Authorization
    CreatorID     string    // Original creator user ID
    ActorID       string    // User who performed this action
    Signature     string    // Digital signature of actor

    // Metadata
    Metadata      map[string]interface{} // Additional data
    ApprovalHash  string    // Hash of approval if amendment
}

type Blockchain struct {
    Blocks        []*Block
    Difficulty    int       // Mining difficulty
    PendingBlocks []*Block  // Blocks awaiting approval
}
```

#### Chain Rules
1. **Genesis Block**: First block for each artifact (creation)
2. **Version Blocks**: Each approved change creates a new block
3. **Immutability**: Blocks cannot be modified once added
4. **Validation**: Each block validates against previous hash
5. **Proof of Work**: Optional lightweight PoW for integrity

---

## Data Model

### 1. User Management

```go
type User struct {
    ID            string    `json:"id"`
    Username      string    `json:"username"`
    Email         string    `json:"email"`
    PasswordHash  string    `json:"-"`
    PublicKey     string    `json:"public_key"`
    PrivateKey    string    `json:"-"` // Encrypted
    CreatedAt     int64     `json:"created_at"`
    UpdatedAt     int64     `json:"updated_at"`
    Profile       UserProfile `json:"profile"`
}

type UserProfile struct {
    FullName      string    `json:"full_name"`
    Avatar        string    `json:"avatar"`
    Bio           string    `json:"bio"`
}
```

### 2. Artifact Management

```go
type Artifact struct {
    ID            string    `json:"id"`
    Name          string    `json:"name"`
    Description   string    `json:"description"`
    Type          string    `json:"type"` // code, doc, image, audio, video, pdf, etc.
    CreatorID     string    `json:"creator_id"`
    CurrentHash   string    `json:"current_hash"`
    CurrentVersion int      `json:"current_version"`
    FilePath      string    `json:"file_path"`
    FileSize      int64     `json:"file_size"`
    MimeType      string    `json:"mime_type"`
    ChainID       string    `json:"chain_id"` // Blockchain identifier
    CreatedAt     int64     `json:"created_at"`
    UpdatedAt     int64     `json:"updated_at"`
    Tags          []string  `json:"tags"`
    Metadata      map[string]interface{} `json:"metadata"`
}
```

### 3. Permission & Sharing

```go
type ArtifactPermission struct {
    ID            string    `json:"id"`
    ArtifactID    string    `json:"artifact_id"`
    UserID        string    `json:"user_id"`
    GroupID       string    `json:"group_id"` // Optional
    Permission    string    `json:"permission"` // VIEW, COMMENT, PROPOSE_CHANGE
    GrantedBy     string    `json:"granted_by"`
    GrantedAt     int64     `json:"granted_at"`
    ExpiresAt     int64     `json:"expires_at"` // Optional
}

type Group struct {
    ID            string    `json:"id"`
    Name          string    `json:"name"`
    Description   string    `json:"description"`
    CreatorID     string    `json:"creator_id"`
    Members       []string  `json:"members"` // User IDs
    CreatedAt     int64     `json:"created_at"`
}
```

### 4. Collaboration Features

```go
type Amendment struct {
    ID            string    `json:"id"`
    ArtifactID    string    `json:"artifact_id"`
    ProposerID    string    `json:"proposer_id"`
    Title         string    `json:"title"`
    Description   string    `json:"description"`
    FilePath      string    `json:"file_path"` // Path to proposed version
    FileHash      string    `json:"file_hash"`
    Status        string    `json:"status"` // PENDING, APPROVED, REJECTED
    CreatedAt     int64     `json:"created_at"`
    ReviewedAt    int64     `json:"reviewed_at"`
    ReviewedBy    string    `json:"reviewed_by"`
}

type Comment struct {
    ID            string    `json:"id"`
    ArtifactID    string    `json:"artifact_id"`
    UserID        string    `json:"user_id"`
    Content       string    `json:"content"`
    ParentID      string    `json:"parent_id"` // For threaded comments
    CreatedAt     int64     `json:"created_at"`
}

type Reaction struct {
    ID            string    `json:"id"`
    ArtifactID    string    `json:"artifact_id"`
    UserID        string    `json:"user_id"`
    Type          string    `json:"type"` // LIKE, DISLIKE, STAR
    CreatedAt     int64     `json:"created_at"`
}
```

---

## BadgerDB Schema Design

### Key Prefixes Strategy
```
users:         user:{user_id} -> User
auth:          auth:{username} -> user_id
artifacts:     artifact:{artifact_id} -> Artifact
chains:        chain:{artifact_id}:{block_index} -> Block
permissions:   perm:{artifact_id}:{user_id} -> ArtifactPermission
groups:        group:{group_id} -> Group
amendments:    amend:{amendment_id} -> Amendment
comments:      comment:{artifact_id}:{comment_id} -> Comment
reactions:     react:{artifact_id}:{user_id} -> Reaction
indexes:       idx:{type}:{key} -> []IDs
```

### Index Strategy
- `idx:user_artifacts:{user_id}` -> List of artifact IDs
- `idx:group_members:{group_id}` -> List of user IDs
- `idx:artifact_chain:{artifact_id}` -> Chain metadata
- `idx:pending_amendments:{artifact_id}` -> Pending amendment IDs

---

## API Design

### Authentication Endpoints

```
POST   /api/auth/register          Register new user
POST   /api/auth/login             Login user (returns JWT)
POST   /api/auth/logout            Logout user
GET    /api/auth/me                Get current user info
PUT    /api/auth/profile           Update user profile
POST   /api/auth/change-password   Change password
```

### Artifact Endpoints

```
POST   /api/artifacts              Create new artifact (genesis block)
GET    /api/artifacts              List user's artifacts
GET    /api/artifacts/:id          Get artifact details
GET    /api/artifacts/:id/chain    Get full blockchain for artifact
GET    /api/artifacts/:id/version/:version  Get specific version
DELETE /api/artifacts/:id          Delete artifact (creator only)
PUT    /api/artifacts/:id/metadata Update artifact metadata

POST   /api/artifacts/:id/share    Share artifact with users/groups
GET    /api/artifacts/:id/permissions  Get artifact permissions
DELETE /api/artifacts/:id/permissions/:user_id  Revoke permission
```

### Amendment Endpoints

```
POST   /api/artifacts/:id/amendments       Propose amendment
GET    /api/artifacts/:id/amendments       List amendments
GET    /api/amendments/:id                 Get amendment details
POST   /api/amendments/:id/approve         Approve amendment (creator only)
POST   /api/amendments/:id/reject          Reject amendment (creator only)
DELETE /api/amendments/:id                 Delete amendment (proposer only)
```

### Collaboration Endpoints

```
POST   /api/artifacts/:id/comments         Add comment
GET    /api/artifacts/:id/comments         Get comments
DELETE /api/comments/:id                   Delete comment

POST   /api/artifacts/:id/reactions        Add reaction (like/dislike)
GET    /api/artifacts/:id/reactions        Get reactions
DELETE /api/artifacts/:id/reactions        Remove reaction
```

### Group Endpoints

```
POST   /api/groups                 Create group
GET    /api/groups                 List user's groups
GET    /api/groups/:id             Get group details
PUT    /api/groups/:id             Update group
DELETE /api/groups/:id             Delete group
POST   /api/groups/:id/members     Add member
DELETE /api/groups/:id/members/:user_id  Remove member
```

### Blockchain Endpoints

```
GET    /api/blockchain/verify/:artifact_id     Verify blockchain integrity
GET    /api/blockchain/stats                   Get blockchain statistics
```

---

## Frontend Architecture

### Page Structure

```
/                           Landing page
/auth/login                 Login page
/auth/register              Registration page
/dashboard                  User dashboard
/artifacts                  Artifact list
/artifacts/new              Create artifact
/artifacts/:id              Artifact detail & viewer
/artifacts/:id/history      Version history (blockchain view)
/artifacts/:id/share        Share management
/groups                     Group list
/groups/:id                 Group detail
/profile                    User profile
/settings                   User settings
```

### Key Components

#### 1. Artifact Viewer
```jsx
<ArtifactViewer>
  - Multi-format renderer (code, PDF, images, video, audio)
  - Version comparison tool
  - Inline commenting
  - Reaction buttons
  - Share modal
</ArtifactViewer>
```

#### 2. Blockchain Visualizer
```jsx
<BlockchainTimeline>
  - Visual block chain representation
  - Block details on hover/click
  - Version diff viewer
  - Creator/actor badges
  - Verification status
</BlockchainTimeline>
```

#### 3. Amendment Workflow
```jsx
<AmendmentProposal>
  - File upload for new version
  - Description editor
  - Diff preview
  - Submit for approval
</AmendmentProposal>

<AmendmentReview>
  - Side-by-side comparison
  - Approve/Reject buttons
  - Comment thread
</AmendmentReview>
```

#### 4. Permission Manager
```jsx
<PermissionManager>
  - User/Group selector
  - Permission level dropdown
  - Expiration date picker
  - Active permissions list
</PermissionManager>
```

---

## Security Considerations

### 1. Authentication & Authorization
- **JWT tokens** with short expiration (15-60 minutes)
- **Refresh tokens** for session management
- **Password hashing** with bcrypt (cost factor 12)
- **Role-based access control** (Creator, Collaborator, Viewer)

### 2. Document Security
- **Checksum verification** on every access
- **Digital signatures** for each blockchain entry
- **Encrypted storage** for sensitive metadata
- **Access logging** for audit trails

### 3. API Security
- **Rate limiting** per user/IP
- **CORS configuration** for frontend
- **Input validation** and sanitization
- **SQL/NoSQL injection prevention** (BadgerDB safe by design)

### 4. File Security
- **File type validation** (magic number check)
- **Size limits** per artifact type
- **Virus scanning** integration (optional)
- **Secure file paths** (prevent directory traversal)

---

## Workflow Examples

### 1. Create Artifact Workflow
```
User creates artifact
→ Backend validates file
→ Generate SHA-256 checksum
→ Create genesis block (index 0)
→ Store file in storage
→ Save artifact metadata in BadgerDB
→ Add block to blockchain
→ Return artifact ID to frontend
```

### 2. Propose Amendment Workflow
```
Collaborator proposes change
→ Upload modified version
→ Calculate new checksum
→ Create amendment record
→ Store in pending amendments
→ Notify creator
→ Wait for approval
```

### 3. Approve Amendment Workflow
```
Creator reviews amendment
→ Compare checksums and content
→ Approve amendment
→ Create new block (version++)
→ Update artifact current version
→ Add block to blockchain
→ Notify proposer
→ Delete pending amendment
```

### 4. Share Artifact Workflow
```
Creator shares artifact
→ Select users/groups
→ Set permission level (VIEW, COMMENT, PROPOSE_CHANGE)
→ Create permission records
→ Notify recipients
→ Recipients see artifact in shared list
```

---

## Implementation Phases

### Phase 1: Foundation (Weeks 1-2)
- [ ] Project setup (Go modules, React app)
- [ ] BadgerDB integration and schema implementation
- [ ] User authentication system (register, login, JWT)
- [ ] Basic frontend structure with routing
- [ ] User profile management

### Phase 2: Blockchain Core (Weeks 3-4)
- [ ] Blockchain data structure implementation
- [ ] Block creation and validation
- [ ] Chain verification algorithms
- [ ] Genesis block creation
- [ ] Checksum generation utilities

### Phase 3: Artifact Management (Weeks 5-6)
- [ ] File upload and storage system
- [ ] Artifact CRUD operations
- [ ] Multi-format file handling
- [ ] Version management
- [ ] Artifact viewer frontend components

### Phase 4: Permissions & Sharing (Weeks 7-8)
- [ ] Permission system implementation
- [ ] Group management
- [ ] Share workflow
- [ ] Access control middleware
- [ ] Permission UI components

### Phase 5: Collaboration Features (Weeks 9-10)
- [ ] Amendment proposal system
- [ ] Amendment approval workflow
- [ ] Comment system
- [ ] Reaction system (likes/dislikes)
- [ ] Notification system

### Phase 6: Blockchain Visualization (Week 11)
- [ ] Blockchain timeline component
- [ ] Version comparison tool
- [ ] Block detail viewer
- [ ] Chain verification UI
- [ ] History explorer

### Phase 7: Polish & Optimization (Week 12)
- [ ] Performance optimization
- [ ] UI/UX refinements
- [ ] Error handling improvements
- [ ] Loading states and transitions
- [ ] Mobile responsiveness

### Phase 8: Testing & Deployment (Weeks 13-14)
- [ ] Unit tests for backend services
- [ ] Integration tests for API
- [ ] Frontend component tests
- [ ] End-to-end testing
- [ ] Deployment setup and documentation

---

## Project Structure

### Backend (Go)
```
artifactmanager/
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
├── internal/
│   ├── api/
│   │   ├── handlers/               # HTTP handlers
│   │   │   ├── auth.go
│   │   │   ├── artifacts.go
│   │   │   ├── amendments.go
│   │   │   ├── groups.go
│   │   │   └── comments.go
│   │   ├── middleware/             # Auth, CORS, logging
│   │   └── routes.go               # Route definitions
│   ├── blockchain/
│   │   ├── block.go                # Block structure
│   │   ├── chain.go                # Blockchain logic
│   │   ├── mining.go               # PoW (optional)
│   │   └── validation.go           # Chain verification
│   ├── db/
│   │   ├── badger.go               # BadgerDB client
│   │   ├── repositories/           # Data access layer
│   │   │   ├── user_repo.go
│   │   │   ├── artifact_repo.go
│   │   │   ├── blockchain_repo.go
│   │   │   └── permission_repo.go
│   │   └── models/                 # Data models
│   ├── services/
│   │   ├── auth_service.go         # Authentication logic
│   │   ├── artifact_service.go     # Artifact management
│   │   ├── blockchain_service.go   # Blockchain operations
│   │   └── permission_service.go   # Permission management
│   ├── crypto/
│   │   ├── hash.go                 # Checksum utilities
│   │   ├── signature.go            # Digital signatures
│   │   └── keys.go                 # Key generation
│   └── storage/
│       └── filesystem.go           # File storage handler
├── pkg/
│   └── utils/                      # Shared utilities
├── configs/
│   └── config.yaml                 # Configuration
├── go.mod
└── go.sum
```

### Frontend (React)
```
frontend/
├── public/
├── src/
│   ├── components/
│   │   ├── auth/
│   │   │   ├── LoginForm.jsx
│   │   │   └── RegisterForm.jsx
│   │   ├── artifacts/
│   │   │   ├── ArtifactCard.jsx
│   │   │   ├── ArtifactList.jsx
│   │   │   ├── ArtifactViewer.jsx
│   │   │   └── ArtifactUpload.jsx
│   │   ├── blockchain/
│   │   │   ├── BlockchainTimeline.jsx
│   │   │   ├── BlockDetail.jsx
│   │   │   └── VersionCompare.jsx
│   │   ├── collaboration/
│   │   │   ├── CommentThread.jsx
│   │   │   ├── ReactionBar.jsx
│   │   │   ├── AmendmentProposal.jsx
│   │   │   └── AmendmentReview.jsx
│   │   ├── groups/
│   │   │   ├── GroupList.jsx
│   │   │   └── GroupManager.jsx
│   │   ├── permissions/
│   │   │   └── PermissionManager.jsx
│   │   └── common/
│   │       ├── Header.jsx
│   │       ├── Sidebar.jsx
│   │       └── Modal.jsx
│   ├── pages/
│   │   ├── Dashboard.jsx
│   │   ├── ArtifactDetail.jsx
│   │   ├── Profile.jsx
│   │   └── Settings.jsx
│   ├── hooks/
│   │   ├── useAuth.js
│   │   ├── useArtifacts.js
│   │   └── useBlockchain.js
│   ├── services/
│   │   ├── api.js                  # Axios instance
│   │   ├── authService.js
│   │   └── artifactService.js
│   ├── context/
│   │   ├── AuthContext.jsx
│   │   └── NotificationContext.jsx
│   ├── utils/
│   │   ├── formatters.js
│   │   └── validators.js
│   ├── App.jsx
│   ├── index.css
│   └── main.jsx
├── tailwind.config.js
├── vite.config.js
└── package.json
```

---

## Key Features Summary

### 1. Blockchain Integrity
- Every document change creates an immutable block
- SHA-256 checksums ensure tamper detection
- Complete audit trail from creation to current state
- Cryptographic signatures verify authenticity

### 2. Creator Control
- Original creator maintains ownership
- All amendments require explicit approval
- Permission revocation at any time
- Full visibility into who accessed/modified content

### 3. Collaborative Environment
- View and comment without edit access
- Propose amendments with full change tracking
- Group-based sharing for teams
- Like/dislike reactions for feedback

### 4. Multi-Format Support
- Code snippets (syntax highlighting)
- Documents (PDF, Word, Excel, CSV)
- Images and graphics
- Audio and video files
- Structured data (JSON, YAML, XML)

### 5. Version Control
- Complete history in blockchain
- Side-by-side version comparison
- Revert to any previous version
- Attribution for every change

---

## Configuration

### Environment Variables
```bash
# Server
PORT=8080
ENV=development

# Database
BADGER_PATH=./data/badger

# Storage
STORAGE_PATH=./data/files
MAX_FILE_SIZE=100MB

# JWT
JWT_SECRET=your-secret-key
JWT_EXPIRATION=60m
REFRESH_EXPIRATION=168h

# CORS
ALLOWED_ORIGINS=http://localhost:5173

# Blockchain
BLOCKCHAIN_DIFFICULTY=2
ENABLE_MINING=false
```

---

## Performance Considerations

### 1. Database Optimization
- Use BadgerDB's LSM tree for efficient writes
- Implement key prefix scanning for queries
- Use value log for large values
- Regular compaction scheduling

### 2. File Storage
- Implement chunked file uploads for large files
- Use content-addressed storage for deduplication
- Implement lazy loading for file preview
- Consider CDN for static assets

### 3. Blockchain Performance
- Keep blockchain validation asynchronous
- Cache recent block hashes
- Implement parallel verification for long chains
- Optional: Use Merkle trees for efficient verification

### 4. API Optimization
- Implement pagination for list endpoints
- Use HTTP caching headers
- Compress responses (gzip)
- Rate limiting per endpoint

---

## Future Enhancements

### Phase 2 Features
1. **Advanced Search**: Full-text search across artifacts
2. **Activity Feed**: Real-time updates for shared artifacts
3. **Webhook Integration**: Notify external systems
4. **Export/Import**: Backup and restore functionality
5. **Analytics Dashboard**: Usage statistics and insights

### Phase 3 Features
1. **Decentralized Storage**: IPFS integration
2. **Smart Contracts**: Automated approval workflows
3. **Mobile Apps**: iOS and Android clients
4. **AI Integration**: Content analysis and suggestions
5. **Blockchain Explorer**: Public verification interface

---

## Testing Strategy

### Unit Tests
- Blockchain validation logic
- Cryptographic functions
- Repository operations
- Service layer business logic

### Integration Tests
- API endpoint workflows
- Database operations
- File storage operations
- Authentication flows

### End-to-End Tests
- Complete artifact lifecycle
- Amendment workflow
- Sharing and permissions
- Multi-user scenarios

---

## Deployment Architecture

### Development
```
Local machine
├── Go backend (localhost:8080)
├── React dev server (localhost:5173)
├── BadgerDB (./data/badger)
└── File storage (./data/files)
```

### Production
```
Server/Cloud
├── Nginx (reverse proxy)
│   ├── Backend API (/api)
│   └── Frontend static files (/)
├── Go binary (systemd service)
├── BadgerDB (persistent volume)
└── File storage (S3 or persistent volume)
```

---

## Success Metrics

1. **Security**: Zero unauthorized document modifications
2. **Performance**: < 200ms API response time for 95% requests
3. **Reliability**: 99.9% uptime
4. **Scalability**: Support 10,000+ artifacts per user
5. **Usability**: < 5 clicks for common operations

---

## Conclusion

This system combines blockchain's immutability with practical document management, ensuring creator rights while enabling collaboration. The phased implementation approach allows for iterative development and testing, ensuring a robust and secure platform for artifact management.

The use of Go and BadgerDB provides high performance and reliability, while React and TailwindCSS ensure a modern, responsive user experience. The blockchain foundation guarantees document integrity and provides an auditable trail of all changes, making this system ideal for scenarios requiring tamper-proof documentation.
