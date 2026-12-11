import { useState, useEffect, useCallback } from 'react';
import amendmentService from '../../services/amendmentService';
import ConfirmDialog from '../common/ConfirmDialog';
import AmendmentDetail from './AmendmentDetail';
import { getUserInfoBatch, getDisplayName } from '../../utils/userUtils';

const AmendmentList = ({ artifactId, isCreator, currentUserId, currentArtifact }) => {
  const [amendments, setAmendments] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [processingId, setProcessingId] = useState(null);
  const [confirmDialog, setConfirmDialog] = useState({ isOpen: false, type: null, amendmentId: null });
  const [selectedAmendment, setSelectedAmendment] = useState(null);
  const [showDetailModal, setShowDetailModal] = useState(false);
  const [userNames, setUserNames] = useState(new Map());

  useEffect(() => {
    if (amendments && amendments.length > 0) {
      // Collect all unique user IDs from amendments
      const userIds = new Set();
      amendments.forEach(amendment => {
        if (amendment.proposer_id) userIds.add(amendment.proposer_id);
        if (amendment.reviewed_by) userIds.add(amendment.reviewed_by);
      });

      // Fetch user information
      getUserInfoBatch([...userIds]).then(usersMap => {
        const namesMap = new Map();
        usersMap.forEach((userInfo, userId) => {
          namesMap.set(userId, getDisplayName(userInfo));
        });
        setUserNames(namesMap);
      });
    }
  }, [amendments]);

  const loadAmendments = useCallback(async () => {
    try {
      setLoading(true);
      const response = await amendmentService.getAmendments(artifactId);
      setAmendments(response.amendments || []);
    } catch {
      setError('Failed to load amendments');
    } finally {
      setLoading(false);
    }
  }, [artifactId]);

  useEffect(() => {
    loadAmendments();
  }, [loadAmendments]);

  const openApproveDialog = (amendmentId) => {
    setConfirmDialog({ isOpen: true, type: 'approve', amendmentId });
  };

  const openRejectDialog = (amendmentId) => {
    setConfirmDialog({ isOpen: true, type: 'reject', amendmentId });
  };

  const openDeleteDialog = (amendmentId) => {
    setConfirmDialog({ isOpen: true, type: 'delete', amendmentId });
  };

  const closeConfirmDialog = () => {
    setConfirmDialog({ isOpen: false, type: null, amendmentId: null });
  };

  const openAmendmentDetail = (amendment) => {
    setSelectedAmendment(amendment);
    setShowDetailModal(true);
  };

  const closeAmendmentDetail = () => {
    setSelectedAmendment(null);
    setShowDetailModal(false);
  };

  const handleApprove = async () => {
    const amendmentId = confirmDialog.amendmentId;
    setProcessingId(amendmentId);
    try {
      await amendmentService.approveAmendment(artifactId, amendmentId);
      await loadAmendments(); // Reload list
      setError(''); // Clear any previous errors
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to approve amendment');
    } finally {
      setProcessingId(null);
    }
  };

  const handleReject = async () => {
    const amendmentId = confirmDialog.amendmentId;
    setProcessingId(amendmentId);
    try {
      await amendmentService.rejectAmendment(artifactId, amendmentId);
      await loadAmendments(); // Reload list
      setError(''); // Clear any previous errors
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to reject amendment');
    } finally {
      setProcessingId(null);
    }
  };

  const handleDelete = async () => {
    const amendmentId = confirmDialog.amendmentId;
    setProcessingId(amendmentId);
    try {
      await amendmentService.deleteAmendment(artifactId, amendmentId);
      await loadAmendments(); // Reload list
      setError(''); // Clear any previous errors
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to delete amendment');
    } finally {
      setProcessingId(null);
    }
  };

  const formatDate = (timestamp) => {
    if (!timestamp) return 'N/A';
    return new Date(timestamp).toLocaleString();
  };

  const getStatusBadge = (status) => {
    switch (status) {
      case 'PENDING':
        return 'bg-yellow-100 text-yellow-800 border-yellow-300';
      case 'APPROVED':
        return 'bg-green-100 text-green-800 border-green-300';
      case 'REJECTED':
        return 'bg-red-100 text-red-800 border-red-300';
      default:
        return 'bg-gray-100 text-gray-800 border-gray-300';
    }
  };

  if (loading) {
    return <div className="text-center py-4">Loading amendments...</div>;
  }

  if (error) {
    return <div className="text-red-600 py-4">{error}</div>;
  }

  if (amendments.length === 0) {
    return (
      <div className="text-center py-8 text-gray-500">
        <p>No amendments proposed yet</p>
        <p className="text-sm mt-2">Users with PROPOSE_CHANGE permission can propose amendments</p>
      </div>
    );
  }

  return (
    <div className="space-y-4">
      <h3 className="text-lg font-semibold text-gray-800 mb-4">
        Amendments ({amendments.length})
      </h3>

      <div className="space-y-4">
        {amendments.map((amendment) => (
          <div
            key={amendment.id}
            className="border border-gray-200 rounded-lg p-4 hover:shadow-md transition-shadow"
          >
            <div className="flex items-start justify-between mb-3">
              <div className="flex-1">
                <div className="flex items-center space-x-3 mb-2">
                  <h4 className="text-lg font-semibold text-gray-800">
                    {amendment.title}
                  </h4>
                  <span
                    className={`px-3 py-1 rounded-full text-xs font-medium border ${getStatusBadge(
                      amendment.status
                    )}`}
                  >
                    {amendment.status}
                  </span>
                </div>
                <p className="text-gray-600 mb-2">{amendment.description}</p>
                <div className="text-sm text-gray-500 space-y-1">
                  <p>
                    Proposed by: <span className="font-medium">{userNames.get(amendment.proposer_id) || 'Loading...'}</span>
                  </p>
                  <p>Proposed: {formatDate(amendment.created_at)}</p>
                  {amendment.reviewed_at && (
                    <>
                      <p>Reviewed: {formatDate(amendment.reviewed_at)}</p>
                      <p>
                        Reviewed by: <span className="font-medium">{userNames.get(amendment.reviewed_by) || 'Loading...'}</span>
                      </p>
                    </>
                  )}
                </div>
              </div>
            </div>

            <div className="flex items-center justify-between pt-3 border-t border-gray-200">
              <button
                onClick={() => openAmendmentDetail(amendment)}
                className="text-sm text-blue-600 hover:text-blue-800 hover:underline font-medium"
              >
                View Details & Discussion →
              </button>

              <div className="flex space-x-2">
                {amendment.status === 'PENDING' && isCreator && (
                  <>
                    <button
                      onClick={() => openApproveDialog(amendment.id)}
                      disabled={processingId === amendment.id}
                      className="px-3 py-1 text-sm bg-green-600 text-white rounded hover:bg-green-700 disabled:bg-gray-400"
                    >
                      {processingId === amendment.id ? 'Processing...' : 'Approve'}
                    </button>
                    <button
                      onClick={() => openRejectDialog(amendment.id)}
                      disabled={processingId === amendment.id}
                      className="px-3 py-1 text-sm bg-red-600 text-white rounded hover:bg-red-700 disabled:bg-gray-400"
                    >
                      {processingId === amendment.id ? 'Processing...' : 'Reject'}
                    </button>
                  </>
                )}
                {amendment.status === 'PENDING' &&
                  amendment.proposer_id === currentUserId &&
                  !isCreator && (
                    <button
                      onClick={() => openDeleteDialog(amendment.id)}
                      disabled={processingId === amendment.id}
                      className="px-3 py-1 text-sm border border-red-600 text-red-600 rounded hover:bg-red-50 disabled:bg-gray-100"
                    >
                      {processingId === amendment.id ? 'Deleting...' : 'Delete'}
                    </button>
                  )}
              </div>
            </div>
          </div>
        ))}
      </div>

      <ConfirmDialog
        isOpen={confirmDialog.isOpen}
        onClose={closeConfirmDialog}
        onConfirm={
          confirmDialog.type === 'approve'
            ? handleApprove
            : confirmDialog.type === 'reject'
            ? handleReject
            : handleDelete
        }
        title={
          confirmDialog.type === 'approve'
            ? 'Approve Amendment'
            : confirmDialog.type === 'reject'
            ? 'Reject Amendment'
            : 'Delete Amendment'
        }
        message={
          confirmDialog.type === 'approve'
            ? 'Are you sure you want to approve this amendment? This will update the artifact to the new version and add a block to the blockchain.'
            : confirmDialog.type === 'reject'
            ? 'Are you sure you want to reject this amendment?'
            : 'Are you sure you want to delete this amendment proposal?'
        }
        confirmText={
          confirmDialog.type === 'approve'
            ? 'Approve'
            : confirmDialog.type === 'reject'
            ? 'Reject'
            : 'Delete'
        }
        confirmButtonClass={
          confirmDialog.type === 'approve'
            ? 'bg-green-600 hover:bg-green-700'
            : 'bg-red-600 hover:bg-red-700'
        }
        type={confirmDialog.type === 'approve' ? 'warning' : 'danger'}
      />

      <AmendmentDetail
        amendment={selectedAmendment}
        isOpen={showDetailModal}
        onClose={closeAmendmentDetail}
        currentArtifact={currentArtifact}
      />
    </div>
  );
};

export default AmendmentList;
