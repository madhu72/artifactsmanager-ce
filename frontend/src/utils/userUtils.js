import api from '../services/api';

// Cache for user information
const userCache = new Map();

/**
 * Fetch user information by ID with caching
 * @param {string} userId - The user ID to fetch
 * @returns {Promise<Object>} User object with username and other details
 */
export const getUserInfo = async (userId) => {
  if (!userId) return null;

  // Check cache first
  if (userCache.has(userId)) {
    return userCache.get(userId);
  }

  try {
    const response = await api.get(`/users/${userId}`);
    const userInfo = response.data.user;

    // Cache the result
    userCache.set(userId, userInfo);

    return userInfo;
  } catch (error) {
    console.error(`Failed to fetch user ${userId}:`, error);
    // Return a fallback object
    return { username: userId.substring(0, 8) + '...', id: userId };
  }
};

/**
 * Fetch usernames for multiple user IDs
 * @param {string[]} userIds - Array of user IDs
 * @returns {Promise<Map<string, Object>>} Map of userId to user info
 */
export const getUserInfoBatch = async (userIds) => {
  const uniqueIds = [...new Set(userIds)].filter(id => id);
  const results = new Map();

  await Promise.all(
    uniqueIds.map(async (userId) => {
      const userInfo = await getUserInfo(userId);
      if (userInfo) {
        results.set(userId, userInfo);
      }
    })
  );

  return results;
};

/**
 * Get display name for a user (prefers full_name, falls back to username)
 * @param {Object} userInfo - User information object
 * @returns {string} Display name
 */
export const getDisplayName = (userInfo) => {
  if (!userInfo) return 'Unknown';
  return userInfo.profile?.full_name || userInfo.username || 'Unknown';
};

/**
 * Clear the user cache (useful when logging out)
 */
export const clearUserCache = () => {
  userCache.clear();
};
