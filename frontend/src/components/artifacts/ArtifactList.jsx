import { useState, useEffect, useCallback } from 'react';
import { Link } from 'react-router-dom';
import artifactService from '../../services/artifactService';
import ConfirmDialog from '../common/ConfirmDialog';
import { FileTypeIcon } from '../../utils/fileIcons';
import { getFileTypeColor } from '../../utils/fileTypeColor';
import { formatFileSize, formatDateShort, formatRelativeTime, truncateText } from '../../utils/formatters';
import { CopyIconButton } from '../common/CopyButton';
import showToast from '../../utils/toast';

const ArtifactList = () => {
  const [artifacts, setArtifacts] = useState([]);
  const [loading, setLoading] = useState(true);
  const [searchQuery, setSearchQuery] = useState('');
  const [filterType, setFilterType] = useState('');
  const [confirmDialog, setConfirmDialog] = useState({ isOpen: false, artifactId: null });

  const fetchArtifacts = useCallback(async () => {
    try {
      setLoading(true);
      const params = {};
      if (searchQuery) params.q = searchQuery;
      if (filterType) params.type = filterType;

      const response = await artifactService.getArtifacts(params);
      setArtifacts(response.artifacts || []);
    } catch (err) {
      showToast.error(err.response?.data?.error || 'Failed to fetch artifacts');
    } finally {
      setLoading(false);
    }
  }, [searchQuery, filterType]);

  useEffect(() => {
    fetchArtifacts();
  }, [fetchArtifacts]);

  const handleDelete = async () => {
    const artifactId = confirmDialog.artifactId;
    setConfirmDialog({ isOpen: false, artifactId: null });

    const loadingToast = showToast.loading('Deleting artifact...');

    try {
      await artifactService.deleteArtifact(artifactId);
      setArtifacts(artifacts.filter((a) => a.id !== artifactId));
      showToast.dismiss(loadingToast);
      showToast.success('Artifact deleted successfully');
    } catch (err) {
      showToast.dismiss(loadingToast);
      showToast.error(err.response?.data?.error || 'Failed to delete artifact');
    }
  };

  const openDeleteDialog = (artifactId) => {
    setConfirmDialog({ isOpen: true, artifactId });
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
        <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-500"></div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex justify-between items-center">
        <h1 className="text-3xl font-bold text-gray-900">My Artifacts</h1>
        <Link
          to="/artifacts/new"
          className="inline-flex items-center gap-2 bg-blue-600 text-white px-4 py-2 rounded-md hover:bg-blue-700 transition-colors"
        >
          <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
          </svg>
          Upload New Artifact
        </Link>
      </div>

      {/* Search and Filter */}
      <div className="flex gap-4">
        <div className="relative flex-1">
          <svg className="absolute left-3 top-2.5 w-5 h-5 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
          </svg>
          <input
            type="text"
            placeholder="Search artifacts..."
            value={searchQuery}
            onChange={(e) => setSearchQuery(e.target.value)}
            className="w-full pl-10 pr-4 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
          />
        </div>
        <select
          value={filterType}
          onChange={(e) => setFilterType(e.target.value)}
          className="px-4 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent bg-white"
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

      {/* Artifact Grid */}
      {artifacts.length === 0 ? (
        <div className="text-center py-16 bg-gray-50 rounded-lg border-2 border-dashed border-gray-300">
          <svg className="w-16 h-16 mx-auto mb-4 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z" />
          </svg>
          <p className="text-lg text-gray-600 mb-2">No artifacts found</p>
          <p className="text-sm text-gray-500 mb-4">
            {searchQuery || filterType ? 'Try adjusting your filters' : 'Get started by uploading your first artifact'}
          </p>
          <Link
            to="/artifacts/new"
            className="inline-flex items-center gap-2 text-blue-600 hover:text-blue-700 font-medium"
          >
            <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
            </svg>
            Upload your first artifact
          </Link>
        </div>
      ) : (
        <>
          <div className="text-sm text-gray-600 mb-2">
            Showing {artifacts.length} artifact{artifacts.length !== 1 ? 's' : ''}
          </div>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
            {artifacts.map((artifact) => (
              <div
                key={artifact.id}
                className="bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden hover:shadow-md hover:border-blue-300 transition-all duration-200"
              >
                <div className="p-6">
                  {/* Header with Icon and Type */}
                  <div className="flex items-start gap-4 mb-4">
                    <div className={`flex-shrink-0 ${getFileTypeColor(artifact.mime_type, artifact.name)}`}>
                      <FileTypeIcon
                        mimeType={artifact.mime_type}
                        fileName={artifact.name}
                        className="w-12 h-12"
                      />
                    </div>
                    <div className="flex-1 min-w-0">
                      <div className="flex items-start justify-between gap-2 mb-1">
                        <h3 className="text-lg font-semibold text-gray-900 truncate" title={artifact.name}>
                          {truncateText(artifact.name, 25)}
                        </h3>
                        <CopyIconButton
                          text={artifact.id}
                          successMessage="Artifact ID copied!"
                        />
                      </div>
                      <span
                        className={`inline-block px-2 py-0.5 text-xs font-medium rounded ${getTypeColor(artifact.type)}`}
                      >
                        {artifact.type}
                      </span>
                    </div>
                  </div>

                  {/* Description */}
                  {artifact.description && (
                    <p className="text-sm text-gray-600 mb-4 line-clamp-2" title={artifact.description}>
                      {artifact.description}
                    </p>
                  )}

                  {/* Metadata */}
                  <div className="space-y-2 mb-4 text-sm">
                    <div className="flex items-center justify-between text-gray-600">
                      <span className="flex items-center gap-1.5">
                        <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M7 7h.01M7 3h5c.512 0 1.024.195 1.414.586l7 7a2 2 0 010 2.828l-7 7a2 2 0 01-2.828 0l-7-7A1.994 1.994 0 013 12V7a4 4 0 014-4z" />
                        </svg>
                        Version
                      </span>
                      <span className="font-medium text-gray-900">{artifact.current_version}</span>
                    </div>
                    <div className="flex items-center justify-between text-gray-600">
                      <span className="flex items-center gap-1.5">
                        <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 7v10c0 2 1 3 3 3h10c2 0 3-1 3-3V7c0-2-1-3-3-3H7C5 4 4 5 4 7z" />
                        </svg>
                        Size
                      </span>
                      <span className="font-medium text-gray-900">{formatFileSize(artifact.file_size)}</span>
                    </div>
                    <div className="flex items-center justify-between text-gray-600">
                      <span className="flex items-center gap-1.5">
                        <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                        </svg>
                        Updated
                      </span>
                      <span className="font-medium text-gray-900" title={formatDateShort(artifact.updated_at)}>
                        {formatRelativeTime(artifact.updated_at)}
                      </span>
                    </div>
                  </div>

                  {/* Tags */}
                  {artifact.tags && artifact.tags.length > 0 && (
                    <div className="flex flex-wrap gap-1.5 mb-4">
                      {artifact.tags.slice(0, 3).map((tag, idx) => (
                        <span
                          key={idx}
                          className="inline-flex items-center px-2 py-0.5 text-xs bg-gray-100 text-gray-700 rounded-full"
                        >
                          #{tag}
                        </span>
                      ))}
                      {artifact.tags.length > 3 && (
                        <span className="inline-flex items-center px-2 py-0.5 text-xs text-gray-500">
                          +{artifact.tags.length - 3} more
                        </span>
                      )}
                    </div>
                  )}

                  {/* Actions */}
                  <div className="flex gap-2 pt-4 border-t border-gray-100">
                    <Link
                      to={`/artifacts/${artifact.id}`}
                      className="flex-1 inline-flex items-center justify-center gap-2 bg-blue-600 text-white py-2 px-3 rounded-md hover:bg-blue-700 text-sm font-medium transition-colors"
                    >
                      <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
                      </svg>
                      View
                    </Link>
                    <button
                      onClick={() => openDeleteDialog(artifact.id)}
                      className="inline-flex items-center gap-2 bg-red-50 text-red-700 py-2 px-3 rounded-md hover:bg-red-100 text-sm font-medium transition-colors"
                      title="Delete artifact"
                    >
                      <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                      </svg>
                    </button>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </>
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
