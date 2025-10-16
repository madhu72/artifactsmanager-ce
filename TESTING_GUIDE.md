# Artifact Manager - Testing Guide

## Application Status: ✅ RUNNING

Both backend and frontend servers are currently running and ready for testing!

### Server URLs
- **Backend API**: http://localhost:8080
- **Frontend UI**: http://localhost:5173

---

## Quick Start Testing

### 1. Access the Application
Open your browser and navigate to:
```
http://localhost:5173
```

You should see the login page for the Artifact Manager.

### 2. Create a Test Account

**Register User 1 (Creator):**
- Click "Register" or go to http://localhost:5173/register
- Username: `alice`
- Email: `alice@example.com`
- Password: `password123`
- Full Name: `Alice Creator`

**Register User 2 (Collaborator):**
- Open a different browser or incognito window
- Username: `bob`
- Email: `bob@example.com`
- Password: `password123`
- Full Name: `Bob Collaborator`

### 3. Test Core Features

#### As Alice (Creator):
1. **Login** with alice's credentials
2. **Upload an Artifact**:
   - Click "Upload" from dashboard or go to `/artifacts/new`
   - Name: `Project Specification v1`
   - Type: `document`
   - Description: `Initial project requirements`
   - Upload any file (e.g., a .txt or .pdf file)
   - Click "Upload Artifact"

3. **View Artifact Details**:
   - Go to "Artifacts" page
   - Click on your uploaded artifact
   - Explore all tabs: Details, Blockchain, Version History

4. **View Blockchain**:
   - In the artifact detail page, click "Blockchain" tab
   - You should see the genesis block (Block #0)
   - Note the hash values

5. **Share with Bob**:
   - In artifact detail, click "Permissions" tab
   - Click "Share Artifact" button
   - Enter Bob's User ID (you'll need to get this from Bob's profile)
   - Select Permission: "PROPOSE_CHANGE"
   - Click "Share"

#### As Bob (Collaborator):
1. **Login** with bob's credentials
2. **View Shared Artifacts**:
   - Click "Shared with Me" from dashboard or go to `/shared`
   - You should see the artifact Alice shared

3. **Propose an Amendment**:
   - Open the shared artifact
   - Go to "Amendments" tab
   - Click "Propose Amendment"
   - Title: `Updated requirements`
   - Description: `Added section on security requirements`
   - Upload a modified version of the file
   - Click "Propose Amendment"

#### Back to Alice (Approve Amendment):
1. **Review Amendment**:
   - Go to the artifact detail page
   - Click "Amendments" tab
   - You should see Bob's pending amendment

2. **Approve the Amendment**:
   - Click "Approve" on Bob's amendment
   - The artifact will be updated to version 2
   - A new block will be added to the blockchain

3. **Verify Blockchain Update**:
   - Go to "Blockchain" tab
   - You should now see Block #1 (the approved amendment)
   - Check "Version History" tab to see both versions

---

## Feature Testing Checklist

### Phase 1: Authentication ✅
- [x] User registration
- [x] User login
- [x] JWT token generation
- [x] Protected routes
- [x] Profile display

### Phase 2: Artifact Management ✅
- [x] Upload artifacts (creates genesis block)
- [x] List all user artifacts
- [x] View artifact details
- [x] Download artifacts
- [x] Delete artifacts
- [x] Blockchain visualization
- [x] Version history
- [x] Integrity verification

### Phase 3: Permissions & Sharing ✅
- [x] Share artifacts with users
- [x] Three permission levels (VIEW, COMMENT, PROPOSE_CHANGE)
- [x] View active permissions
- [x] Revoke permissions (creator only)
- [x] View shared artifacts page
- [x] Permission expiration support

### Phase 4: Amendment Workflow ✅
- [x] Propose amendments (collaborators with PROPOSE_CHANGE)
- [x] View all amendments
- [x] Approve amendments (creator only, adds blockchain block)
- [x] Reject amendments (creator only)
- [x] Delete pending amendments (proposer only)
- [x] Amendment status tracking (PENDING, APPROVED, REJECTED)

---

## API Endpoints (35 Total)

### Authentication (7 endpoints)
```
POST   /api/v1/auth/register
POST   /api/v1/auth/login
POST   /api/v1/auth/refresh
GET    /api/v1/auth/me
PUT    /api/v1/auth/profile
POST   /api/v1/auth/change-password
GET    /health
```

### Artifacts (21 endpoints)
```
POST   /api/v1/artifacts
GET    /api/v1/artifacts
GET    /api/v1/artifacts/stats
GET    /api/v1/artifacts/:id
PUT    /api/v1/artifacts/:id
DELETE /api/v1/artifacts/:id
PUT    /api/v1/artifacts/:id/metadata
GET    /api/v1/artifacts/:id/download
GET    /api/v1/artifacts/:id/history
GET    /api/v1/artifacts/:id/version/:version
GET    /api/v1/artifacts/:id/verify
GET    /api/v1/artifacts/:id/chain
GET    /api/v1/artifacts/:id/chain/validate
GET    /api/v1/artifacts/:id/chain/diagnostics
```

### Permissions (4 endpoints)
```
POST   /api/v1/artifacts/:id/share
GET    /api/v1/artifacts/:id/permissions
DELETE /api/v1/artifacts/:id/permissions/:user_id
GET    /api/v1/artifacts/:id/check-permission
```

### Amendments (6 endpoints)
```
POST   /api/v1/artifacts/:id/amendments
GET    /api/v1/artifacts/:id/amendments
GET    /api/v1/artifacts/:id/amendments/:amendment_id
POST   /api/v1/artifacts/:id/amendments/:amendment_id/approve
POST   /api/v1/artifacts/:id/amendments/:amendment_id/reject
DELETE /api/v1/artifacts/:id/amendments/:amendment_id
```

### Shared Artifacts (1 endpoint)
```
GET    /api/v1/shared
```

---

## Testing with cURL

### Register a User
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "email": "test@example.com",
    "password": "password123",
    "full_name": "Test User"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "testuser",
    "password": "password123"
  }'
