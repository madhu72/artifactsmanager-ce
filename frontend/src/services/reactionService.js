import api from './api';

const reactionService = {
  // Add or update a reaction
  addReaction: async (artifactId, data) => {
    const response = await api.post(`/artifacts/${artifactId}/reactions`, data);
    return response.data;
  },

  // Remove a reaction
  removeReaction: async (artifactId) => {
    const response = await api.delete(`/artifacts/${artifactId}/reactions`);
    return response.data;
  },

  // Get reaction summary for an artifact
  getReactionSummary: async (artifactId) => {
    const response = await api.get(`/artifacts/${artifactId}/reactions`);
    return response.data;
  },
};

export default reactionService;
