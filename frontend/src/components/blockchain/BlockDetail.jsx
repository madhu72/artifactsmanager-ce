import { useState } from 'react';

const BlockDetail = ({ block, artifact, blockchain, userNames, isOpen, onClose }) => {
  const [activeTab, setActiveTab] = useState('overview');

  if (!isOpen || !block) return null;

  const formatDate = (timestamp) => {
    if (!timestamp) return 'N/A';
    return new Date(timestamp).toLocaleString('en-US', {
      weekday: 'long',
      year: 'numeric',
      month: 'long',
      day: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit'
    });
  };

  const getActionColor = (action) => {
    switch (action) {
      case 'CREATE':
        return 'bg-green-100 text-green-800 border-green-300';
      case 'UPDATE':
        return 'bg-blue-100 text-blue-800 border-blue-300';
      case 'SHARE':
        return 'bg-purple-100 text-purple-800 border-purple-300';
      case 'COMMENT':
        return 'bg-yellow-100 text-yellow-800 border-yellow-300';
      default:
        return 'bg-gray-100 text-gray-800 border-gray-300';
    }
  };

  const isGenesisBlock = block.index === 0;
  const isLatestBlock = blockchain && block.index === blockchain.blocks.length - 1;

  const getPreviousBlock = () => {
    if (isGenesisBlock || !blockchain) return null;
    return blockchain.blocks.find(b => b.index === block.index - 1);
  };

  const getNextBlock = () => {
    if (isLatestBlock || !blockchain) return null;
    return blockchain.blocks.find(b => b.index === block.index + 1);
  };

  const previousBlock = getPreviousBlock();
  const nextBlock = getNextBlock();

  const verifyBlockHash = () => {
    if (!previousBlock) return true; // Genesis block is always valid
    return block.previous_hash === previousBlock.hash;
  };

  const isHashValid = verifyBlockHash();

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50 p-4">
      <div className="bg-white rounded-lg shadow-2xl w-full max-w-5xl max-h-[90vh] overflow-hidden flex flex-col">
        {/* Header */}
        <div className="flex justify-between items-start p-6 border-b border-gray-200 bg-gradient-to-r from-blue-50 to-purple-50">
          <div className="flex-1">
            <div className="flex items-center space-x-3 mb-2">
              <h2 className="text-3xl font-bold text-gray-800">Block #{block.index}</h2>
              <span
                className={`px-3 py-1 rounded-full text-sm font-medium border ${getActionColor(
                  block.action
                )}`}
              >
                {block.action}
              </span>
              {isGenesisBlock && (
                <span className="px-3 py-1 rounded-full text-sm font-medium bg-green-100 text-green-800 border border-green-300">
                  Genesis Block
                </span>
              )}
              {isLatestBlock && (
                <span className="px-3 py-1 rounded-full text-sm font-medium bg-blue-100 text-blue-800 border border-blue-300">
                  Latest
                </span>
              )}
              {isHashValid ? (
                <span className="px-3 py-1 rounded-full text-sm font-medium bg-green-100 text-green-800 border border-green-300">
                  ✓ Verified
                </span>
              ) : (
                <span className="px-3 py-1 rounded-full text-sm font-medium bg-red-100 text-red-800 border border-red-300">
                  ✗ Invalid
                </span>
              )}
            </div>
            <div className="text-sm text-gray-600">{formatDate(block.timestamp)}</div>
          </div>
          <button
            onClick={onClose}
            className="text-gray-500 hover:text-gray-700 text-3xl leading-none font-bold ml-4"
          >
            ×
          </button>
        </div>

        {/* Tabs */}
        <div className="border-b border-gray-200 bg-gray-50">
          <nav className="flex px-6">
            <button
              onClick={() => setActiveTab('overview')}
              className={`px-4 py-3 font-medium border-b-2 transition-colors ${
                activeTab === 'overview'
                  ? 'border-blue-600 text-blue-600'
                  : 'border-transparent text-gray-600 hover:text-gray-800'
              }`}
            >
              Overview
            </button>
            <button
              onClick={() => setActiveTab('hashes')}
              className={`px-4 py-3 font-medium border-b-2 transition-colors ${
                activeTab === 'hashes'
                  ? 'border-blue-600 text-blue-600'
                  : 'border-transparent text-gray-600 hover:text-gray-800'
              }`}
            >
              Hashes & Verification
            </button>
            <button
              onClick={() => setActiveTab('metadata')}
              className={`px-4 py-3 font-medium border-b-2 transition-colors ${
                activeTab === 'metadata'
                  ? 'border-blue-600 text-blue-600'
                  : 'border-transparent text-gray-600 hover:text-gray-800'
              }`}
            >
              Metadata
            </button>
            <button
              onClick={() => setActiveTab('chain')}
              className={`px-4 py-3 font-medium border-b-2 transition-colors ${
                activeTab === 'chain'
                  ? 'border-blue-600 text-blue-600'
                  : 'border-transparent text-gray-600 hover:text-gray-800'
              }`}
            >
              Chain Position
            </button>
          </nav>
        </div>

        {/* Content */}
        <div className="flex-1 overflow-y-auto p-6">
          {activeTab === 'overview' && (
            <div className="space-y-6">
              <div className="grid grid-cols-2 gap-6">
                <div className="bg-gray-50 rounded-lg p-4 border border-gray-200">
                  <div className="text-sm font-medium text-gray-600 mb-1">Block Index</div>
                  <div className="text-2xl font-bold text-gray-900">{block.index}</div>
                </div>
                <div className="bg-gray-50 rounded-lg p-4 border border-gray-200">
                  <div className="text-sm font-medium text-gray-600 mb-1">Version</div>
                  <div className="text-2xl font-bold text-gray-900">{block.version}</div>
                </div>
                <div className="bg-gray-50 rounded-lg p-4 border border-gray-200">
                  <div className="text-sm font-medium text-gray-600 mb-1">Nonce</div>
                  <div className="text-2xl font-bold text-gray-900">{block.nonce}</div>
                </div>
                <div className="bg-gray-50 rounded-lg p-4 border border-gray-200">
                  <div className="text-sm font-medium text-gray-600 mb-1">Action</div>
                  <div className="text-2xl font-bold text-gray-900">{block.action}</div>
                </div>
              </div>

              <div className="space-y-4">
                <div className="border border-gray-200 rounded-lg p-4">
                  <div className="text-sm font-medium text-gray-600 mb-2">Timestamp</div>
                  <div className="font-mono text-sm text-gray-800">{formatDate(block.timestamp)}</div>
                </div>

                <div className="border border-gray-200 rounded-lg p-4">
                  <div className="text-sm font-medium text-gray-600 mb-2">Creator</div>
                  <div className="text-sm text-gray-800 font-medium">
                    {userNames?.get(block.creator_id) || 'Loading...'}
                  </div>
                  <div className="font-mono text-xs text-gray-500 mt-1">{block.creator_id}</div>
                </div>

                <div className="border border-gray-200 rounded-lg p-4">
                  <div className="text-sm font-medium text-gray-600 mb-2">Actor</div>
                  <div className="text-sm text-gray-800 font-medium">
                    {userNames?.get(block.actor_id) || 'Loading...'}
                  </div>
                  <div className="font-mono text-xs text-gray-500 mt-1">{block.actor_id}</div>
                </div>

                {block.approval_hash && (
                  <div className="border border-gray-200 rounded-lg p-4">
                    <div className="text-sm font-medium text-gray-600 mb-2">Approval Hash</div>
                    <div className="font-mono text-sm text-gray-800 break-all">{block.approval_hash}</div>
                  </div>
                )}
              </div>
            </div>
          )}

          {activeTab === 'hashes' && (
            <div className="space-y-6">
              <div className="bg-blue-50 border border-blue-200 rounded-lg p-4">
                <div className="text-sm font-medium text-blue-800 mb-2">Block Hash</div>
                <div className="font-mono text-sm text-blue-900 break-all bg-white p-3 rounded border border-blue-200">
                  {block.hash}
                </div>
              </div>

              {!isGenesisBlock && (
                <div className={`${isHashValid ? 'bg-green-50 border-green-200' : 'bg-red-50 border-red-200'} border rounded-lg p-4`}>
                  <div className="flex items-center justify-between mb-2">
                    <div className={`text-sm font-medium ${isHashValid ? 'text-green-800' : 'text-red-800'}`}>
                      Previous Hash
                    </div>
                    {isHashValid ? (
                      <span className="text-green-600 text-sm font-medium">✓ Matches</span>
                    ) : (
                      <span className="text-red-600 text-sm font-medium">✗ Mismatch</span>
                    )}
                  </div>
                  <div className={`font-mono text-sm ${isHashValid ? 'text-green-900' : 'text-red-900'} break-all bg-white p-3 rounded border ${isHashValid ? 'border-green-200' : 'border-red-200'}`}>
                    {block.previous_hash}
                  </div>
                  {previousBlock && (
                    <div className="mt-2 text-xs text-gray-600">
                      Should match: <code className="bg-white px-2 py-1 rounded">{previousBlock.hash}</code>
                    </div>
                  )}
                </div>
              )}

              <div className="bg-purple-50 border border-purple-200 rounded-lg p-4">
                <div className="text-sm font-medium text-purple-800 mb-2">Document Hash</div>
                <div className="font-mono text-sm text-purple-900 break-all bg-white p-3 rounded border border-purple-200">
                  {block.document_hash}
                </div>
                <div className="mt-2 text-xs text-purple-700">
                  SHA-256 checksum of the document at this version
                </div>
              </div>

              {block.signature && (
                <div className="bg-gray-50 border border-gray-200 rounded-lg p-4">
                  <div className="text-sm font-medium text-gray-800 mb-2">Digital Signature</div>
                  <div className="font-mono text-sm text-gray-900 break-all bg-white p-3 rounded border border-gray-200">
                    {block.signature}
                  </div>
                </div>
              )}
            </div>
          )}

          {activeTab === 'metadata' && (
            <div className="space-y-4">
              {block.metadata && Object.keys(block.metadata).length > 0 ? (
                <div className="border border-gray-200 rounded-lg overflow-hidden">
                  <table className="min-w-full divide-y divide-gray-200">
                    <thead className="bg-gray-50">
                      <tr>
                        <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                          Key
                        </th>
                        <th className="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                          Value
                        </th>
                      </tr>
                    </thead>
                    <tbody className="bg-white divide-y divide-gray-200">
                      {Object.entries(block.metadata).map(([key, value]) => (
                        <tr key={key}>
                          <td className="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
                            {key}
                          </td>
                          <td className="px-6 py-4 text-sm text-gray-700 break-all">
                            {typeof value === 'object' ? JSON.stringify(value, null, 2) : String(value)}
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              ) : (
                <div className="text-center py-12 text-gray-500">
                  No metadata available for this block
                </div>
              )}
            </div>
          )}

          {activeTab === 'chain' && (
            <div className="space-y-6">
              <div className="grid grid-cols-3 gap-4">
                <div className="bg-gray-50 border border-gray-200 rounded-lg p-4 text-center">
                  <div className="text-sm text-gray-600 mb-1">Previous Block</div>
                  <div className="text-2xl font-bold text-gray-900">
                    {isGenesisBlock ? 'None' : `#${block.index - 1}`}
                  </div>
                </div>
                <div className="bg-blue-50 border border-blue-200 rounded-lg p-4 text-center">
                  <div className="text-sm text-blue-600 mb-1">Current Block</div>
                  <div className="text-2xl font-bold text-blue-900">#{block.index}</div>
                </div>
                <div className="bg-gray-50 border border-gray-200 rounded-lg p-4 text-center">
                  <div className="text-sm text-gray-600 mb-1">Next Block</div>
                  <div className="text-2xl font-bold text-gray-900">
                    {isLatestBlock ? 'None' : `#${block.index + 1}`}
                  </div>
                </div>
              </div>

              {/* Visual chain representation */}
              <div className="bg-gray-50 border border-gray-200 rounded-lg p-6">
                <div className="text-sm font-medium text-gray-800 mb-4">Chain Position</div>
                <div className="flex items-center justify-center space-x-2">
                  {previousBlock && (
                    <>
                      <div className="bg-white border border-gray-300 rounded px-4 py-2 text-sm">
                        Block #{previousBlock.index}
                      </div>
                      <div className="text-gray-400">→</div>
                    </>
                  )}
                  <div className="bg-blue-500 text-white font-bold rounded px-4 py-2 text-sm">
                    Block #{block.index}
                  </div>
                  {nextBlock && (
                    <>
                      <div className="text-gray-400">→</div>
                      <div className="bg-white border border-gray-300 rounded px-4 py-2 text-sm">
                        Block #{nextBlock.index}
                      </div>
                    </>
                  )}
                </div>
              </div>

              <div className="bg-gray-50 border border-gray-200 rounded-lg p-4">
                <div className="text-sm font-medium text-gray-800 mb-3">Chain Statistics</div>
                <div className="grid grid-cols-2 gap-4">
                  <div>
                    <div className="text-xs text-gray-600">Position in Chain</div>
                    <div className="font-mono text-sm">
                      {block.index + 1} of {blockchain?.blocks?.length || 0}
                    </div>
                  </div>
                  <div>
                    <div className="text-xs text-gray-600">Blocks After This</div>
                    <div className="font-mono text-sm">
                      {blockchain?.blocks?.length ? blockchain.blocks.length - block.index - 1 : 0}
                    </div>
                  </div>
                </div>
              </div>
            </div>
          )}
        </div>

        {/* Footer */}
        <div className="border-t border-gray-200 px-6 py-4 bg-gray-50 flex justify-end">
          <button
            onClick={onClose}
            className="px-6 py-2 text-gray-700 border border-gray-300 rounded-lg hover:bg-gray-100 transition-colors font-medium"
          >
            Close
          </button>
        </div>
      </div>
    </div>
  );
};

export default BlockDetail;
