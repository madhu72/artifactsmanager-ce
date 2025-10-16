# Artifact Manager - Project Description

## Executive Summary

**Artifact Manager** is a blockchain-based document management system that provides tamper-proof version control, secure collaboration, and complete ownership control for digital artifacts. By combining custom blockchain technology with modern web frameworks, it creates an immutable audit trail for every document change while enabling secure sharing and collaborative workflows.

## Core Value Proposition

### The Problem
Organizations and individuals face critical challenges in managing digital documents:
- **No proof of authenticity** - Easy to tamper with files without detection
- **Lost version history** - Difficult to track who changed what and when
- **Uncontrolled sharing** - Once shared, creators lose control
- **Collaboration conflicts** - Multiple editors create confusion and conflicts
- **Compliance gaps** - Lacking immutable audit trails for regulatory requirements

### The Solution
Artifact Manager solves these problems through blockchain-based document management:
- **Immutable History** - Every change creates a permanent blockchain block
- **Cryptographic Verification** - SHA-256 checksums detect any tampering
- **Creator Control** - Original creators approve all changes
- **Secure Collaboration** - Permission-based sharing with three access levels
- **Complete Transparency** - Full audit trail of all actions and changes

## Key Features

### 🔗 Blockchain Technology
- Custom blockchain implementation for document version control
- Each artifact has its own independent blockchain
- Genesis block on creation, new blocks for approved changes
- SHA-256 hash verification prevents tampering
- Complete chain validation ensures integrity

### 🔐 Security & Authentication
- JWT-based authentication with secure token management
- Bcrypt password hashing (cost factor 12)
- Three-tier permission system (VIEW, COMMENT, PROPOSE_CHANGE)
- Role-based access control (Creator, Collaborator, Viewer)
- Both frontend and backend permission validation

### 📝 Document Management
- Multi-format support (documents, code, images, PDFs, etc.)
- Upload, download, and version management
- Metadata tagging and categorization
- File size validation and type checking
- Efficient storage with file deduplication

### 👥 Collaboration Features
- **Comments**: Threaded discussions on artifacts
- **Reactions**: Like/dislike/star engagement system
- **Amendments**: Propose changes that require approval
- **Groups**: Share with entire teams at once
- **Permissions**: Fine-grained access control

### 📊 Blockchain Visualization
- Timeline view of all changes
- Block detail inspection
- Version comparison tool
- Chain validation interface
- Diagnostics and statistics

### 🔄 Amendment Workflow
1. User with PROPOSE_CHANGE permission uploads modified version
2. System creates amendment proposal with new file hash
3. Creator reviews proposed changes
4. On approval: new blockchain block created, version incremented
5. On rejection: proposed file deleted, no blockchain change

## Technical Architecture

### Backend Stack
```
Language:    Go 1.21+
Framework:   Gin Gonic (HTTP web framework)
Database:    BadgerDB (embedded key-value store)
Blockchain:  Custom implementation
Crypto:      SHA-256 for checksums and hashing
Storage:     Local filesystem (S3-compatible ready)
```

### Frontend Stack
```
Framework:   React 18 with Hooks
Styling:     TailwindCSS (utility-first)
Build:       Vite (fast, modern)
HTTP:        Axios with interceptors
State:       React Context API
Routing:     React Router v6
```

### Database Schema
BadgerDB with key prefix organization:
- `user:{id}` - User accounts
- `artifact:{id}` - Artifact metadata
- `chain:{artifact_id}:{index}` - Blockchain blocks
- `perm:{artifact_id}:{user_id}` - Permissions
- `group:{id}` - User groups
- `amend:{id}` - Amendment proposals
- `comment:{artifact_id}:{id}` - Comments
- `react:{artifact_id}:{user_id}` - Reactions

## Blockchain Implementation Details

### Block Structure
```json
{
  "index": 0,
  "timestamp": 1634567890,
  "previous_hash": "abc123...",
  "hash": "def456...",
  "nonce": 12345,
  "artifact_id": "uuid",
  "document_hash": "sha256...",
  "version": 1,
  "action": "CREATE",
  "creator_id": "user-uuid",
  "actor_id": "user-uuid",
  "signature": "digital-signature",
  "metadata": {
    "filename": "document.pdf",
    "size": 102400,
    "mime_type": "application/pdf"
  }
}
```

