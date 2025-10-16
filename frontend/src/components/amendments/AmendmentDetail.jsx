import { useState, useEffect } from 'react';
import CommentThread from '../collaboration/CommentThread';
import amendmentService from '../../services/amendmentService';
import { getUserInfo, getDisplayName } from '../../utils/userUtils';

const AmendmentDetail = ({ amendment, isOpen, onClose, currentArtifact }) => {
  const [activeTab, setActiveTab] = useState('details');
  const [downloading, setDownloading] = useState(false);
  const [proposerName, setProposerName] = useState('');
  const [reviewerName, setReviewerName] = useState('');

  useEffect(() => {
    if (amendment && isOpen) {
      // Fetch proposer name
      getUserInfo(amendment.proposer_id).then(user => {
        setProposerName(getDisplayName(user));
      });

      // Fetch reviewer name if available
      if (amendment.reviewed_by) {
        getUserInfo(amendment.reviewed_by).then(user => {
          setReviewerName(getDisplayName(user));
        });
      }
    }
  }, [amendment, isOpen]);

  if (!isOpen || !amendment) return null;

  const formatDate = (timestamp) => {
    if (!timestamp) return 'N/A';
    return new Date(timestamp).toLocaleString();
  };

  const getStatusColor = (status) => {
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

  const handleDownload = async () => {
    try {
      setDownloading(true);
      const response = await amendmentService.downloadAmendment(
        currentArtifact.id,
        amendment.id
      );

      // Get filename from response headers or use default
      const contentDisposition = response.headers['content-disposition'];
      let fileName = `amendment_${amendment.id}`;
      if (contentDisposition) {
        const fileNameMatch = contentDisposition.match(/filename="?(.+)"?/);
        if (fileNameMatch) {
          fileName = fileNameMatch[1];
        }
      }

      // Create blob and download
      const url = window.URL.createObjectURL(new Blob([response.data]));
      const link = document.createElement('a');
      link.href = url;
      link.setAttribute('download', fileName);
      document.body.appendChild(link);
      link.click();
      link.remove();
      window.URL.revokeObjectURL(url);
    } catch (err) {
      alert(err.response?.data?.error || 'Failed to download amendment file');
    } finally {
      setDownloading(false);
    }
  };

  const handleCompare = () => {
    // Open a comparison view (future feature)
    console.log('Compare versions');
  };

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4">
      <div className="bg-white rounded-lg shadow-xl w-full max-w-4xl max-h-[90vh] overflow-hidden flex flex-col">
        {/* Header */}
        <div className="flex justify-between items-start p-6 border-b border-gray-200">
          <div className="flex-1">
            <div className="flex items-center space-x-3 mb-2">
              <h2 className="text-2xl font-bold text-gray-800">{amendment.title}</h2>
              <span
                className={`px-3 py-1 rounded-full text-xs font-medium border ${getStatusColor(
                  amendment.status
                )}`}
              >
                {amendment.status}
              </span>
            </div>
            <div className="text-sm text-gray-500 space-x-4">
              <span>Proposed by: {proposerName || 'Loading...'}</span>
              <span>•</span>
              <span>{formatDate(amendment.created_at)}</span>
            </div>
          </div>
          <button
            onClick={onClose}
            className="text-gray-500 hover:text-gray-700 text-2xl leading-none"
          >
            ×
          </button>
        </div>

        {/* Tabs */}
        <div className="border-b border-gray-200">
          <nav className="flex px-6">
            <button
              onClick={() => setActiveTab('details')}
              className={`px-4 py-3 font-medium border-b-2 transition-colors ${
                activeTab === 'details'
                  ? 'border-blue-600 text-blue-600'
                  : 'border-transparent text-gray-600 hover:text-gray-800'
              }`}
            >
              Details
            </button>
            <button
              onClick={() => setActiveTab('discussion')}
              className={`px-4 py-3 font-medium border-b-2 transition-colors ${
                activeTab === 'discussion'
                  ? 'border-blue-600 text-blue-600'
                  : 'border-transparent text-gray-600 hover:text-gray-800'
              }`}
            >
              Discussion
            </button>
            <button
              onClick={() => setActiveTab('changes')}
              className={`px-4 py-3 font-medium border-b-2 transition-colors ${
                activeTab === 'changes'
                  ? 'border-blue-600 text-blue-600'
                  : 'border-transparent text-gray-600 hover:text-gray-800'
              }`}
            >
              Changes
            </button>
          </nav>
        </div>

        {/* Content */}
        <div className="flex-1 overflow-y-auto p-6">
          {activeTab === 'details' && (
            <div className="space-y-6">
              {/* Description */}
              <div>
                <h3 className="text-lg font-semibold text-gray-800 mb-2">Description</h3>
                <p className="text-gray-600 whitespace-pre-wrap">{amendment.description}</p>
              </div>

              {/* File Information */}
              <div>
                <h3 className="text-lg font-semibold text-gray-800 mb-3">File Information</h3>
                <div className="bg-gray-50 rounded-lg p-4 space-y-2">
                  <div className="flex justify-between">
                    <span className="text-gray-600">File Hash:</span>
                    <code className="text-sm bg-white px-2 py-1 rounded border border-gray-200">
                      {amendment.file_hash}
                    </code>
                  </div>
                  {amendment.file_path && (
                    <div className="flex justify-between">
                      <span className="text-gray-600">File Path:</span>
                      <code className="text-sm bg-white px-2 py-1 rounded border border-gray-200">
                        {amendment.file_path}
                      </code>
                    </div>
                  )}
                </div>
              </div>

              {/* Review Information */}
              {amendment.reviewed_at && (
                <div>
                  <h3 className="text-lg font-semibold text-gray-800 mb-3">Review Information</h3>
                  <div className="bg-gray-50 rounded-lg p-4 space-y-2">
                    <div className="flex justify-between">
                      <span className="text-gray-600">Reviewed by:</span>
                      <span className="font-medium">{reviewerName || 'Loading...'}</span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-gray-600">Reviewed at:</span>
                      <span className="font-medium">{formatDate(amendment.reviewed_at)}</span>
                    </div>
                    <div className="flex justify-between">
                      <span className="text-gray-600">Status:</span>
                      <span className={`px-2 py-1 rounded text-sm ${getStatusColor(amendment.status)}`}>
                        {amendment.status}
                      </span>
                    </div>
                  </div>
                </div>
              )}

              {/* Actions */}
              <div className="flex gap-3 pt-4">
                <button
                  onClick={handleDownload}
                  disabled={downloading}
                  className="flex-1 px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors disabled:bg-gray-400 disabled:cursor-not-allowed"
                >
                  {downloading ? 'Downloading...' : 'Download Proposed File'}
                </button>
                <button
                  onClick={handleCompare}
                  className="flex-1 px-4 py-2 border border-blue-600 text-blue-600 rounded-lg hover:bg-blue-50 transition-colors"
                >
                  Compare with Current
                </button>
              </div>
            </div>
          )}

          {activeTab === 'discussion' && (
            <div>
              <div className="mb-4 p-4 bg-blue-50 border border-blue-200 rounded-lg">
                <p className="text-sm text-blue-800">
                  <strong>Note:</strong> Discussion for amendments uses the same comment system as the main artifact.
                  Add your comments below to discuss this proposed change.
                </p>
              </div>
              <CommentThread artifactId={currentArtifact?.id} />
            </div>
          )}

          {activeTab === 'changes' && (
            <div className="space-y-4">
              <div className="bg-yellow-50 border border-yellow-200 rounded-lg p-4">
                <p className="text-yellow-800">
                  <strong>Coming Soon:</strong> Side-by-side comparison view will show the differences between the current version and the proposed changes.
                </p>
              </div>

              <div className="grid grid-cols-2 gap-4 mt-4">
                <div className="border border-gray-200 rounded-lg p-4">
                  <h4 className="font-semibold text-gray-800 mb-2">Current Version</h4>
                  <div className="space-y-2 text-sm text-gray-600">
                    <div>
                      <span className="font-medium">Version:</span> {currentArtifact?.current_version || 'N/A'}
                    </div>
                    <div>
                      <span className="font-medium">Hash:</span>
                      <code className="block text-xs mt-1 bg-gray-50 p-2 rounded">
                        {currentArtifact?.current_hash || 'N/A'}
                      </code>
                    </div>
                  </div>
                </div>

                <div className="border border-gray-200 rounded-lg p-4">
                  <h4 className="font-semibold text-gray-800 mb-2">Proposed Version</h4>
                  <div className="space-y-2 text-sm text-gray-600">
                    <div>
                      <span className="font-medium">Version:</span> {(currentArtifact?.current_version || 0) + 1}
                    </div>
                    <div>
                      <span className="font-medium">Hash:</span>
                      <code className="block text-xs mt-1 bg-gray-50 p-2 rounded">
                        {amendment.file_hash}
                      </code>
                    </div>
                  </div>
                </div>
              </div>

              <div className="mt-4 p-4 bg-gray-50 rounded-lg">
                <h4 className="font-semibold text-gray-800 mb-2">What changed?</h4>
                <p className="text-sm text-gray-600">
                  {amendment.description || 'No description provided for the changes.'}
                </p>
              </div>
            </div>
          )}
        </div>

        {/* Footer */}
        <div className="border-t border-gray-200 px-6 py-4 bg-gray-50">
          <div className="flex justify-end">
            <button
              onClick={onClose}
              className="px-4 py-2 text-gray-700 border border-gray-300 rounded-lg hover:bg-gray-100 transition-colors"
            >
              Close
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};

export default AmendmentDetail;
