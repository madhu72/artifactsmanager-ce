import api from './api';

const permissionService = {
  // Share artifact with users
  shareArtifact: async (artifactId, targetUserId, permission, expiresAt = null) => {
    const response = await api.post(`/artifacts/${artifactId}/share`, {
      target_user_id: targetUserId,
      permission,
      expires_at: expiresAt
    });
    return response.data;
  },

  // Share artifact with users by email
  shareArtifactByEmail: async (artifactId, targetEmail, permission, expiresAt = null) => {
    const response = await api.post(`/artifacts/${artifactId}/share-by-email`, {
      target_email: targetEmail,
      permission,
      expires_at: expiresAt
    });
    return response.data;
  },

  // Share artifact with group
  shareWithGroup: async (artifactId, groupId, permission, expiresAt = null) => {
    const response = await api.post(`/artifacts/${artifactId}/share-with-group`, {
      group_id: groupId,
      permission,
      expires_at: expiresAt
    });
    return response.data;
  },

  // Get all permissions for an artifact
  getArtifactPermissions: async (artifactId) => {
    const response = await api.get(`/artifacts/${artifactId}/permissions`);
    return response.data;
  },

  // Revoke permission
  revokePermission: async (artifactId, userId) => {
    const response = await api.delete(`/artifacts/${artifactId}/permissions/${userId}`);
    return response.data;
  },

  // Check if user has permission
  checkPermission: async (artifactId, permissionType = 'VIEW') => {
    const response = await api.get(`/artifacts/${artifactId}/check-permission`, {
      params: { type: permissionType }
    });
    return response.data;
  },

  // Get artifacts shared with current user
  getSharedArtifacts: async () => {
    const response = await api.get('/shared');
    return response.data;
  }
};

export default permissionService;
