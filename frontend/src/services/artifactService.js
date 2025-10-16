import api from './api';

const artifactService = {
  // Create a new artifact
  createArtifact: async (formData) => {
    // Don't set Content-Type explicitly - let axios set it with the boundary for multipart
    const response = await api.post('/artifacts', formData);
    return response.data;
  },

  // Get all artifacts
  getArtifacts: async (params = {}) => {
    const response = await api.get('/artifacts', { params });
    return response.data;
  },

  // Get a single artifact by ID
  getArtifact: async (id) => {
    const response = await api.get(`/artifacts/${id}`);
    return response.data;
  },

  // Update artifact (new version)
  updateArtifact: async (id, formData) => {
    // Don't set Content-Type explicitly - let axios set it with the boundary for multipart
    const response = await api.put(`/artifacts/${id}`, formData);
    return response.data;
  },

  // Update artifact metadata only
  updateArtifactMetadata: async (id, data) => {
    const response = await api.put(`/artifacts/${id}/metadata`, data);
    return response.data;
  },

  // Delete artifact
  deleteArtifact: async (id) => {
    const response = await api.delete(`/artifacts/${id}`);
    return response.data;
  },

  // Get artifact version history
  getArtifactHistory: async (id) => {
    const response = await api.get(`/artifacts/${id}/history`);
    return response.data;
  },

  // Get specific version
  getArtifactVersion: async (id, version) => {
    const response = await api.get(`/artifacts/${id}/version/${version}`);
    return response.data;
  },

  // Verify artifact integrity
  verifyArtifact: async (id) => {
    const response = await api.get(`/artifacts/${id}/verify`);
    return response.data;
  },

  // Get blockchain for artifact
  getArtifactChain: async (id) => {
    const response = await api.get(`/artifacts/${id}/chain`);
    return response.data;
  },

  // Validate blockchain
  validateArtifactChain: async (id) => {
    const response = await api.get(`/artifacts/${id}/chain/validate`);
    return response.data;
  },

  // Get chain diagnostics
  getChainDiagnostics: async (id) => {
    const response = await api.get(`/artifacts/${id}/chain/diagnostics`);
    return response.data;
  },

  // Download artifact
  downloadArtifact: async (id) => {
    const response = await api.get(`/artifacts/${id}/download`, {
      responseType: 'blob',
    });
    return response;
  },

  // Get artifact stats
  getArtifactStats: async () => {
    const response = await api.get('/artifacts/stats');
    return response.data;
  },
};

export default artifactService;