### Chain Validation Rules
1. **Genesis Block**: First block has index 0, no previous hash
2. **Hash Integrity**: Each block's hash must match calculated hash
3. **Chain Linking**: Each block's previous_hash must match prior block's hash
4. **Timestamp Order**: Blocks must have monotonically increasing timestamps
5. **Document Hash**: Current artifact file must match latest block's document_hash

### Action Types
- **CREATE**: Initial artifact upload (genesis block)
- **UPDATE**: Approved amendment applied
- **SHARE**: Permission granted to user or group
- **REVOKE**: Permission removed from user

## Permission System

### Three-Tier Access Control

**1. VIEW Permission**
- View artifact details and download files
- See version history and blockchain
- View comments and reactions
- Cannot modify or propose changes

**2. COMMENT Permission**
- All VIEW permissions plus:
- Add comments to artifacts
- Add reactions (like/dislike)
- Participate in discussions
- Cannot propose amendments

**3. PROPOSE_CHANGE Permission**
- All COMMENT permissions plus:
- Propose amendments to artifacts
- Upload modified versions
- Submit for creator review
- Only creator can approve/reject

### Creator Rights
- Creators have all permissions on their artifacts
- Can share with users or groups
- Approve or reject amendments
- Revoke access at any time
- Delete artifacts (cascade deletes blockchain)

## Use Cases & Applications

### 1. **Legal & Contracts**
- Contract lifecycle management
- Version control for legal documents
- Multi-party signature tracking
- Compliance audit trails
- Tamper-proof evidence

### 2. **Software Development**
- Code review workflows
- Architecture decision records (ADRs)
- Technical specifications
- API documentation
- Release notes management

### 3. **Academic & Research**
- Research paper collaboration
- Peer review management
- Dataset version control
- Citation tracking
- Publication history

### 4. **Corporate Governance**
- Policy documentation
- Board meeting minutes
- Compliance documentation
- Change management records
- Internal audit trails

### 5. **Healthcare & Medical**
- Patient record management
- Clinical trial documentation
- Protocol version control
- Regulatory submissions
- Audit-ready documentation

### 6. **Financial Services**
- Transaction documentation
- Regulatory compliance
- Risk management records
- Audit trail requirements
- Client communication logs

## Deployment Options

### Development Setup
```bash
# Backend
go run cmd/server/main.go

# Frontend
cd frontend && npm run dev
```

### Production Deployment
```bash
# Backend binary
go build -o artifactmanager cmd/server/main.go
./artifactmanager

# Frontend static files
cd frontend && npm run build
# Serve dist/ with nginx or similar
```

### Docker Support (Future)
```yaml
services:
  backend:
    build: .
    ports: ["8080:8080"]
    volumes: ["./data:/app/data"]

  frontend:
    build: ./frontend
    ports: ["80:80"]
```

## Performance Characteristics

### Scalability
- **Artifacts**: No practical limit (limited by storage)
- **Users**: Thousands (single instance)
- **Blockchain**: Independent per artifact (efficient)
- **Files**: Up to 100MB default (configurable)
- **Concurrent Users**: Hundreds (Go concurrency)

### Response Times
- **Authentication**: <50ms
- **Artifact List**: <100ms
- **Blockchain Verification**: <200ms
- **File Upload**: Depends on size
- **Permission Check**: <10ms

### Storage Requirements
- **BadgerDB**: ~10MB per 1000 blocks
- **Files**: As uploaded (not in database)
- **Indexes**: Minimal overhead
- **Compaction**: Automatic background process

## Security Considerations

### Authentication Security
- JWT tokens with expiration (60min default)
- Refresh tokens for session extension (7 days)
- Secure password hashing with bcrypt
- Token revocation support

