import api from './api';

const shareLinkService = {
  // Create a new shareable link
  createLink: async (artifactId, linkData) => {
    try {
      const response = await api.post(`/artifacts/${artifactId}/share-links`, linkData);
      return response.data;
    } catch (error) {
      throw error.response?.data?.error || 'Failed to create shareable link';
    }
  },

  // Get all links for an artifact
  getArtifactLinks: async (artifactId) => {
    try {
      const response = await api.get(`/artifacts/${artifactId}/share-links`);
      return response.data;
    } catch (error) {
      throw error.response?.data?.error || 'Failed to get artifact links';
    }
  },

  // Get all links created by the current user
  getUserLinks: async () => {
    try {
      const response = await api.get('/my-share-links');
      return response.data;
    } catch (error) {
      throw error.response?.data?.error || 'Failed to get user links';
    }
  },

  // Get public link info (no auth required)
  getLinkInfo: async (token) => {
    try {
      const response = await api.get(`/share/${token}/info`);
      return response.data;
    } catch (error) {
      throw error.response?.data?.error || 'Failed to get link info';
    }
  },

  // Revoke a link (deactivate)
  revokeLink: async (linkId) => {
    try {
      const response = await api.post(`/share-links/${linkId}/revoke`);
      return response.data;
    } catch (error) {
      throw error.response?.data?.error || 'Failed to revoke link';
    }
  },

  // Reactivate a link (re-enable)
  reactivateLink: async (linkId) => {
    try {
      const response = await api.post(`/share-links/${linkId}/reactivate`);
      return response.data;
    } catch (error) {
      throw error.response?.data?.error || 'Failed to reactivate link';
    }
  },

  // Delete a link permanently
  deleteLink: async (linkId) => {
    try {
      const response = await api.delete(`/share-links/${linkId}`);
      return response.data;
    } catch (error) {
      throw error.response?.data?.error || 'Failed to delete link';
    }
  },

  // Get download URL for a token
  getDownloadUrl: (token) => {
    return `${api.defaults.baseURL}/share/${token}`;
  }
};

export default shareLinkService;
