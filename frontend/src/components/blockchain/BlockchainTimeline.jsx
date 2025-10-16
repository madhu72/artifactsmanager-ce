import { useState, useEffect } from 'react';
import BlockDetail from './BlockDetail';
import { getUserInfoBatch, getDisplayName } from '../../utils/userUtils';

const BlockchainTimeline = ({ blockchain, artifact }) => {
  const [selectedBlock, setSelectedBlock] = useState(null);
  const [showBlockDetail, setShowBlockDetail] = useState(false);
  const [userNames, setUserNames] = useState(new Map());

  useEffect(() => {
    if (blockchain && blockchain.blocks) {
      // Extract all unique user IDs
      const userIds = new Set();
      blockchain.blocks.forEach(block => {
        if (block.creator_id) userIds.add(block.creator_id);
        if (block.actor_id) userIds.add(block.actor_id);
      });

      // Fetch all user information
      getUserInfoBatch([...userIds]).then(usersMap => {
        const namesMap = new Map();
        usersMap.forEach((user, userId) => {
          namesMap.set(userId, getDisplayName(user));
        });
        setUserNames(namesMap);
      });
    }
  }, [blockchain]);

  if (!blockchain || !blockchain.blocks || blockchain.blocks.length === 0) {
    return (
      <div className="text-center py-8 text-gray-500">
        No blockchain data available
      </div>
    );
  }

  const handleBlockClick = (block) => {
    setSelectedBlock(block);
    setShowBlockDetail(true);
  };

  const getActionColor = (action) => {
    switch (action) {
      case 'CREATE':
        return 'bg-green-500';
      case 'UPDATE':
        return 'bg-blue-500';
      case 'SHARE':
        return 'bg-purple-500';
      case 'COMMENT':
        return 'bg-yellow-500';
      default:
        return 'bg-gray-500';
    }
  };

  const getActionIcon = (action) => {
    switch (action) {
      case 'CREATE':
        return '🎯';
      case 'UPDATE':
        return '📝';
      case 'SHARE':
        return '🔗';
      case 'COMMENT':
        return '💬';
      default:
        return '📄';
    }
  };

  const formatDate = (timestamp) => {
    return new Date(timestamp).toLocaleString('en-US', {
      month: 'short',
      day: 'numeric',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit'
    });
  };

  const formatHash = (hash) => {
    if (!hash) return 'N/A';
    return `${hash.substring(0, 8)}...${hash.substring(hash.length - 8)}`;
  };

  return (
    <div className="space-y-6">
      {/* Chain Stats */}
      <div className="grid grid-cols-3 gap-4 mb-6">
        <div className="bg-blue-50 border border-blue-200 rounded-lg p-4">
          <div className="text-sm text-blue-600 font-medium">Total Blocks</div>
          <div className="text-2xl font-bold text-blue-900">{blockchain.blocks.length}</div>
        </div>
        <div className="bg-purple-50 border border-purple-200 rounded-lg p-4">
          <div className="text-sm text-purple-600 font-medium">Difficulty</div>
          <div className="text-2xl font-bold text-purple-900">{blockchain.difficulty}</div>
        </div>
        <div className="bg-green-50 border border-green-200 rounded-lg p-4">
          <div className="text-sm text-green-600 font-medium">Pending Blocks</div>
          <div className="text-2xl font-bold text-green-900">
            {blockchain.pending_blocks?.length || 0}
          </div>
        </div>
      </div>

      {/* Timeline */}
      <div className="relative">
        {/* Vertical line */}
        <div className="absolute left-6 top-0 bottom-0 w-0.5 bg-gray-300"></div>

        {/* Blocks */}
        <div className="space-y-6">
          {blockchain.blocks.map((block, index) => (
            <div key={block.index} className="relative pl-16">
              {/* Timeline dot */}
              <div
                className={`absolute left-3 w-6 h-6 rounded-full ${getActionColor(
                  block.action
                )} border-4 border-white shadow-md flex items-center justify-center cursor-pointer hover:scale-110 transition-transform`}
                onClick={() => handleBlockClick(block)}
                title={`Click to view block #${block.index} details`}
              >
                <span className="text-xs">{getActionIcon(block.action)}</span>
              </div>

              {/* Block Card */}
              <div
                className="bg-white border border-gray-200 rounded-lg p-4 shadow-sm hover:shadow-md transition-shadow cursor-pointer"
                onClick={() => handleBlockClick(block)}
              >
                <div className="flex justify-between items-start mb-2">
                  <div>
                    <h3 className="text-lg font-semibold text-gray-800">
                      Block #{block.index}
                      {index === 0 && (
                        <span className="ml-2 text-xs bg-green-100 text-green-800 px-2 py-1 rounded-full">
                          Genesis
                        </span>
                      )}
                      {index === blockchain.blocks.length - 1 && (
                        <span className="ml-2 text-xs bg-blue-100 text-blue-800 px-2 py-1 rounded-full">
                          Latest
                        </span>
                      )}
                    </h3>
                    <p className="text-sm text-gray-500">{formatDate(block.timestamp)}</p>
                  </div>
                  <span
                    className={`px-3 py-1 rounded-full text-xs font-medium text-white ${getActionColor(
                      block.action
                    )}`}
                  >
                    {block.action}
                  </span>
                </div>

                <div className="grid grid-cols-2 gap-4 mt-3">
                  <div>
                    <div className="text-xs text-gray-500">Version</div>
                    <div className="font-mono text-sm">{block.version}</div>
                  </div>
                  <div>
                    <div className="text-xs text-gray-500">Nonce</div>
                    <div className="font-mono text-sm">{block.nonce}</div>
                  </div>
                </div>

                <div className="mt-3 space-y-2">
                  <div>
                    <div className="text-xs text-gray-500">Block Hash</div>
                    <div className="font-mono text-xs bg-gray-50 px-2 py-1 rounded break-all">
                      {formatHash(block.hash)}
                    </div>
                  </div>
                  {index > 0 && (
                    <div>
                      <div className="text-xs text-gray-500">Previous Hash</div>
                      <div className="font-mono text-xs bg-gray-50 px-2 py-1 rounded break-all">
                        {formatHash(block.previous_hash)}
                      </div>
                    </div>
                  )}
                  <div>
                    <div className="text-xs text-gray-500">Document Hash</div>
                    <div className="font-mono text-xs bg-gray-50 px-2 py-1 rounded break-all">
                      {formatHash(block.document_hash)}
                    </div>
                  </div>
                </div>

                {block.metadata && Object.keys(block.metadata).length > 0 && (
                  <div className="mt-3">
                    <div className="text-xs text-gray-500 mb-1">Metadata</div>
                    <div className="text-xs bg-gray-50 px-2 py-1 rounded">
                      {Object.keys(block.metadata).length} entries
                    </div>
                  </div>
                )}

                <div className="mt-3 flex justify-between items-center text-xs text-gray-500">
                  <span>Creator: {userNames.get(block.creator_id) || 'Loading...'}</span>
                  <span>Actor: {userNames.get(block.actor_id) || 'Loading...'}</span>
                </div>
              </div>
            </div>
          ))}
        </div>
      </div>

      {/* Block Detail Modal */}
      {showBlockDetail && selectedBlock && (
        <BlockDetail
          block={selectedBlock}
          artifact={artifact}
          blockchain={blockchain}
          userNames={userNames}
          isOpen={showBlockDetail}
          onClose={() => setShowBlockDetail(false)}
        />
      )}
    </div>
  );
};

export default BlockchainTimeline;
