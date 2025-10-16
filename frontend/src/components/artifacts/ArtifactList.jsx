import { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import artifactService from '../../services/artifactService';
import ConfirmDialog from '../common/ConfirmDialog';

const ArtifactList = () => {
  const [artifacts, setArtifacts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [searchQuery, setSearchQuery] = useState('');
  const [filterType, setFilterType] = useState('');
  const [confirmDialog, setConfirmDialog] = useState({ isOpen: false, artifactId: null });

  useEffect(() => {
    fetchArtifacts();
  }, [searchQuery, filterType]);

  const fetchArtifacts = async () => {
    try {
      setLoading(true);
      const params = {};
      if (searchQuery) params.q = searchQuery;
      if (filterType) params.type = filterType;

      const response = await artifactService.getArtifacts(params);
      setArtifacts(response.artifacts || []);
      setError('');
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to fetch artifacts');
    } finally {
      setLoading(false);
    }
  };

  const handleDelete = async () => {
    try {
      await artifactService.deleteArtifact(confirmDialog.artifactId);
      setArtifacts(artifacts.filter((a) => a.id !== confirmDialog.artifactId));
      setConfirmDialog({ isOpen: false, artifactId: null });
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to delete artifact');
      setConfirmDialog({ isOpen: false, artifactId: null });
    }
  };

  const openDeleteDialog = (artifactId) => {
    setConfirmDialog({ isOpen: true, artifactId });
  };

  const formatDate = (timestamp) => {
    return new Date(timestamp).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
    });
  };

  const formatFileSize = (bytes) => {
    if (bytes < 1024) return bytes + ' B';
    if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(2) + ' KB';
    return (bytes / (1024 * 1024)).toFixed(2) + ' MB';
  };

  const getTypeColor = (type) => {
    const colors = {
      code: 'bg-purple-100 text-purple-800',
      doc: 'bg-blue-100 text-blue-800',
      image: 'bg-green-100 text-green-800',
      video: 'bg-red-100 text-red-800',
      audio: 'bg-yellow-100 text-yellow-800',
      pdf: 'bg-orange-100 text-orange-800',
    };
    return colors[type] || 'bg-gray-100 text-gray-800';
  };

  if (loading) {
    return (
      <div className="flex justify-center items-center h-64">
        <div className="text-gray-600">Loading artifacts...</div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center">
        <h1 className="text-3xl font-bold">My Artifacts</h1>
        <Link
          to="/artifacts/new"
          className="bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700"
        >
          Upload New Artifact
        </Link>
      </div>

      {error && (
        <div className="p-4 bg-red-100 border border-red-400 text-red-700 rounded">
          {error}
        </div>
      )}

      <div className="flex gap-4">
        <input
          type="text"
          placeholder="Search artifacts..."
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
          className="flex-1 px-4 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
        />
        <select
          value={filterType}
          onChange={(e) => setFilterType(e.target.value)}
          className="px-4 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500"
        >
          <option value="">All Types</option>
          <option value="code">Code</option>
          <option value="doc">Document</option>
          <option value="image">Image</option>
          <option value="video">Video</option>
          <option value="audio">Audio</option>
          <option value="pdf">PDF</option>
        </select>
      </div>

      {artifacts.length === 0 ? (
        <div className="text-center py-12">
          <p className="text-gray-500 mb-4">No artifacts found</p>
          <Link
            to="/artifacts/new"
            className="text-blue-600 hover:text-blue-700 font-medium"
          >
            Upload your first artifact
          </Link>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {artifacts.map((artifact) => (
            <div
              key={artifact.id}
              className="bg-white rounded-lg shadow-md overflow-hidden hover:shadow-lg transition-shadow"
            >
              <div className="p-6">
                <div className="flex items-start justify-between mb-3">
                  <h3 className="text-lg font-semibold text-gray-900 flex-1 mr-2">
                    {artifact.name}
                  </h3>
                  <span
                    className={`px-2 py-1 text-xs font-medium rounded ${getTypeColor(
                      artifact.type
                    )}`}
                  >
                    {artifact.type}
                  </span>
                </div>

                {artifact.description && (
                  <p className="text-sm text-gray-600 mb-4 line-clamp-2">
                    {artifact.description}
                  </p>
                )}

                <div className="space-y-2 mb-4 text-sm text-gray-500">
                  <div className="flex justify-between">
                    <span>Version:</span>
                    <span className="font-medium">{artifact.current_version}</span>
                  </div>
                  <div className="flex justify-between">
                    <span>Size:</span>
                    <span className="font-medium">{formatFileSize(artifact.file_size)}</span>
                  </div>
                  <div className="flex justify-between">
                    <span>Updated:</span>
                    <span className="font-medium">{formatDate(artifact.updated_at)}</span>
                  </div>
                </div>

                {artifact.tags && artifact.tags.length > 0 && (
                  <div className="flex flex-wrap gap-1 mb-4">
                    {artifact.tags.slice(0, 3).map((tag, idx) => (
                      <span
                        key={idx}
                        className="px-2 py-1 text-xs bg-gray-100 text-gray-600 rounded"
                      >
                        {tag}
                      </span>
                    ))}
                  </div>
                )}

                <div className="flex gap-2">
                  <Link
                    to={`/artifacts/${artifact.id}`}
                    className="flex-1 text-center bg-blue-600 text-white py-2 px-3 rounded hover:bg-blue-700 text-sm"
                  >
                    View
                  </Link>
                  <button
                    onClick={() => openDeleteDialog(artifact.id)}
                    className="bg-red-100 text-red-700 py-2 px-3 rounded hover:bg-red-200 text-sm"
                  >
                    Delete
                  </button>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}

      <ConfirmDialog
        isOpen={confirmDialog.isOpen}
        onClose={() => setConfirmDialog({ isOpen: false, artifactId: null })}
        onConfirm={handleDelete}
        title="Delete Artifact"
        message="Are you sure you want to delete this artifact? This action cannot be undone and will permanently remove the artifact and all its versions from the blockchain."
        confirmText="Delete"
        cancelText="Cancel"
        type="danger"
      />
    </div>
  );
};

export default ArtifactList;
