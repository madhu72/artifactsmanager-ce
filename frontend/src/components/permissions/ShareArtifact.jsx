import { useState, useEffect } from 'react';
import permissionService from '../../services/permissionService';
import groupService from '../../services/groupService';

const ShareArtifact = ({ artifactId, isOpen, onClose, onSuccess }) => {
  const [shareMode, setShareMode] = useState('user'); // 'user' or 'group'
  const [formData, setFormData] = useState({
    targetEmail: '',
    groupId: '',
    permission: 'VIEW',
    expiresAt: ''
  });
  const [groups, setGroups] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState('');

  // Load user's groups when component opens
  useEffect(() => {
    if (isOpen) {
      loadGroups();
    }
  }, [isOpen]);

  const loadGroups = async () => {
    try {
      const response = await groupService.getUserGroups();
      setGroups(response.groups || []);
    } catch (err) {
      console.error('Failed to load groups:', err);
    }
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    setError('');
    setSuccess('');
    setLoading(true);

    try {
      // Convert expiration to Unix timestamp if provided
      const expiresAt = formData.expiresAt
        ? new Date(formData.expiresAt).getTime() / 1000
        : 0;

      let result;
      if (shareMode === 'user') {
        result = await permissionService.shareArtifactByEmail(
          artifactId,
          formData.targetEmail,
          formData.permission,
          expiresAt
        );

        // Show success message with shared user info
        if (result.shared_with) {
          setSuccess(`Successfully shared with ${result.shared_with.username} (${result.shared_with.email})`);
        }
      } else {
        // Group sharing
        result = await permissionService.shareWithGroup(
          artifactId,
          formData.groupId,
          formData.permission,
          expiresAt
        );

        // Show success message with member count
        const group = groups.find(g => g.id === formData.groupId);
        setSuccess(`Successfully shared with group "${group?.name}" (${result.members_count} members)`);
      }

      // Reset form after short delay to show success message
      setTimeout(() => {
        setFormData({ targetEmail: '', groupId: '', permission: 'VIEW', expiresAt: '' });
        setSuccess('');
        onSuccess?.();
        onClose();
      }, 2000);
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to share artifact');
    } finally {
      setLoading(false);
    }
  };

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
      <div className="bg-white rounded-lg shadow-xl p-6 w-full max-w-md">
        <div className="flex justify-between items-center mb-4">
          <h2 className="text-2xl font-bold text-gray-800">Share Artifact</h2>
          <button
            onClick={onClose}
            className="text-gray-500 hover:text-gray-700"
          >
            ✕
          </button>
        </div>

        {/* Tab Switcher */}
        <div className="flex border-b border-gray-200 mb-4">
          <button
            type="button"
            onClick={() => setShareMode('user')}
            className={`flex-1 py-2 text-center font-medium transition-colors ${
              shareMode === 'user'
                ? 'text-blue-600 border-b-2 border-blue-600'
                : 'text-gray-500 hover:text-gray-700'
            }`}
          >
            Share with User
          </button>
          <button
            type="button"
            onClick={() => setShareMode('group')}
            className={`flex-1 py-2 text-center font-medium transition-colors ${
              shareMode === 'group'
                ? 'text-blue-600 border-b-2 border-blue-600'
                : 'text-gray-500 hover:text-gray-700'
            }`}
          >
            Share with Group
          </button>
        </div>

        {error && (
          <div className="mb-4 p-3 bg-red-100 border border-red-400 text-red-700 rounded">
            {error}
          </div>
        )}

        {success && (
          <div className="mb-4 p-3 bg-green-100 border border-green-400 text-green-700 rounded">
            {success}
          </div>
        )}

        <form onSubmit={handleSubmit}>
          {shareMode === 'user' ? (
            <div className="mb-4">
              <label className="block text-gray-700 font-medium mb-2">
                User Email
              </label>
              <input
                type="email"
                value={formData.targetEmail}
                onChange={(e) => setFormData({ ...formData, targetEmail: e.target.value })}
                className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                placeholder="user@example.com"
                required
              />
              <p className="text-sm text-gray-500 mt-1">
                Enter the email address of the user you want to share this artifact with
              </p>
            </div>
          ) : (
            <div className="mb-4">
              <label className="block text-gray-700 font-medium mb-2">
                Select Group
              </label>
              <select
                value={formData.groupId}
                onChange={(e) => setFormData({ ...formData, groupId: e.target.value })}
                className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                required
              >
                <option value="">-- Select a group --</option>
                {groups.map((group) => (
                  <option key={group.id} value={group.id}>
                    {group.name} ({group.members?.length || 0} members)
                  </option>
                ))}
              </select>
              <p className="text-sm text-gray-500 mt-1">
                All group members will receive the selected permission level
              </p>
            </div>
          )}

          <div className="mb-4">
            <label className="block text-gray-700 font-medium mb-2">
              Permission Level
            </label>
            <select
              value={formData.permission}
              onChange={(e) => setFormData({ ...formData, permission: e.target.value })}
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
            >
              <option value="VIEW">View Only</option>
              <option value="COMMENT">View & Comment</option>
              <option value="PROPOSE_CHANGE">View, Comment & Propose Changes</option>
            </select>
            <div className="text-sm text-gray-600 mt-2 space-y-1">
              <p><strong>VIEW:</strong> Can view the artifact</p>
              <p><strong>COMMENT:</strong> Can view and add comments</p>
              <p><strong>PROPOSE_CHANGE:</strong> Can propose amendments to the artifact</p>
            </div>
          </div>

          <div className="mb-6">
            <label className="block text-gray-700 font-medium mb-2">
              Expiration Date (Optional)
            </label>
            <input
              type="datetime-local"
              value={formData.expiresAt}
              onChange={(e) => setFormData({ ...formData, expiresAt: e.target.value })}
              className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
            />
            <p className="text-sm text-gray-500 mt-1">
              Leave empty for permanent access
            </p>
          </div>

          <div className="flex justify-end space-x-3">
            <button
              type="button"
              onClick={onClose}
              className="px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50"
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={loading}
              className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 disabled:bg-gray-400"
            >
              {loading ? 'Sharing...' : 'Share'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
};

export default ShareArtifact;
