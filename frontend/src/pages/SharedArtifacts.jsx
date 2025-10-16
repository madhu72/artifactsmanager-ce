import { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import Layout from '../components/common/Layout';
import permissionService from '../services/permissionService';

const SharedArtifacts = () => {
  const [artifacts, setArtifacts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    fetchSharedArtifacts();
  }, []);

  const fetchSharedArtifacts = async () => {
    try {
      setLoading(true);
      const response = await permissionService.getSharedArtifacts();
      setArtifacts(response.artifacts || []);
    } catch (err) {
      setError(err.response?.data?.error || 'Failed to load shared artifacts');
    } finally {
      setLoading(false);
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
    return (
      <Layout>
        <div className="max-w-6xl mx-auto p-6">
          <div className="flex justify-center items-center h-64">
            <div className="text-gray-600">Loading shared artifacts...</div>
          </div>
        </div>
      </Layout>
    );
  }

  return (
    <Layout>
      <div className="max-w-6xl mx-auto p-6">
      <div className="mb-6">
        <h1 className="text-3xl font-bold mb-2">Shared with Me</h1>
        <p className="text-gray-600">Artifacts that others have shared with you</p>
      </div>

      {error && (
        <div className="bg-red-100 border border-red-400 text-red-700 p-4 rounded mb-6">
          {error}
        </div>
      )}

      {artifacts.length === 0 ? (
        <div className="bg-white rounded-lg shadow p-12 text-center">
          <p className="text-gray-600 mb-2">No artifacts have been shared with you yet</p>
          <p className="text-sm text-gray-500">
            When someone shares an artifact with you, it will appear here
          </p>
        </div>
      ) : (
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {artifacts.map((artifact) => (
            <Link
              key={artifact.id}
              to={`/artifacts/${artifact.id}`}
              className="bg-white rounded-lg shadow hover:shadow-lg transition-shadow p-6"
            >
              <div className="flex justify-between items-start mb-3">
                <h3 className="text-xl font-semibold text-gray-800 truncate flex-1">
                  {artifact.name}
                </h3>
                <span className="ml-2 px-2 py-1 bg-blue-100 text-blue-800 text-xs rounded-full">
                  Shared
                </span>
              </div>

              <p className="text-gray-600 text-sm mb-4 line-clamp-2">
                {artifact.description || 'No description'}
              </p>

              <div className="space-y-2 text-sm text-gray-600">
                <div className="flex justify-between">
                  <span>Type:</span>
                  <span className="font-medium capitalize">{artifact.type}</span>
                </div>
                <div className="flex justify-between">
                  <span>Version:</span>
                  <span className="font-medium">{artifact.current_version}</span>
                </div>
                <div className="flex justify-between">
                  <span>Size:</span>
                  <span className="font-medium">{formatFileSize(artifact.file_size)}</span>
                </div>
                <div className="flex justify-between">
                  <span>Creator:</span>
                  <span className="font-medium text-xs truncate max-w-[150px]">
                    {artifact.creator_id}
                  </span>
                </div>
              </div>

              {artifact.tags && artifact.tags.length > 0 && (
                <div className="mt-4 flex flex-wrap gap-1">
                  {artifact.tags.slice(0, 3).map((tag, idx) => (
                    <span
                      key={idx}
                      className="px-2 py-1 bg-gray-100 text-gray-700 text-xs rounded"
                    >
                      {tag}
                    </span>
                  ))}
                  {artifact.tags.length > 3 && (
                    <span className="px-2 py-1 bg-gray-100 text-gray-700 text-xs rounded">
                      +{artifact.tags.length - 3}
                    </span>
                  )}
                </div>
              )}

              <div className="mt-4 pt-4 border-t border-gray-200 text-xs text-gray-500">
                Updated {formatDate(artifact.updated_at)}
              </div>
            </Link>
          ))}
        </div>
      )}
      </div>
    </Layout>
  );
};

export default SharedArtifacts;