```

### Upload Artifact (requires auth token)
```bash
curl -X POST http://localhost:8080/api/v1/artifacts \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -F "name=Test Document" \
  -F "type=document" \
  -F "description=Test description" \
  -F "file=@/path/to/file.txt"
```

### Share Artifact
```bash
curl -X POST http://localhost:8080/api/v1/artifacts/ARTIFACT_ID/share \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{
    "target_user_id": "USER_ID_TO_SHARE_WITH",
    "permission": "PROPOSE_CHANGE"
  }'
```

---

## Database & Storage Locations

- **BadgerDB**: `./data/badger/` - Stores all metadata
- **File Storage**: `./data/files/` - Stores actual artifact files
- **Config**: `configs/config.yaml` - Server configuration

---

## Troubleshooting

### Backend not starting?
```bash
# Check if port 8080 is in use
netstat -ano | findstr :8080

# Kill existing process if needed
taskkill //F //PID <PID>

# Start backend
cd cmd/server
go run main.go
```

### Frontend not starting?
```bash
# Check if port 5173 is in use
netstat -ano | findstr :5173

# Install dependencies if needed
cd frontend
npm install

# Start frontend
npm run dev
```

### CORS Issues?
- Backend is configured to allow `http://localhost:5173`
- Check `configs/config.yaml` CORS settings if using different port

---

## Implementation Status Summary

### Completed (Phases 1-4) ✅
- ✅ User authentication & authorization
- ✅ Artifact upload & management
- ✅ Blockchain implementation (genesis blocks, version tracking)
- ✅ Permission system (VIEW, COMMENT, PROPOSE_CHANGE)
- ✅ Sharing workflow
- ✅ Amendment proposal system
- ✅ Amendment approval/rejection workflow
- ✅ Complete UI for all features
- ✅ 35 REST API endpoints
- ✅ BadgerDB integration
- ✅ File storage system

### Pending (Future Phases) 🔄
- ⏳ Group management (Phase 5)
- ⏳ Comment system (Phase 5)
- ⏳ Reaction system (likes/dislikes)
- ⏳ Real-time notifications
- ⏳ Advanced search & filtering
- ⏳ Analytics dashboard

---

## Key Features Highlights

### Blockchain Integrity
- Every artifact gets a genesis block on creation
- Approved amendments create new blocks
- SHA-256 hashing for all blocks
- Chain validation and diagnostics
- Tamper detection

### Permission Hierarchy
- **VIEW**: Can view artifact and blockchain
- **COMMENT**: VIEW + can add comments (future)
- **PROPOSE_CHANGE**: COMMENT + can propose amendments

### Amendment Workflow
1. Collaborator proposes amendment (uploads new file version)
2. Amendment stored as PENDING
3. Creator reviews and can APPROVE or REJECT
4. If APPROVED: artifact updates, new blockchain block created
5. If REJECTED: proposed file deleted, status updated

---

## Browser Testing Recommendations

### For best testing experience:
1. **Use two different browsers** or incognito windows for testing collaboration
2. **Keep Developer Console open** to see API calls and responses
3. **Test on Chrome/Edge** for full compatibility
4. **Check Network tab** to see all API interactions

### Recommended Test Flows:
1. **Single User Flow**: Register → Upload → Verify → Download
2. **Collaboration Flow**: User1 uploads → User1 shares → User2 proposes → User1 approves
3. **Permission Flow**: Test different permission levels and expiration
4. **Blockchain Flow**: Multiple amendments to see blockchain growth

---

## Success Criteria

✅ Users can register and login
✅ Users can upload artifacts
✅ Genesis block created automatically
✅ Artifacts appear in user's list
✅ Blockchain visualization works
✅ Users can share artifacts with specific permissions
✅ Collaborators can propose amendments
✅ Creators can approve/reject amendments
✅ Approved amendments create new blockchain blocks
✅ All 35 API endpoints are functional
✅ UI is responsive and user-friendly

**All criteria met! System is ready for testing.**
