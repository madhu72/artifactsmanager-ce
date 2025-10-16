# Artifact Manager

A blockchain-based document management system that ensures document authenticity, ownership, and tamper-proof version control. The system enables creators to maintain complete control over their digital artifacts while allowing collaborative feedback and approved amendments.

## Features

### Core Functionality
- **Blockchain-Based Version Control**: Every document change creates an immutable block in the blockchain
- **Creator-Centric Ownership**: Original creators maintain full control with approval-based amendments
- **Tamper-Proof Checksums**: SHA-256 checksums ensure document state preservation
- **Multi-Format Support**: Handle various file types (documents, code, images, PDFs, etc.)
- **Collaborative Workflow**: Users can view, comment, and propose changes based on permissions

### Permission System
Three-tier permission levels:
- **VIEW**: Can view the artifact
- **COMMENT**: Can view and add comments
- **PROPOSE_CHANGE**: Can propose amendments to the artifact

### Key Features
- **User Authentication**: JWT-based authentication with secure password hashing
- **Artifact Management**: Upload, download, update, and delete artifacts
- **Blockchain Verification**: Verify artifact integrity at any time
- **Version History**: Complete audit trail of all changes
- **Group Management**: Create groups and share artifacts with all members at once
- **Amendment Workflow**: Propose changes that require creator approval
- **Comments & Reactions**: Collaborate through comments and reactions
- **Share Management**: Fine-grained permission control for artifact sharing

## Technology Stack

### Backend
- **Language**: Go 1.21+
- **Framework**: Gin Gonic (HTTP web framework)
- **Database**: BadgerDB (embedded key-value store)
- **Blockchain**: Custom implementation using Go
- **Cryptography**: SHA-256 for checksums

### Frontend
- **Framework**: React 18+
- **Styling**: TailwindCSS
- **State Management**: React Context API
- **HTTP Client**: Axios
- **Build Tool**: Vite

## Project Structure

```
artifactmanager/
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
├── internal/
│   ├── api/
│   │   ├── handlers/               # HTTP handlers
│   │   ├── middleware/             # Auth, CORS, logging
│   │   └── routes.go               # Route definitions
│   ├── blockchain/
│   │   ├── block.go                # Block structure
│   │   ├── chain.go                # Blockchain logic
│   │   └── validation.go           # Chain verification
│   ├── db/
│   │   ├── badger.go               # BadgerDB client
│   │   ├── repositories/           # Data access layer
│   │   └── models/                 # Data models
│   ├── services/                   # Business logic
│   └── storage/
│       └── filesystem.go           # File storage handler
├── frontend/
│   ├── src/
│   │   ├── components/             # React components
│   │   ├── pages/                  # Page components
│   │   ├── services/               # API services
│   │   ├── context/                # React context
│   │   └── utils/                  # Utility functions
│   └── public/                     # Static assets
├── configs/
│   └── config.yaml                 # Configuration
└── data/                           # Runtime data (not in git)
    ├── badger/                     # Database files
    └── files/                      # Uploaded artifacts
```

## Installation

### Prerequisites
- Go 1.21 or higher
- Node.js 18+ and npm
- Git

### Backend Setup

1. Clone the repository:
```bash
git clone <repository-url>
cd artifactmanager
```

2. Install Go dependencies:
```bash
go mod download
```

3. Configure the application:
Edit `configs/config.yaml` with your settings (or use defaults)

4. Run the backend server:
```bash
go run cmd/server/main.go
```

The backend will start on `http://localhost:8080` by default.

### Frontend Setup

1. Navigate to the frontend directory:
```bash
cd frontend
```

2. Install dependencies:
```bash
npm install
```

3. Start the development server:
```bash
npm run dev
```

The frontend will start on `http://localhost:5173` by default.

## Configuration

Edit `configs/config.yaml`:

```yaml
server:
  host: "localhost"
  port: "8080"
  env: "development"

database:
  badger_path: "./data/badger"

storage:
  file_path: "./data/files"
  max_file_size_mb: 100

jwt:
  secret: "your-secret-key-change-in-production"
  expiration: "60m"
  refresh_expiration: "168h"

cors:
  allowed_origins:
    - "http://localhost:5173"

blockchain:
  difficulty: 2
```

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - Register new user
- `POST /api/v1/auth/login` - Login user
- `POST /api/v1/auth/refresh` - Refresh JWT token
- `GET /api/v1/auth/me` - Get current user info
- `PUT /api/v1/auth/profile` - Update user profile
- `POST /api/v1/auth/change-password` - Change password

### Artifacts
- `POST /api/v1/artifacts` - Create new artifact
- `GET /api/v1/artifacts` - List user's artifacts
- `GET /api/v1/artifacts/:id` - Get artifact details
- `PUT /api/v1/artifacts/:id` - Update artifact
- `DELETE /api/v1/artifacts/:id` - Delete artifact
- `GET /api/v1/artifacts/:id/download` - Download artifact
- `GET /api/v1/artifacts/:id/history` - Get version history
- `GET /api/v1/artifacts/:id/chain` - Get blockchain
- `GET /api/v1/artifacts/:id/verify` - Verify integrity

