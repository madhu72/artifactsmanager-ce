import api from './api';

const amendmentService = {
  // Propose an amendment
  proposeAmendment: async (artifactId, title, description, file) => {
    const formData = new FormData();
    formData.append('title', title);
    formData.append('description', description);
    formData.append('file', file);

    const response = await api.post(`/artifacts/${artifactId}/amendments`, formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    });
    return response.data;
  },

  // Get all amendments for an artifact
  getAmendments: async (artifactId) => {
    const response = await api.get(`/artifacts/${artifactId}/amendments`);
    return response.data;
  },

  // Get specific amendment
  getAmendment: async (artifactId, amendmentId) => {
    const response = await api.get(`/artifacts/${artifactId}/amendments/${amendmentId}`);
    return response.data;
  },

  // Approve amendment (creator only)
  approveAmendment: async (artifactId, amendmentId) => {
    const response = await api.post(`/artifacts/${artifactId}/amendments/${amendmentId}/approve`);
    return response.data;
  },

  // Reject amendment (creator only)
  rejectAmendment: async (artifactId, amendmentId) => {
    const response = await api.post(`/artifacts/${artifactId}/amendments/${amendmentId}/reject`);
    return response.data;
  },

  // Delete amendment (proposer only)
  deleteAmendment: async (artifactId, amendmentId) => {
    const response = await api.delete(`/artifacts/${artifactId}/amendments/${amendmentId}`);
    return response.data;
  },

  // Download amendment file
  downloadAmendment: async (artifactId, amendmentId) => {
    const response = await api.get(`/artifacts/${artifactId}/amendments/${amendmentId}/download`, {
      responseType: 'blob'
    });
    return response;
  }
};

export default amendmentService;
