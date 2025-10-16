import { useState, useEffect } from 'react';
import artifactService from '../../services/artifactService';

const VersionCompare = ({ artifact, isOpen, onClose }) => {
  const [version1, setVersion1] = useState(null);
  const [version2, setVersion2] = useState(null);
  const [history, setHistory] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    if (isOpen && artifact) {
      fetchHistory();
    }
  }, [isOpen, artifact]);

  const fetchHistory = async () => {
    try {
      setLoading(true);
      const response = await artifactService.getArtifactHistory(artifact.id);
      setHistory(response.history || []);

      // Set default selections (current and previous version)
      if (response.history && response.history.length > 0) {
        setVersion2(response.history[0].version); // Latest
        if (response.history.length > 1) {
          setVersion1(response.history[1].version); // Previous
        }
      }
    } catch (err) {
      setError('Failed to load version history');
    } finally {
      setLoading(false);
    }
  };

  const getVersionInfo = (versionNumber) => {
    return history.find(v => v.version === versionNumber);
  };

  const formatDate = (timestamp) => {
    if (!timestamp) return 'N/A';
    return new Date(timestamp).toLocaleString();
  };

  const formatHash = (hash) => {
    if (!hash) return 'N/A';
    return `${hash.substring(0, 16)}...${hash.substring(hash.length - 16)}`;
  };

  if (!isOpen) return null;

  const v1Info = version1 ? getVersionInfo(version1) : null;
  const v2Info = version2 ? getVersionInfo(version2) : null;

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4">
      <div className="bg-white rounded-lg shadow-2xl w-full max-w-6xl max-h-[90vh] overflow-hidden flex flex-col">
        {/* Header */}
        <div className="flex justify-between items-center p-6 border-b border-gray-200">
          <h2 className="text-2xl font-bold text-gray-800">Version Comparison</h2>
          <button
            onClick={onClose}
            className="text-gray-500 hover:text-gray-700 text-2xl leading-none"
          >
            ×
          </button>
        </div>

        {/* Content */}
        <div className="flex-1 overflow-y-auto p-6">
          {loading ? (
            <div className="text-center py-12">Loading...</div>
          ) : error ? (
            <div className="text-center py-12 text-red-600">{error}</div>
          ) : (
            <div className="space-y-6">
              {/* Version Selectors */}
              <div className="grid grid-cols-2 gap-6">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Version 1 (Older)
                  </label>
                  <select
                    value={version1 || ''}
                    onChange={(e) => setVersion1(parseInt(e.target.value))}
                    className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                  >
                    <option value="">Select version...</option>
                    {history.map((v) => (
                      <option key={v.version} value={v.version}>
                        Version {v.version} - {formatDate(v.timestamp)}
                      </option>
                    ))}
                  </select>
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-2">
                    Version 2 (Newer)
                  </label>
                  <select
                    value={version2 || ''}
                    onChange={(e) => setVersion2(parseInt(e.target.value))}
                    className="w-full px-4 py-2 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                  >
                    <option value="">Select version...</option>
                    {history.map((v) => (
                      <option key={v.version} value={v.version}>
                        Version {v.version} - {formatDate(v.timestamp)}
                      </option>
                    ))}
                  </select>
                </div>
              </div>

              {/* Comparison View */}
              {v1Info && v2Info && (
                <div className="grid grid-cols-2 gap-6">
                  {/* Version 1 */}
                  <div className="border-2 border-blue-200 rounded-lg p-6 bg-blue-50">
                    <div className="flex items-center justify-between mb-4">
                      <h3 className="text-xl font-bold text-blue-900">Version {v1Info.version}</h3>
                      <span className="px-3 py-1 bg-blue-600 text-white text-sm rounded-full">
                        {v1Info.action}
                      </span>
                    </div>

                    <div className="space-y-4">
                      <div className="bg-white rounded-lg p-4 border border-blue-200">
                        <div className="text-sm text-gray-600 mb-1">Timestamp</div>
                        <div className="font-medium text-gray-900">{formatDate(v1Info.timestamp)}</div>
                      </div>

                      <div className="bg-white rounded-lg p-4 border border-blue-200">
                        <div className="text-sm text-gray-600 mb-1">Document Hash</div>
                        <div className="font-mono text-xs text-gray-900 break-all">
                          {v1Info.document_hash}
                        </div>
                      </div>

                      <div className="bg-white rounded-lg p-4 border border-blue-200">
                        <div className="text-sm text-gray-600 mb-1">Block Index</div>
                        <div className="font-medium text-gray-900">#{v1Info.index}</div>
                      </div>

                      <div className="bg-white rounded-lg p-4 border border-blue-200">
                        <div className="text-sm text-gray-600 mb-1">Action</div>
                        <div className="font-medium text-gray-900">{v1Info.action}</div>
                      </div>
                    </div>
                  </div>

                  {/* Version 2 */}
                  <div className="border-2 border-green-200 rounded-lg p-6 bg-green-50">
                    <div className="flex items-center justify-between mb-4">
                      <h3 className="text-xl font-bold text-green-900">Version {v2Info.version}</h3>
                      <span className="px-3 py-1 bg-green-600 text-white text-sm rounded-full">
                        {v2Info.action}
                      </span>
                    </div>

                    <div className="space-y-4">
                      <div className="bg-white rounded-lg p-4 border border-green-200">
                        <div className="text-sm text-gray-600 mb-1">Timestamp</div>
                        <div className="font-medium text-gray-900">{formatDate(v2Info.timestamp)}</div>
                      </div>

                      <div className="bg-white rounded-lg p-4 border border-green-200">
                        <div className="text-sm text-gray-600 mb-1">Document Hash</div>
                        <div className="font-mono text-xs text-gray-900 break-all">
                          {v2Info.document_hash}
                        </div>
                      </div>

                      <div className="bg-white rounded-lg p-4 border border-green-200">
                        <div className="text-sm text-gray-600 mb-1">Block Index</div>
                        <div className="font-medium text-gray-900">#{v2Info.index}</div>
                      </div>

                      <div className="bg-white rounded-lg p-4 border border-green-200">
                        <div className="text-sm text-gray-600 mb-1">Action</div>
                        <div className="font-medium text-gray-900">{v2Info.action}</div>
                      </div>
                    </div>
                  </div>
                </div>
              )}

              {/* Differences Summary */}
              {v1Info && v2Info && (
                <div className="bg-gray-50 border border-gray-200 rounded-lg p-6">
                  <h3 className="text-lg font-semibold text-gray-800 mb-4">Changes Summary</h3>
                  <div className="space-y-3">
                    <div className="flex items-center justify-between">
                      <span className="text-gray-700">Version Increment:</span>
                      <span className="font-bold text-gray-900">
                        {v2Info.version - v1Info.version} version(s)
                      </span>
                    </div>

                    <div className="flex items-center justify-between">
                      <span className="text-gray-700">Time Difference:</span>
                      <span className="font-bold text-gray-900">
                        {Math.round(
                          (new Date(v2Info.timestamp) - new Date(v1Info.timestamp)) / (1000 * 60)
                        )}{' '}
                        minutes
                      </span>
                    </div>

                    <div className="flex items-center justify-between">
                      <span className="text-gray-700">Content Changed:</span>
                      <span className="font-bold text-gray-900">
                        {v1Info.document_hash !== v2Info.document_hash ? (
                          <span className="text-orange-600">Yes ✓</span>
                        ) : (
                          <span className="text-green-600">No</span>
                        )}
                      </span>
                    </div>

                    {v1Info.document_hash === v2Info.document_hash && (
                      <div className="mt-4 p-4 bg-yellow-50 border border-yellow-200 rounded-lg">
                        <p className="text-sm text-yellow-800">
                          <strong>Note:</strong> These versions have identical document hashes, which means
                          the content hasn't changed. This might be a metadata-only update or a permission change.
                        </p>
                      </div>
                    )}
                  </div>
                </div>
              )}

              {(!v1Info || !v2Info) && (
                <div className="text-center py-12 text-gray-500">
                  Please select two versions to compare
                </div>
              )}
            </div>
          )}
        </div>

        {/* Footer */}
        <div className="border-t border-gray-200 px-6 py-4 bg-gray-50 flex justify-end gap-3">
          <button
            onClick={onClose}
            className="px-6 py-2 text-gray-700 border border-gray-300 rounded-lg hover:bg-gray-100 transition-colors"
          >
            Close
          </button>
        </div>
      </div>
    </div>
  );
};

export default VersionCompare;