### Permissions
- `POST /api/v1/artifacts/:id/share` - Share with user by ID
- `POST /api/v1/artifacts/:id/share-by-email` - Share with user by email
- `POST /api/v1/artifacts/:id/share-with-group` - Share with group
- `GET /api/v1/artifacts/:id/permissions` - Get permissions
- `DELETE /api/v1/artifacts/:id/permissions/:user_id` - Revoke permission
- `GET /api/v1/artifacts/:id/check-permission` - Check user permission
- `GET /api/v1/shared` - Get artifacts shared with user

### Amendments
- `POST /api/v1/artifacts/:id/amendments` - Propose amendment
- `GET /api/v1/artifacts/:id/amendments` - List amendments
- `GET /api/v1/artifacts/:id/amendments/:amendment_id` - Get amendment
- `POST /api/v1/artifacts/:id/amendments/:amendment_id/approve` - Approve
- `POST /api/v1/artifacts/:id/amendments/:amendment_id/reject` - Reject
- `DELETE /api/v1/artifacts/:id/amendments/:amendment_id` - Delete

### Groups
- `POST /api/v1/groups` - Create group
- `GET /api/v1/groups` - List user's groups
- `GET /api/v1/groups/:id` - Get group details
- `PUT /api/v1/groups/:id` - Update group
- `DELETE /api/v1/groups/:id` - Delete group
- `POST /api/v1/groups/:id/members` - Add member
- `DELETE /api/v1/groups/:id/members/:user_id` - Remove member

### Comments & Reactions
- `POST /api/v1/artifacts/:id/comments` - Add comment
- `GET /api/v1/artifacts/:id/comments` - Get comments
- `POST /api/v1/artifacts/:id/reactions` - Add reaction
- `GET /api/v1/artifacts/:id/reactions` - Get reactions

## Usage

### Creating an Artifact
1. Register/Login to the application
2. Navigate to "Artifacts" page
3. Click "Create Artifact"
4. Upload file and provide details
5. Submit to create genesis block in blockchain

### Sharing an Artifact
1. Open artifact detail page
2. Go to "Permissions" tab
3. Click "Share Artifact"
4. Choose "Share with User" or "Share with Group"
5. Select permission level (VIEW, COMMENT, PROPOSE_CHANGE)
6. Optionally set expiration date
7. Submit to grant permissions

### Proposing an Amendment
1. Open a shared artifact (must have PROPOSE_CHANGE permission)
2. Go to "Amendments" tab
3. Click "Propose Amendment"
4. Upload modified file and provide description
5. Submit for creator review

### Approving an Amendment
1. Open your artifact detail page
2. Go to "Amendments" tab
3. Review pending amendments
4. Compare changes
5. Approve or Reject
6. Approval creates new blockchain block and version

## Security Features

- **JWT Authentication**: Secure token-based authentication
- **Password Hashing**: bcrypt with cost factor 12
- **Permission Checks**: Both frontend and backend validation
- **Blockchain Integrity**: Tamper detection through hash verification
- **Digital Signatures**: Every blockchain entry is signed
- **Access Control**: Role-based permissions (Creator, Collaborator, Viewer)
- **Input Validation**: All API inputs are validated

## Development

### Running Tests
```bash
# Backend tests
go test ./...

# Frontend tests
cd frontend
npm test
```

### Building for Production

Backend:
```bash
go build -o artifactmanager cmd/server/main.go
```

Frontend:
```bash
cd frontend
npm run build
```

## Blockchain Architecture

Each artifact has its own blockchain that tracks:
- **Genesis Block**: Initial artifact creation
- **Update Blocks**: Approved amendments
- **Share Blocks**: Permission grants
- **Revoke Blocks**: Permission revocations

Block structure:
- Index: Block number
- Timestamp: Unix timestamp
- Previous Hash: Links to previous block
- Current Hash: SHA-256 hash of block
- Document Hash: SHA-256 checksum of artifact
- Version: Artifact version number
- Action: CREATE, UPDATE, SHARE, REVOKE
- Actor ID: User who performed action
- Metadata: Additional action-specific data

## Future Enhancements

- [ ] Advanced search with full-text indexing
- [ ] Real-time notifications
- [ ] Activity feed for shared artifacts
- [ ] Webhook integration for external systems
- [ ] Export/Import functionality
- [ ] Analytics dashboard
- [ ] Mobile applications
- [ ] IPFS integration for decentralized storage
- [ ] Smart contracts for automated workflows

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For issues, questions, or contributions, please open an issue in the GitHub repository.

## Acknowledgments

- Built with Go and React
- Uses BadgerDB for embedded storage
- Implements custom blockchain for version control
- Inspired by the need for tamper-proof document management
