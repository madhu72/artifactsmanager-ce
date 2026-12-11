import { useState, useEffect, useCallback } from 'react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import { useAuth } from '../../context/useAuth';
import Layout from '../common/Layout';
import groupService from '../../services/groupService';
import GroupForm from './GroupForm';
import ConfirmDialog from '../common/ConfirmDialog';
import { getUserInfoBatch, getDisplayName } from '../../utils/userUtils';

const GroupDetail = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const { user } = useAuth();
  const [group, setGroup] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [isEditing, setIsEditing] = useState(false);
  const [newMemberEmail, setNewMemberEmail] = useState('');
  const [addingMember, setAddingMember] = useState(false);
  const [confirmDialog, setConfirmDialog] = useState({ isOpen: false, type: null, memberId: null });
  const [memberNames, setMemberNames] = useState(new Map());

  useEffect(() => {
    if (group && group.members && group.members.length > 0) {
      getUserInfoBatch(group.members).then(usersMap => {
        const namesMap = new Map();
        usersMap.forEach((userInfo, userId) => {
          namesMap.set(userId, getDisplayName(userInfo));
        });
        setMemberNames(namesMap);
      });
    }
  }, [group]);

  const loadGroup = useCallback(async () => {
    try {
      setLoading(true);
      const response = await groupService.getGroup(id);
      setGroup(response.group);
      setError('');
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to load group');
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => {
    loadGroup();
  }, [loadGroup]);

  const handleUpdate = async (formData) => {
    try {
      await groupService.updateGroup(id, formData);
      setIsEditing(false);
      await loadGroup();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to update group');
    }
  };

  const openDeleteDialog = () => {
    setConfirmDialog({ isOpen: true, type: 'delete', memberId: null });
  };

  const handleDelete = async () => {
    try {
      await groupService.deleteGroup(id);
      navigate('/groups');
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to delete group');
    }
  };

  const handleAddMember = async (e) => {
    e.preventDefault();
    if (!newMemberEmail.trim()) return;

    try {
      setAddingMember(true);
      // Note: Backend expects user_id, but we're sending email
      // You may need to add a lookup endpoint or modify this
      await groupService.addMember(id, newMemberEmail);
      setNewMemberEmail('');
      await loadGroup();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to add member');
    } finally {
      setAddingMember(false);
    }
  };

  const openRemoveMemberDialog = (memberId) => {
    setConfirmDialog({ isOpen: true, type: 'removeMember', memberId });
  };

  const handleRemoveMember = async () => {
    try {
      await groupService.removeMember(id, confirmDialog.memberId);
      await loadGroup();
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to remove member');
    }
  };

  const formatDate = (dateString) => {
    return new Date(dateString).toLocaleString();
  };

  if (loading) {
    return (
      <div className="max-w-4xl mx-auto p-6">
        <div className="flex justify-center items-center h-64">
          <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-indigo-600"></div>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="max-w-4xl mx-auto p-6">
        <div className="bg-red-100 border border-red-400 text-red-700 p-4 rounded">
          {error}
        </div>
        <Link to="/groups" className="text-indigo-600 hover:underline mt-4 block">
          ← Back to Groups
        </Link>
      </div>
    );
  }

  if (!group) return null;

  const isCreator = user?.id === group.creator_id;

  return (
    <Layout>
      <div className="max-w-4xl mx-auto p-6">
      <div className="mb-6">
        <Link to="/groups" className="text-indigo-600 hover:underline mb-4 inline-block">
          ← Back to Groups
        </Link>
      </div>

      <div className="bg-white rounded-lg shadow-md p-6 mb-6">
        {isEditing ? (
          <div>
            <h2 className="text-2xl font-bold mb-4">Edit Group</h2>
            <GroupForm
              group={group}
              onSubmit={handleUpdate}
              onCancel={() => setIsEditing(false)}
            />
          </div>
        ) : (
          <div>
            <div className="flex items-start justify-between mb-4">
              <div className="flex-1">
                <h1 className="text-3xl font-bold mb-2">{group.name}</h1>
                <p className="text-gray-600">{group.description}</p>
              </div>
              {isCreator && (
                <div className="flex gap-2 ml-4">
                  <button
                    onClick={() => setIsEditing(true)}
                    className="bg-indigo-600 text-white px-4 py-2 rounded hover:bg-indigo-700"
                  >
                    Edit
                  </button>
                  <button
                    onClick={openDeleteDialog}
                    className="bg-red-600 text-white px-4 py-2 rounded hover:bg-red-700"
                  >
                    Delete
                  </button>
                </div>
              )}
            </div>

            <div className="grid grid-cols-2 gap-4 pt-4 border-t border-gray-200">
              <div>
                <label className="block text-sm font-medium text-gray-600">Created</label>
                <p className="text-lg">{formatDate(group.created_at)}</p>
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-600">Last Updated</label>
                <p className="text-lg">{formatDate(group.updated_at)}</p>
              </div>
            </div>
          </div>
        )}
      </div>

      {/* Members Section */}
      <div className="bg-white rounded-lg shadow-md p-6">
        <h2 className="text-2xl font-bold mb-4">
          Members ({group.members?.length || 0})
        </h2>

        {isCreator && (
          <form onSubmit={handleAddMember} className="mb-6">
            <label className="block text-sm font-medium text-gray-700 mb-2">
              Add Member (by Email)
            </label>
            <div className="flex gap-2">
              <input
                type="email"
                value={newMemberEmail}
                onChange={(e) => setNewMemberEmail(e.target.value)}
                placeholder="Enter user email address"
                className="flex-1 px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-transparent"
              />
              <button
                type="submit"
                disabled={addingMember || !newMemberEmail.trim()}
                className="bg-indigo-600 text-white px-4 py-2 rounded-lg hover:bg-indigo-700 disabled:bg-gray-400"
              >
                {addingMember ? 'Adding...' : 'Add'}
              </button>
            </div>
          </form>
        )}

        <div className="space-y-3">
          {group.members && group.members.length > 0 ? (
            group.members.map((memberId, index) => (
              <div
                key={index}
                className="flex items-center justify-between p-4 border border-gray-200 rounded-lg"
              >
                <div className="flex items-center space-x-3">
                  <div className="w-10 h-10 bg-indigo-600 rounded-full flex items-center justify-center text-white font-semibold">
                    {(memberNames.get(memberId) || memberId).substring(0, 2).toUpperCase()}
                  </div>
                  <div>
                    <p className="font-medium">{memberNames.get(memberId) || 'Loading...'}</p>
                    <p className="font-mono text-xs text-gray-500">{memberId}</p>
                    {memberId === group.creator_id && (
                      <span className="text-xs text-indigo-600 font-semibold">Creator</span>
                    )}
                  </div>
                </div>
                {isCreator && memberId !== group.creator_id && (
                  <button
                    onClick={() => openRemoveMemberDialog(memberId)}
                    className="text-red-600 hover:text-red-800 text-sm"
                  >
                    Remove
                  </button>
                )}
              </div>
            ))
          ) : (
            <p className="text-gray-500 text-center py-4">No members yet</p>
          )}
        </div>
      </div>
      </div>

      {/* Confirm Dialog for Delete Group */}
      <ConfirmDialog
        isOpen={confirmDialog.isOpen && confirmDialog.type === 'delete'}
        onClose={() => setConfirmDialog({ isOpen: false, type: null, memberId: null })}
        onConfirm={handleDelete}
        title="Delete Group"
        message="Are you sure you want to delete this group? This action cannot be undone."
        confirmText="Delete"
        cancelText="Cancel"
        confirmButtonClass="bg-red-600 hover:bg-red-700"
        type="danger"
      />

      {/* Confirm Dialog for Remove Member */}
      <ConfirmDialog
        isOpen={confirmDialog.isOpen && confirmDialog.type === 'removeMember'}
        onClose={() => setConfirmDialog({ isOpen: false, type: null, memberId: null })}
        onConfirm={handleRemoveMember}
        title="Remove Member"
        message="Are you sure you want to remove this member from the group?"
        confirmText="Remove"
        cancelText="Cancel"
        confirmButtonClass="bg-red-600 hover:bg-red-700"
        type="danger"
      />
    </Layout>
  );
};

export default GroupDetail;
