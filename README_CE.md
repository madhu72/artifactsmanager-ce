# Artifacts Manager - Community Edition (CE)

## Overview

This is the **Community Edition** of Artifacts Manager - an open-source, blockchain-based document management system powered by BadgerDB.

## Current Status

- **Edition**: Community Edition (CE)
- **Database**: BadgerDB (embedded key-value store)
- **License**: MIT (Open Source)
- **Core Library**: Uses `artifactsmanager-core` v1.0.0 (located at `../artifactsmanager-core`)

## Architecture

This project is part of a three-project architecture:

```
artifactsmanager-core (v1.0.0)
    ├── Shared models, repository interfaces, blockchain logic
    ├── Zero external dependencies
    └── MIT Licensed
         ↓ (used by)
artifactmanager (THIS PROJECT - CE)
    ├── BadgerDB repository implementations
    ├── REST API with Gin framework
    ├── React frontend with TailwindCSS
    └── MIT Licensed
         ↓ (future)
artifactsmanager-ee (Enterprise Edition)
    ├── GORM repository implementations
    ├── PostgreSQL/MySQL/SQLite support
    ├── Advanced features (RBAC, SSO, Analytics)
    └── Commercial License
```

## Features (CE)

### Core Features
- ✅ User authentication (JWT-based)
- ✅ Artifact management (create, read, update, delete)
- ✅ Blockchain-based version control
- ✅ SHA-256 checksums for tamper detection
- ✅ Permission system (VIEW, COMMENT, PROPOSE_CHANGE)
- ✅ Amendment workflow (propose changes, approve/reject)
- ✅ Group management for team sharing
- ✅ Comments and reactions
- ✅ Shareable links with expiration
- ✅ Full-text search with Bleve
- ✅ Multi-format support (documents, code, images, videos)

### Database
- **BadgerDB**: Embedded LSM-tree key-value store
  - No external database server required
  - Single binary deployment
  - Fast read/write performance
  - Automatic persistence

### Frontend
- **React 18+** with modern hooks
- **TailwindCSS** for styling
- **Axios** for API calls
- **Context API** for state management
- Responsive design
- Dark mode support

## Installation

### Prerequisites
- Go 1.25.1 or higher
- Node.js 18+ and npm (for frontend)

### Backend Setup

```bash
# Clone the repository
cd E:\GolandProjects\artifactmanager

# Install dependencies
go mod download

# Run the server
go run cmd/server/main.go
```

The server will start on `http://localhost:8080`

### Frontend Setup

```bash
# Navigate to frontend directory
cd frontend

# Install dependencies
npm install

# Start development server
npm run dev
```

The frontend will be available at `http://localhost:5173`

## Configuration

Edit `configs/config.yaml`:

```yaml
server:
  port: 8080
  host: "0.0.0.0"

database:
  path: "./data/badger"  # BadgerDB data directory

jwt:
  secret: "your-secret-key-change-in-production"
  expiration: 3600  # 1 hour in seconds

storage:
  path: "./data/files"  # File storage directory
  max_size: 104857600  # 100MB max file size

cors:
  allowed_origins:
    - "http://localhost:5173"
    - "http://localhost:3000"
```

## Project Structure

```
artifactmanager/ (CE Edition)
├── cmd/
│   └── server/main.go              # Application entry point
├── internal/
│   ├── api/
│   │   ├── handlers/               # HTTP request handlers
│   │   ├── middleware/             # Auth, CORS, logging
│   │   └── routes.go               # Route definitions
│   ├── blockchain/                 # Blockchain implementation
│   ├── crypto/                     # Cryptography utilities
│   ├── db/
│   │   ├── models/                 # Data models
│   │   └── repositories/           # BadgerDB implementations
│   ├── services/                   # Business logic
│   └── storage/                    # File storage
├── frontend/                       # React application
│   ├── src/
│   │   ├── components/
│   │   ├── pages/
│   │   ├── services/
│   │   └── utils/
│   ├── public/
│   └── package.json
├── configs/
│   └── config.yaml                 # Configuration file
├── pkg/
│   └── utils/                      # Shared utilities
├── go.mod                          # Go dependencies
├── LICENSE                         # MIT License
└── README.md                       # This file
```

## API Endpoints

### Authentication
- `POST /api/auth/register` - Register new user
- `POST /api/auth/login` - Login user
- `GET /api/auth/me` - Get current user
- `PUT /api/auth/profile` - Update profile
- `POST /api/auth/change-password` - Change password

