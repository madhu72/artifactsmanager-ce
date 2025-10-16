import api from './api';

const commentService = {
  // Create a new comment
  createComment: async (artifactId, data) => {
    const response = await api.post(`/artifacts/${artifactId}/comments`, data);
    return response.data;
  },

  // Get all comments for an artifact
  getArtifactComments: async (artifactId) => {
    const response = await api.get(`/artifacts/${artifactId}/comments`);
    return response.data;
  },

  // Get a single comment
  getComment: async (artifactId, commentId) => {
    const response = await api.get(`/artifacts/${artifactId}/comments/${commentId}`);
    return response.data;
  },

  // Update a comment
  updateComment: async (artifactId, commentId, data) => {
    const response = await api.put(`/artifacts/${artifactId}/comments/${commentId}`, data);
    return response.data;
  },

  // Delete a comment
  deleteComment: async (artifactId, commentId) => {
    const response = await api.delete(`/artifacts/${artifactId}/comments/${commentId}`);
    return response.data;
  },

  // Get replies to a comment
  getCommentReplies: async (artifactId, commentId) => {
    const response = await api.get(`/artifacts/${artifactId}/comments/${commentId}/replies`);
    return response.data;
  },
};

export default commentService;