### Data Security
- SHA-256 checksums for all artifacts
- Digital signatures on blockchain blocks
- Encrypted sensitive fields
- Secure file path handling

### API Security
- CORS configuration for frontend
- Input validation on all endpoints
- SQL/NoSQL injection prevention
- Rate limiting ready

### Blockchain Security
- Tamper detection through hash verification
- Immutable history prevents alteration
- Cryptographic signatures verify authenticity
- Complete audit trail for compliance

## Comparison with Alternatives

### vs. Traditional Version Control (Git)
| Feature | Artifact Manager | Git |
|---------|-----------------|-----|
| Blockchain | ✅ Built-in | ❌ No |
| Web Interface | ✅ Yes | ⚠️ Third-party |
| Permissions | ✅ Fine-grained | ⚠️ Limited |
| File Types | ✅ All formats | ⚠️ Text-optimized |
| Approval Workflow | ✅ Built-in | ❌ Manual |

### vs. Cloud Storage (Dropbox, Google Drive)
| Feature | Artifact Manager | Cloud Storage |
|---------|-----------------|---------------|
| Blockchain | ✅ Yes | ❌ No |
| Tamper Proof | ✅ Cryptographic | ❌ Trust-based |
| Self-Hosted | ✅ Yes | ❌ No |
| Approval Flow | ✅ Built-in | ❌ No |
| Audit Trail | ✅ Complete | ⚠️ Limited |

### vs. Document Management Systems
| Feature | Artifact Manager | Traditional DMS |
|---------|-----------------|-----------------|
| Blockchain | ✅ Yes | ❌ No |
| Open Source | ✅ MIT License | ⚠️ Varies |
| Lightweight | ✅ Embedded DB | ❌ Heavy |
| Modern UI | ✅ React | ⚠️ Varies |
| Cost | ✅ Free | 💰 Expensive |

## Future Roadmap

### Phase 1 (Completed)
- ✅ User authentication system
- ✅ Artifact management
- ✅ Blockchain implementation
- ✅ Permission system
- ✅ Amendment workflow
- ✅ Frontend UI

### Phase 2 (Current)
- 🔄 Advanced search functionality
- 🔄 Real-time notifications
- 🔄 Activity feed
- 🔄 Webhook integrations
- 🔄 Export/Import features

### Phase 3 (Planned)
- 📋 Mobile applications (iOS/Android)
- 📋 Decentralized storage (IPFS)
- 📋 Smart contract integration
- 📋 Multi-blockchain support
- 📋 Enterprise SSO

### Phase 4 (Future)
- 📋 AI-powered insights
- 📋 Advanced analytics dashboard
- 📋 Compliance automation
- 📋 Third-party integrations
- 📋 Plugin system

## Getting Started

### Quick Start Guide

1. **Clone Repository**
   ```bash
   git clone <repository-url>
   cd artifactmanager
   ```

2. **Start Backend**
   ```bash
   go run cmd/server/main.go
   ```

3. **Start Frontend**
   ```bash
   cd frontend
   npm install
   npm run dev
   ```

4. **Access Application**
   ```
   Frontend: http://localhost:5173
   Backend:  http://localhost:8080
   ```

5. **Create Account**
   - Navigate to frontend
   - Click "Register"
   - Create your account
   - Start uploading artifacts!

## Support & Community

- **Documentation**: README.md and ABOUT.md
- **Issues**: GitHub Issues for bug reports
- **Discussions**: GitHub Discussions for questions
- **Contributing**: See CONTRIBUTING.md (when available)
- **License**: MIT License (see LICENSE file)

## Conclusion

Artifact Manager bridges the gap between blockchain technology and practical document management needs. It provides the security and immutability of blockchain while maintaining the usability and features expected from modern document management systems.

Whether you're managing legal contracts, software documentation, research papers, or corporate policies, Artifact Manager gives you the tools to maintain control, ensure authenticity, and enable secure collaboration.

---

**Start your journey to tamper-proof document management today!**

For technical details, see [README.md](README.md)
For project philosophy, see [ABOUT.md](ABOUT.md)
For licensing, see [LICENSE](LICENSE)
