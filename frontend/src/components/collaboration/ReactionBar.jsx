import { useState, useEffect, useCallback } from 'react';
import reactionService from '../../services/reactionService';

const ReactionBar = ({ artifactId }) => {
  const [summary, setSummary] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const loadReactions = useCallback(async () => {
    try {
      setLoading(true);
      const response = await reactionService.getReactionSummary(artifactId);
      setSummary(response.summary);
      setError('');
    } catch (err) {
      console.error('Failed to load reactions:', err);
      setError('Failed to load reactions');
    } finally {
      setLoading(false);
    }
  }, [artifactId]);

  useEffect(() => {
    loadReactions();
  }, [loadReactions]);

  const handleReaction = async (type) => {
    try {
      // If user already has this reaction, remove it
      if (summary?.user_reaction === type) {
        await reactionService.removeReaction(artifactId);
      } else {
        // Add or change reaction
        await reactionService.addReaction(artifactId, { type });
      }
      await loadReactions();
    } catch (err) {
      console.error('Failed to update reaction:', err);
      setError('Failed to update reaction');
    }
  };

  if (loading) {
    return <div className="text-gray-500">Loading reactions...</div>;
  }

  if (error) {
    return <div className="text-red-600">{error}</div>;
  }

  const getButtonClass = (type) => {
    const isActive = summary?.user_reaction === type;
    const baseClass = "px-4 py-2 rounded-lg border transition-all duration-200 flex items-center space-x-2";

    if (isActive) {
      if (type === 'LIKE') return `${baseClass} bg-green-100 border-green-500 text-green-700`;
      if (type === 'DISLIKE') return `${baseClass} bg-red-100 border-red-500 text-red-700`;
      if (type === 'STAR') return `${baseClass} bg-yellow-100 border-yellow-500 text-yellow-700`;
    }

    return `${baseClass} bg-white border-gray-300 text-gray-700 hover:bg-gray-50`;
  };

  return (
    <div className="bg-white rounded-lg shadow p-4">
      <h3 className="text-lg font-semibold mb-4">Reactions</h3>

      <div className="flex space-x-3">
        <button
          onClick={() => handleReaction('LIKE')}
          className={getButtonClass('LIKE')}
          title="Like"
        >
          <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
            <path d="M2 10.5a1.5 1.5 0 113 0v6a1.5 1.5 0 01-3 0v-6zM6 10.333v5.43a2 2 0 001.106 1.79l.05.025A4 4 0 008.943 18h5.416a2 2 0 001.962-1.608l1.2-6A2 2 0 0015.56 8H12V4a2 2 0 00-2-2 1 1 0 00-1 1v.667a4 4 0 01-.8 2.4L6.8 7.933a4 4 0 00-.8 2.4z" />
          </svg>
          <span className="font-medium">{summary?.likes || 0}</span>
        </button>

        <button
          onClick={() => handleReaction('DISLIKE')}
          className={getButtonClass('DISLIKE')}
          title="Dislike"
        >
          <svg className="w-5 h-5 transform rotate-180" fill="currentColor" viewBox="0 0 20 20">
            <path d="M2 10.5a1.5 1.5 0 113 0v6a1.5 1.5 0 01-3 0v-6zM6 10.333v5.43a2 2 0 001.106 1.79l.05.025A4 4 0 008.943 18h5.416a2 2 0 001.962-1.608l1.2-6A2 2 0 0015.56 8H12V4a2 2 0 00-2-2 1 1 0 00-1 1v.667a4 4 0 01-.8 2.4L6.8 7.933a4 4 0 00-.8 2.4z" />
          </svg>
          <span className="font-medium">{summary?.dislikes || 0}</span>
        </button>

        <button
          onClick={() => handleReaction('STAR')}
          className={getButtonClass('STAR')}
          title="Star"
        >
          <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
            <path d="M9.049 2.927c.3-.921 1.603-.921 1.902 0l1.07 3.292a1 1 0 00.95.69h3.462c.969 0 1.371 1.24.588 1.81l-2.8 2.034a1 1 0 00-.364 1.118l1.07 3.292c.3.921-.755 1.688-1.54 1.118l-2.8-2.034a1 1 0 00-1.175 0l-2.8 2.034c-.784.57-1.838-.197-1.539-1.118l1.07-3.292a1 1 0 00-.364-1.118L2.98 8.72c-.783-.57-.38-1.81.588-1.81h3.461a1 1 0 00.951-.69l1.07-3.292z" />
          </svg>
          <span className="font-medium">{summary?.stars || 0}</span>
        </button>
      </div>

      {summary?.user_reaction && (
        <p className="mt-3 text-sm text-gray-600">
          You reacted with {summary.user_reaction.toLowerCase()}
        </p>
      )}
    </div>
  );
};

export default ReactionBar;
