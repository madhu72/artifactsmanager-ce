import api from './api';

const groupService = {
  // Create a new group
  createGroup: async (data) => {
    const response = await api.post('/groups', data);
    return response.data;
  },

  // Get all groups for current user
  getUserGroups: async () => {
    const response = await api.get('/groups');
    return response.data;
  },

  // Get a single group by ID
  getGroup: async (id) => {
    const response = await api.get(`/groups/${id}`);
    return response.data;
  },

  // Update a group
  updateGroup: async (id, data) => {
    const response = await api.put(`/groups/${id}`, data);
    return response.data;
  },

  // Delete a group
  deleteGroup: async (id) => {
    const response = await api.delete(`/groups/${id}`);
    return response.data;
  },

  // Add a member to a group by email
  addMember: async (id, email) => {
    const response = await api.post(`/groups/${id}/members`, { email: email });
    return response.data;
  },

  // Remove a member from a group
  removeMember: async (id, userId) => {
    const response = await api.delete(`/groups/${id}/members/${userId}`);
    return response.data;
  },
};

export default groupService;
