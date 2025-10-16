# Test Share Artifact Workflow

## Issue
Shared artifacts are not appearing in the "Shared with Me" page after being shared.

## Steps to Test

### 1. Create Two Users
- User A (Creator): testuser1
- User B (Recipient): testuser2

### 2. User A Creates an Artifact
- Login as testuser1
- Upload an artifact (e.g., document, code file)
- Note the artifact ID

### 3. User A Shares with User B
- Navigate to artifact detail page
- Click "Share Artifact" button
- Enter User B's ID (testuser2's user ID)
- Select permission level (e.g., VIEW)
- Click "Share"

### 4. User B Checks Shared Artifacts
- Login as testuser2
- Navigate to "Shared with Me" page
- **Expected**: Should see the artifact shared by User A
- **Actual**: No artifacts appear

## Potential Issues to Investigate

1. **User ID vs Username Confusion**
   - ShareArtifact component asks for "User ID"
   - Users don't know other users' IDs (UUIDs)
   - Should use email or username instead

2. **Permission Storage**
   - Check if permission is actually created in BadgerDB
   - Verify permission repository Create() method works

3. **GetSharedArtifacts Logic**
   - Verify GetByUser() in permission_repo.go
   - Check if artifacts are properly retrieved

4. **Data Format Issues**
   - Frontend expects `artifacts` array
   - Backend returns `artifacts` with `count`
   - Check if null/empty handling is correct

## Recommended Fixes

### Fix 1: Add User Lookup by Email/Username
Create an endpoint to allow sharing by email instead of user ID:
- POST /artifacts/:id/share-by-email
- Lookup user by email, then create permission

### Fix 2: Add User Search/Autocomplete
- GET /users/search?q=email@example.com
- Returns user suggestions for sharing

### Fix 3: Improve Error Handling
- Show clear error messages if user not found
- Show success message with user details when shared

### Fix 4: Add Sharing Confirmation
- Show who the artifact was shared with
- Display their email/username, not just ID
