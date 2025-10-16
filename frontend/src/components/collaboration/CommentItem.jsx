import { useState } from 'react';
import { useAuth } from '../../context/AuthContext';
import commentService from '../../services/commentService';
import ConfirmDialog from '../common/ConfirmDialog';

const CommentItem = ({ comment, artifactId, onUpdate, onDelete, level = 0 }) => {
  const { user } = useAuth();
  const [isEditing, setIsEditing] = useState(false);
  const [isReplying, setIsReplying] = useState(false);
  const [editContent, setEditContent] = useState(comment.content);
  const [replyContent, setReplyContent] = useState('');
  const [replies, setReplies] = useState([]);
  const [showReplies, setShowReplies] = useState(false);
  const [loadingReplies, setLoadingReplies] = useState(false);
  const [showDeleteConfirm, setShowDeleteConfirm] = useState(false);
  const [error, setError] = useState('');

  const isOwner = user?.id === comment.user_id;
  const maxLevel = 3; // Maximum nesting level

  const formatDate = (dateString) => {
    const date = new Date(dateString);
    return date.toLocaleString();
  };

  const handleEdit = async () => {
    try {
      setError('');
      await commentService.updateComment(artifactId, comment.id, {
        content: editContent,
      });
      setIsEditing(false);
      onUpdate();
    } catch (err) {
      console.error('Failed to update comment:', err);
      setError('Failed to update comment. Please try again.');
    }
  };

  const handleDelete = async () => {
    try {
      setError('');
      await commentService.deleteComment(artifactId, comment.id);
      onDelete();
    } catch (err) {
      console.error('Failed to delete comment:', err);
      setError('Failed to delete comment. Please try again.');
    }
  };

  const handleReply = async () => {
    if (!replyContent.trim()) return;

    try {
      setError('');
      await commentService.createComment(artifactId, {
        content: replyContent,
        parent_id: comment.id,
      });
      setReplyContent('');
      setIsReplying(false);
      await loadReplies(); // Reload replies to show the new one
      setShowReplies(true);
    } catch (err) {
      console.error('Failed to create reply:', err);
      setError('Failed to create reply. Please try again.');
    }
  };

  const loadReplies = async () => {
    try {
      setLoadingReplies(true);
      const response = await commentService.getCommentReplies(artifactId, comment.id);
      setReplies(response.replies || []);
    } catch (err) {
      console.error('Failed to load replies:', err);
    } finally {
      setLoadingReplies(false);
    }
  };

  const toggleReplies = async () => {
    if (!showReplies && replies.length === 0) {
      await loadReplies();
    }
    setShowReplies(!showReplies);
  };

  return (
    <div className={`${level > 0 ? 'ml-8 mt-3' : 'mt-4'} border-l-2 border-gray-200 pl-4`}>
      <div className="bg-gray-50 rounded-lg p-4">
        {error && (
          <div className="mb-3 p-3 bg-red-50 border border-red-200 text-red-700 rounded-lg text-sm">
            {error}
          </div>
        )}
        <div className="flex items-start justify-between">
          <div className="flex-1">
            <div className="flex items-center space-x-2">
              <span className="font-semibold text-gray-900">{comment.username}</span>
              <span className="text-sm text-gray-500">{formatDate(comment.created_at)}</span>
              {comment.updated_at !== comment.created_at && (
                <span className="text-xs text-gray-400">(edited)</span>
              )}
            </div>

            {isEditing ? (
              <div className="mt-2">
                <textarea
                  value={editContent}
                  onChange={(e) => setEditContent(e.target.value)}
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-transparent"
                  rows="3"
                />
                <div className="mt-2 flex space-x-2">
                  <button
                    onClick={handleEdit}
                    className="px-3 py-1 bg-indigo-600 text-white rounded hover:bg-indigo-700"
                  >
                    Save
                  </button>
                  <button
                    onClick={() => {
                      setIsEditing(false);
                      setEditContent(comment.content);
                    }}
                    className="px-3 py-1 bg-gray-300 text-gray-700 rounded hover:bg-gray-400"
                  >
                    Cancel
                  </button>
                </div>
              </div>
            ) : (
              <p className="mt-2 text-gray-700 whitespace-pre-wrap">{comment.content}</p>
            )}
          </div>

          {isOwner && !isEditing && (
            <div className="flex space-x-2 ml-4">
              <button
                onClick={() => setIsEditing(true)}
                className="text-indigo-600 hover:text-indigo-800 text-sm"
              >
                Edit
              </button>
              <button
                onClick={() => setShowDeleteConfirm(true)}
                className="text-red-600 hover:text-red-800 text-sm"
              >
                Delete
              </button>
            </div>
          )}
        </div>

        {/* Reply button */}
        {!isEditing && level < maxLevel && (
          <div className="mt-3 flex items-center space-x-4">
            <button
              onClick={() => setIsReplying(!isReplying)}
              className="text-sm text-indigo-600 hover:text-indigo-800"
            >
              Reply
            </button>
            {comment.reply_count > 0 && (
              <button
                onClick={toggleReplies}
                className="text-sm text-gray-600 hover:text-gray-800"
              >
                {showReplies ? 'Hide' : 'Show'} {comment.reply_count} {comment.reply_count === 1 ? 'reply' : 'replies'}
              </button>
            )}
          </div>
        )}

        {/* Reply form */}
        {isReplying && (
          <div className="mt-3">
            <textarea
              value={replyContent}
              onChange={(e) => setReplyContent(e.target.value)}
              placeholder="Write a reply..."
              className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-indigo-500 focus:border-transparent"
              rows="2"
            />
            <div className="mt-2 flex space-x-2">
              <button
                onClick={handleReply}
                className="px-3 py-1 bg-indigo-600 text-white rounded hover:bg-indigo-700"
              >
                Reply
              </button>
              <button
                onClick={() => {
                  setIsReplying(false);
                  setReplyContent('');
                }}
                className="px-3 py-1 bg-gray-300 text-gray-700 rounded hover:bg-gray-400"
              >
                Cancel
              </button>
            </div>
          </div>
        )}
      </div>

      {/* Nested replies */}
      {showReplies && (
        <div className="mt-2">
          {loadingReplies ? (
            <div className="text-gray-500 text-sm ml-8">Loading replies...</div>
          ) : (
            replies.map((reply) => (
              <CommentItem
                key={reply.id}
                comment={reply}
                artifactId={artifactId}
                onUpdate={onUpdate}
                onDelete={() => {
                  loadReplies(); // Reload replies after one is deleted
                }}
                level={level + 1}
              />
            ))
          )}
        </div>
      )}

      <ConfirmDialog
        isOpen={showDeleteConfirm}
        onClose={() => setShowDeleteConfirm(false)}
        onConfirm={handleDelete}
        title="Delete Comment"
        message="Are you sure you want to delete this comment?"
        confirmText="Delete"
        cancelText="Cancel"
        confirmButtonClass="bg-red-600 hover:bg-red-700"
        type="danger"
      />
    </div>
  );
};

export default CommentItem;
