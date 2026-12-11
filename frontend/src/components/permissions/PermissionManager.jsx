import { useState, useEffect, useCallback } from 'react';
import permissionService from '../../services/permissionService';
import ConfirmDialog from '../common/ConfirmDialog';

const PermissionManager = ({ artifactId, isCreator }) => {
  const [permissions, setPermissions] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [confirmDialog, setConfirmDialog] = useState({ isOpen: false, userId: null });

  const loadPermissions = useCallback(async () => {
    try {
      setLoading(true);
      const response = await permissionService.getArtifactPermissions(artifactId);
      setPermissions(response.permissions || []);
    } catch {
      setError('Failed to load permissions');
    } finally {
      setLoading(false);
    }
  }, [artifactId]);

  useEffect(() => {
    loadPermissions();
  }, [loadPermissions]);

  const handleRevoke = async () => {
    try {
      await permissionService.revokePermission(artifactId, confirmDialog.userId);
      await loadPermissions(); // Reload permissions
      setConfirmDialog({ isOpen: false, userId: null });
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to revoke permission');
      setConfirmDialog({ isOpen: false, userId: null });
    }
  };

  const openRevokeDialog = (userId) => {
    setConfirmDialog({ isOpen: true, userId });
  };

  const formatDate = (timestamp) => {
    if (!timestamp) return 'Never';
    return new Date(timestamp).toLocaleString();
  };

  const getPermissionBadgeColor = (permission) => {
    switch (permission) {
      case 'VIEW':
        return 'bg-blue-100 text-blue-800';
      case 'COMMENT':
        return 'bg-green-100 text-green-800';
      case 'PROPOSE_CHANGE':
        return 'bg-purple-100 text-purple-800';
      default:
        return 'bg-gray-100 text-gray-800';
    }
  };

  if (loading) {
    return <div className="text-center py-4">Loading permissions...</div>;
  }

  if (error) {
    return <div className="text-red-600 py-4">{error}</div>;
  }

  if (permissions.length === 0) {
    return (
      <div className="text-center py-8 text-gray-500">
        <p>No permissions granted yet</p>
        {isCreator && <p className="text-sm mt-2">Click "Share" to grant access to others</p>}
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <h3 className="text-lg font-semibold text-gray-800 mb-4">
        Active Permissions ({permissions.length})
      </h3>

      <div className="space-y-2">
        {permissions.map((perm) => (
          <div
            key={perm.id}
            className="flex items-center justify-between p-4 border border-gray-200 rounded-lg hover:bg-gray-50"
          >
            <div className="flex-1">
              <div className="flex items-center space-x-3">
                <span className="font-medium text-gray-800">
                  User: {perm.user_id}
                </span>
                <span
                  className={`px-2 py-1 rounded-full text-xs font-medium ${getPermissionBadgeColor(
                    perm.permission
                  )}`}
                >
                  {perm.permission}
                </span>
              </div>
              <div className="text-sm text-gray-500 mt-1 space-x-4">
                <span>Granted: {formatDate(perm.granted_at)}</span>
                {perm.expires_at && (
                  <span className="text-orange-600">
                    Expires: {formatDate(perm.expires_at)}
                  </span>
                )}
              </div>
              <div className="text-xs text-gray-400 mt-1">
                Granted by: {perm.granted_by}
              </div>
            </div>

            {isCreator && (
              <button
                onClick={() => openRevokeDialog(perm.user_id)}
                className="ml-4 px-3 py-1 text-sm text-red-600 border border-red-600 rounded hover:bg-red-50"
              >
                Revoke
              </button>
            )}
          </div>
        ))}
      </div>

      <div className="mt-4 p-4 bg-blue-50 border border-blue-200 rounded-lg">
        <h4 className="font-medium text-blue-900 mb-2">Permission Levels:</h4>
        <ul className="text-sm text-blue-800 space-y-1">
          <li><strong>VIEW:</strong> Can view the artifact and its blockchain history</li>
          <li><strong>COMMENT:</strong> Can view and add comments (future feature)</li>
          <li><strong>PROPOSE_CHANGE:</strong> Can propose amendments to the artifact</li>
        </ul>
      </div>

      <ConfirmDialog
        isOpen={confirmDialog.isOpen}
        onClose={() => setConfirmDialog({ isOpen: false, userId: null })}
        onConfirm={handleRevoke}
        title="Revoke Permission"
        message="Are you sure you want to revoke this permission? The user will immediately lose access to this artifact."
        confirmText="Revoke"
        cancelText="Cancel"
        type="warning"
      />
    </div>
  );
};

export default PermissionManager;
