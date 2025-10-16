import { useState, useEffect } from 'react';
import { useParams, useNavigate, Link } from 'react-router-dom';
import Layout from '../components/common/Layout';
import artifactService from '../services/artifactService';
import ShareArtifact from '../components/permissions/ShareArtifact';
import PermissionManager from '../components/permissions/PermissionManager';
import ProposeAmendment from '../components/amendments/ProposeAmendment';
import AmendmentList from '../components/amendments/AmendmentList';
import CommentThread from '../components/collaboration/CommentThread';
import ReactionBar from '../components/collaboration/ReactionBar';

const ArtifactDetail = () => {
  const { id } = useParams();
  const navigate = useNavigate();
  const [artifact, setArtifact] = useState(null);
  const [blockchain, setBlockchain] = useState(null);
  const [history, setHistory] = useState([]);
  const [activeTab, setActiveTab] = useState('details');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [verificationResult, setVerificationResult] = useState(null);
  const [showShareModal, setShowShareModal] = useState(false);
  const [showAmendmentModal, setShowAmendmentModal] = useState(false);
  const [currentUserId, setCurrentUserId] = useState(null);

  useEffect(() => {
    fetchArtifact();
    // Get current user ID from localStorage
    const user = JSON.parse(localStorage.getItem('user') || '{}');
    setCurrentUserId(user.id);
  }, [id]);

  const fetchArtifact = async () => {
    try {
      setLoading(true);
      const [artifactRes, historyRes, chainRes] = await Promise.all([
        artifactService.getArtifact(id),
        artifactService.getArtifactHistory(id),
        artifactService.getArtifactChain(id),
      ]);

      setArtifact(artifactRes.artifact);
      setHistory(historyRes.history || []);
      setBlockchain(chainRes.blockchain);
      setError('');
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to load artifact');
    } finally {
      setLoading(false);
    }
  };

  const handleVerify = async () => {
    try {
      const result = await artifactService.verifyArtifact(id);
      setVerificationResult(result);
    } catch (err) {
      alert(err.response?.data?.error || 'Verification failed');
    }
  };

  const handleDownload = async () => {
    try {
      const response = await artifactService.downloadArtifact(id);
      const url = window.URL.createObjectURL(new Blob([response.data]));
      const link = document.createElement('a');
      link.href = url;
      link.setAttribute('download', artifact.name);
      document.body.appendChild(link);
      link.click();
      link.remove();
    } catch (err) {
      alert(err.response?.data?.error || 'Download failed');
    }
  };

  const handleDelete = async () => {
    if (!confirm('Are you sure you want to delete this artifact?')) {
      return;
    }

    try {
      await artifactService.deleteArtifact(id);
      navigate('/artifacts');
    } catch (err) {
      alert(err.response?.data?.error || 'Failed to delete artifact');
    }
  };

  const formatDate = (timestamp) => {
    return new Date(timestamp).toLocaleString();
  };

  const formatFileSize = (bytes) => {
    if (bytes < 1024) return bytes + ' B';
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(2) + ' KB';
    return (bytes / (1024 * 1024)).toFixed(2) + ' MB';
  };

  if (loading) {
    return <div className="flex justify-center items-center h-64">Loading...</div>;
  }

  if (error) {
    return (
      <div className="max-w-4xl mx-auto p-6">
        <div className="bg-red-100 border border-red-400 text-red-700 p-4 rounded">
          {error}
        </div>
        <Link to="/artifacts" className="text-blue-600 hover:underline mt-4 block">
          Back to Artifacts
        </Link>
      </div>
    );
  }

  if (!artifact) return null;

  return (
    <Layout>
      <div className="max-w-6xl mx-auto p-6">
      <div className="mb-6">
        <Link to="/artifacts" className="text-blue-600 hover:underline mb-4 inline-block">
          ← Back to Artifacts
        </Link>
        <div className="flex justify-between items-start">
          <div>
            <h1 className="text-3xl font-bold mb-2">{artifact.name}</h1>
            <p className="text-gray-600">{artifact.description}</p>
          </div>
          <div className="flex gap-2">
            <button
              onClick={handleDownload}
              className="bg-green-600 text-white px-4 py-2 rounded hover:bg-green-700"
            >
              Download
            </button>
            <button
              onClick={handleDelete}
              className="bg-red-600 text-white px-4 py-2 rounded hover:bg-red-700"
            >
              Delete
            </button>
          </div>
        </div>
      </div>

      <div className="bg-white rounded-lg shadow-md mb-6">
        <div className="border-b border-gray-200">
          <nav className="flex">
            <button
              onClick={() => setActiveTab('details')}
              className={`px-6 py-3 font-medium ${
                activeTab === 'details'
                  ? 'border-b-2 border-blue-600 text-blue-600'
                  : 'text-gray-600 hover:text-gray-800'
              }`}
            >
              Details
            </button>
            <button
              onClick={() => setActiveTab('blockchain')}
              className={`px-6 py-3 font-medium ${
                activeTab === 'blockchain'
                  ? 'border-b-2 border-blue-600 text-blue-600'
                  : 'text-gray-600 hover:text-gray-800'
              }`}
            >
              Blockchain
            </button>
            <button
              onClick={() => setActiveTab('history')}
              className={`px-6 py-3 font-medium ${
                activeTab === 'history'
                  ? 'border-b-2 border-blue-600 text-blue-600'
                  : 'text-gray-600 hover:text-gray-800'
              }`}
            >
              Version History
            </button>
            <button
              onClick={() => setActiveTab('permissions')}
              className={`px-6 py-3 font-medium ${
                activeTab === 'permissions'
                  ? 'border-b-2 border-blue-600 text-blue-600'
                  : 'text-gray-600 hover:text-gray-800'
              }`}
            >
              Permissions
            </button>
            <button
              onClick={() => setActiveTab('amendments')}
              className={`px-6 py-3 font-medium ${
                activeTab === 'amendments'
                  ? 'border-b-2 border-blue-600 text-blue-600'
                  : 'text-gray-600 hover:text-gray-800'
              }`}
            >
              Amendments
            </button>
            <button
              onClick={() => setActiveTab('collaboration')}
              className={`px-6 py-3 font-medium ${
                activeTab === 'collaboration'
                  ? 'border-b-2 border-blue-600 text-blue-600'
                  : 'text-gray-600 hover:text-gray-800'
              }`}
            >
              Collaboration
            </button>
          </nav>
        </div>

        <div className="p-6">
          {activeTab === 'details' && (
            <div className="space-y-4">
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-gray-600">Type</label>
                  <p className="text-lg capitalize">{artifact.type}</p>
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-600">
                    Current Version
                  </label>
                  <p className="text-lg">{artifact.current_version}</p>
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-600">File Size</label>
                  <p className="text-lg">{formatFileSize(artifact.file_size)}</p>
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-600">MIME Type</label>
                  <p className="text-lg">{artifact.mime_type}</p>
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-600">Created</label>
                  <p className="text-lg">{formatDate(artifact.created_at)}</p>
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-600">Last Updated</label>
                  <p className="text-lg">{formatDate(artifact.updated_at)}</p>
                </div>
              </div>

              {artifact.tags && artifact.tags.length > 0 && (
                <div>
                  <label className="block text-sm font-medium text-gray-600 mb-2">Tags</label>
                  <div className="flex flex-wrap gap-2">
                    {artifact.tags.map((tag, idx) => (
                      <span
                        key={idx}
                        className="px-3 py-1 bg-blue-100 text-blue-800 rounded-full text-sm"
                      >
                        {tag}
                      </span>
                    ))}
                  </div>
                </div>
              )}

              <div className="border-t pt-4 mt-4">
                <button
                  onClick={handleVerify}
                  className="bg-purple-600 text-white px-4 py-2 rounded hover:bg-purple-700"
                >
                  Verify Integrity
                </button>
                {verificationResult && (
                  <div
                    className={`mt-4 p-4 rounded ${
                      verificationResult.valid
                        ? 'bg-green-100 text-green-800'
                        : 'bg-red-100 text-red-800'
                    }`}
                  >
                    <p className="font-semibold">
                      {verificationResult.valid ? '✓ Verified' : '✗ Verification Failed'}
                    </p>
                    {verificationResult.reason && <p>{verificationResult.reason}</p>}
                  </div>
                )}
              </div>
            </div>
          )}

          {activeTab === 'blockchain' && blockchain && (
            <div>
              <div className="mb-6">
                <h3 className="text-lg font-semibold mb-4">Blockchain Information</h3>
                <div className="grid grid-cols-3 gap-4">
                  <div>
                    <label className="block text-sm font-medium text-gray-600">
                      Total Blocks
                    </label>
                    <p className="text-2xl font-bold">{blockchain.blocks?.length || 0}</p>
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-600">Difficulty</label>
                    <p className="text-2xl font-bold">{blockchain.difficulty}</p>
                  </div>
                  <div>
                    <label className="block text-sm font-medium text-gray-600">
                      Pending Blocks
                    </label>
                    <p className="text-2xl font-bold">
                      {blockchain.pending_blocks?.length || 0}
                    </p>
                  </div>
                </div>
              </div>

              <h3 className="text-lg font-semibold mb-4">Block Chain</h3>
              <div className="space-y-4">
                {blockchain.blocks?.map((block, idx) => (
                  <div key={idx} className="border border-gray-300 rounded-lg p-4">
                    <div className="flex justify-between items-start mb-2">
                      <div>
                        <span className="font-semibold">Block #{block.index}</span>
                        <span className="ml-4 text-sm text-gray-600">
                          {block.action} (v{block.version})
                        </span>
                      </div>
                      <span className="text-xs text-gray-500">
                        {formatDate(block.timestamp)}
                      </span>
                    </div>
                    <div className="text-xs font-mono bg-gray-100 p-2 rounded mt-2 break-all">
                      <div>
                        <span className="text-gray-600">Hash:</span> {block.hash}
                      </div>
                      {idx > 0 && (
                        <div className="mt-1">
                          <span className="text-gray-600">Previous:</span> {block.previous_hash}
                        </div>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}

          {activeTab === 'history' && (
            <div className="space-y-4">
              <h3 className="text-lg font-semibold mb-4">Version History</h3>
              {history.length === 0 ? (
                <p className="text-gray-500">No version history available</p>
              ) : (
                <div className="space-y-3">
                  {history.map((block, idx) => (
                    <div key={idx} className="border border-gray-200 rounded-lg p-4">
                      <div className="flex justify-between items-center">
                        <div>
                          <span className="font-semibold">Version {block.version}</span>
                          <span className="ml-4 text-sm text-gray-600">{block.action}</span>
                        </div>
                        <span className="text-sm text-gray-500">
                          {formatDate(block.timestamp)}
                        </span>
                      </div>
                      <p className="text-sm text-gray-600 mt-2">
                        Document Hash: <code className="text-xs">{block.document_hash}</code>
                      </p>
                    </div>
                  ))}
                </div>
              )}
            </div>
          )}

          {activeTab === 'permissions' && (
            <div>
              <div className="flex justify-between items-center mb-6">
                <h3 className="text-lg font-semibold">Manage Permissions</h3>
                {artifact.creator_id === currentUserId && (
                  <button
                    onClick={() => setShowShareModal(true)}
                    className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700"
                  >
                    Share Artifact
                  </button>
                )}
              </div>
              <PermissionManager
                artifactId={id}
                isCreator={artifact.creator_id === currentUserId}
              />
            </div>
          )}

          {activeTab === 'amendments' && (
            <div>
              <div className="flex justify-between items-center mb-6">
                <h3 className="text-lg font-semibold">Amendment Proposals</h3>
                {artifact.creator_id !== currentUserId && (
                  <button
                    onClick={() => setShowAmendmentModal(true)}
                    className="bg-purple-600 text-white px-4 py-2 rounded hover:bg-purple-700"
                  >
                    Propose Amendment
                  </button>
                )}
              </div>
              <AmendmentList
                artifactId={id}
                isCreator={artifact.creator_id === currentUserId}
                currentUserId={currentUserId}
              />
            </div>
          )}

          {activeTab === 'collaboration' && (
            <div className="space-y-6">
              <ReactionBar artifactId={id} />
              <CommentThread artifactId={id} />
            </div>
          )}
        </div>
      </div>

      {/* Modals */}
      <ShareArtifact
        artifactId={id}
        isOpen={showShareModal}
        onClose={() => setShowShareModal(false)}
        onSuccess={() => {
          alert('Artifact shared successfully!');
        }}
      />

      <ProposeAmendment
        artifactId={id}
        isOpen={showAmendmentModal}
        onClose={() => setShowAmendmentModal(false)}
        onSuccess={() => {
          alert('Amendment proposed successfully!');
          setActiveTab('amendments');
        }}
      />
      </div>
    </Layout>
  );
};

export default ArtifactDetail;