### Artifacts
- `POST /api/artifacts` - Create artifact
- `GET /api/artifacts` - List artifacts
- `GET /api/artifacts/:id` - Get artifact details
- `GET /api/artifacts/:id/chain` - Get blockchain
- `PUT /api/artifacts/:id/metadata` - Update metadata
- `DELETE /api/artifacts/:id` - Delete artifact

### Permissions
- `POST /api/artifacts/:id/share` - Share artifact
- `GET /api/artifacts/:id/permissions` - List permissions
- `DELETE /api/artifacts/:id/permissions/:user_id` - Revoke permission

### Amendments
- `POST /api/artifacts/:id/amendments` - Propose amendment
- `GET /api/artifacts/:id/amendments` - List amendments
- `POST /api/amendments/:id/approve` - Approve amendment
- `POST /api/amendments/:id/reject` - Reject amendment

### Comments & Reactions
- `POST /api/artifacts/:id/comments` - Add comment
- `GET /api/artifacts/:id/comments` - Get comments
- `POST /api/artifacts/:id/reactions` - Add reaction
- `GET /api/artifacts/:id/reactions` - Get reactions

### Groups
- `POST /api/groups` - Create group
- `GET /api/groups` - List groups
- `POST /api/groups/:id/members` - Add member
- `DELETE /api/groups/:id/members/:user_id` - Remove member

## Development

### Running Tests

```bash
# Backend tests
go test ./...

# Frontend tests
cd frontend && npm test
```

### Building for Production

```bash
# Build backend
go build -o artifactmanager cmd/server/main.go

# Build frontend
cd frontend && npm run build
```

## CE vs EE Comparison

| Feature | Community Edition (CE) | Enterprise Edition (EE) |
|---------|----------------------|-------------------------|
| **Database** | BadgerDB (embedded) | PostgreSQL, MySQL, SQLite |
| **User Management** | Basic | Advanced with RBAC |
| **Authentication** | JWT | JWT + SSO + LDAP + MFA |
| **Blockchain** | ✅ Full support | ✅ Full support |
| **Permissions** | Basic (3 levels) | Advanced (role-based) |
| **Analytics** | ❌ | ✅ Advanced dashboards |
| **Audit Logs** | Basic | ✅ Comprehensive |
| **Multi-tenancy** | ❌ | ✅ Full support |
| **External Storage** | Local filesystem | ✅ S3, Azure, GCP |
| **Backup/Restore** | Manual | ✅ Automated |
| **Support** | Community | ✅ Commercial |
| **License** | MIT (Free) | Commercial |
| **Deployment** | Single binary | Distributed |

## Upgrading to EE

To upgrade to Enterprise Edition:

1. Export your data from CE
2. Install EE edition
3. Configure PostgreSQL/MySQL database
4. Import data to EE
5. Configure enterprise features (RBAC, SSO, etc.)

Contact us for migration assistance.

## Contributing

This is an open-source project! Contributions are welcome.

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Contribution Guidelines

- Follow Go best practices
- Write tests for new features
- Update documentation
- Ensure all tests pass
- Follow existing code style

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Core Library

This project uses the [artifactsmanager-core](../artifactsmanager-core) library for shared functionality.

The core library is located at:
```
E:\GolandProjects\artifactsmanager-core
```

And includes:
- Data models (User, Artifact, Blockchain, etc.)
- Repository interfaces
- Blockchain logic
- Edition management

## Support

- **Documentation**: See docs in this repository
- **Issues**: [GitHub Issues](https://github.com/madhu72/artifactmanager/issues)
- **Discussions**: [GitHub Discussions](https://github.com/madhu72/artifactmanager/discussions)
- **Community**: Join our community channels

## Roadmap

### Version 1.1 (Planned)
- [ ] Improved search capabilities
- [ ] Export/import functionality
- [ ] Enhanced UI/UX
- [ ] Performance optimizations
- [ ] Mobile app (Progressive Web App)

### Version 2.0 (Future)
- [ ] Plugin system
- [ ] Webhook integrations
- [ ] Advanced analytics (CE limited)
- [ ] API rate limiting
- [ ] GraphQL API

## Acknowledgments

- Built with [Go](https://golang.org)
- Powered by [BadgerDB](https://github.com/dgraph-io/badger)
- Frontend with [React](https://reactjs.org) and [TailwindCSS](https://tailwindcss.com)
- Web framework: [Gin](https://github.com/gin-gonic/gin)
- Search: [Bleve](https://github.com/blevesearch/bleve)

---

**Artifacts Manager CE** - Open Source Document Management with Blockchain
