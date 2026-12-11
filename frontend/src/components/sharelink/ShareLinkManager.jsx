import React, { useState, useEffect, useCallback } from 'react';
import shareLinkService from '../../services/shareLinkService';
import CreateShareLink from './CreateShareLink';
import ConfirmDialog from '../common/ConfirmDialog';
import QRCodeModal from '../common/QRCodeModal';
import showToast from '../../utils/toast';
import { formatDate } from '../../utils/formatters';

const ShareLinkManager = ({ artifactId }) => {
  const [links, setLinks] = useState([]);
  const [loading, setLoading] = useState(true);
  const [showCreateDialog, setShowCreateDialog] = useState(false);
  const [copiedLinkId, setCopiedLinkId] = useState(null);
  const [confirmDialog, setConfirmDialog] = useState({ isOpen: false, type: '', linkId: '' });
  const [qrCodeModal, setQrCodeModal] = useState({ isOpen: false, url: '', title: '' });

  const loadLinks = useCallback(async () => {
    try {
      setLoading(true);
      const response = await shareLinkService.getArtifactLinks(artifactId);
      setLinks(response.links || []);
    } catch (err) {
      showToast.error(err.response?.data?.error || 'Failed to load shareable links');
    } finally {
      setLoading(false);
    }
  }, [artifactId]);

  useEffect(() => {
    loadLinks();
  }, [loadLinks]);

  const handleCopyLink = async (link) => {
    // Use the shareable_url from backend (which points to backend download endpoint)
    const url = link.shareable_url || `http://localhost:8080/share/${link.token}`;
    try {
      await navigator.clipboard.writeText(url);
      setCopiedLinkId(link.id);
      setTimeout(() => setCopiedLinkId(null), 2000);
      showToast.success('Link copied to clipboard!');
    } catch {
      showToast.error('Failed to copy link');
    }
  };

  const handleShowQRCode = (link) => {
    const url = link.shareable_url || `http://localhost:8080/share/${link.token}`;
    setQrCodeModal({
      isOpen: true,
      url: url,
      title: link.description ? `QR Code - ${link.description}` : 'Shareable Link QR Code'
    });
  };

  const handleRevokeLink = async (linkId) => {
    const loadingToast = showToast.loading('Revoking link...');
    try {
      await shareLinkService.revokeLink(linkId);
      showToast.dismiss(loadingToast);
      showToast.success('Link revoked successfully');
      loadLinks();
    } catch (err) {
      showToast.dismiss(loadingToast);
      showToast.error(err.response?.data?.error || 'Failed to revoke link');
    }
  };

  const handleReactivateLink = async (linkId) => {
    const loadingToast = showToast.loading('Reactivating link...');
    try {
      await shareLinkService.reactivateLink(linkId);
      showToast.dismiss(loadingToast);
      showToast.success('Link reactivated successfully');
      loadLinks();
    } catch (err) {
      showToast.dismiss(loadingToast);
      showToast.error(err.response?.data?.error || 'Failed to reactivate link');
    }
  };

  const handleDeleteLink = async (linkId) => {
    const loadingToast = showToast.loading('Deleting link...');
    try {
      await shareLinkService.deleteLink(linkId);
      showToast.dismiss(loadingToast);
      showToast.success('Link deleted successfully');
      loadLinks();
    } catch (err) {
      showToast.dismiss(loadingToast);
      showToast.error(err.response?.data?.error || 'Failed to delete link');
    }
  };

  const isExpired = (expiresAt) => {
    return new Date(expiresAt) < new Date();
  };

  const getDownloadsDisplay = (link) => {
    if (link.max_downloads === 0) {
      return `${link.download_count} downloads`;
    }
    return `${link.download_count} / ${link.max_downloads} downloads`;
  };

  if (loading) {
    return (
      <div className="flex justify-center items-center py-8">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-500"></div>
      </div>
    );
  }

  return (
    <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
      <div className="flex justify-between items-center mb-6">
        <h3 className="text-lg font-semibold text-gray-900">Shareable Links</h3>
        <button
          onClick={() => setShowCreateDialog(true)}
          className="px-4 py-2 bg-blue-500 text-white rounded-md hover:bg-blue-600 transition-colors flex items-center gap-2"
        >
          <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
          </svg>
          Create Link
        </button>
      </div>

      {links.length === 0 ? (
        <div className="text-center py-8 text-gray-500">
          <svg className="w-12 h-12 mx-auto mb-3 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13.828 10.172a4 4 0 00-5.656 0l-4 4a4 4 0 105.656 5.656l1.102-1.101m-.758-4.899a4 4 0 005.656 0l4-4a4 4 0 00-5.656-5.656l-1.1 1.1" />
          </svg>
          <p>No shareable links yet</p>
          <p className="text-sm mt-1">Create a link to share this artifact without requiring login</p>
        </div>
      ) : (
        <div className="space-y-4">
          {links.map((link) => {
            const expired = isExpired(link.expires_at);
            const maxReached = link.max_downloads > 0 && link.download_count >= link.max_downloads;
            const inactive = !link.is_active || expired || maxReached;

            return (
              <div
                key={link.id}
                className={`border rounded-lg p-4 ${inactive ? 'bg-gray-50 border-gray-300' : 'border-gray-200'}`}
              >
                <div className="flex justify-between items-start mb-3">
                  <div className="flex-1">
                    {link.description && (
                      <p className="font-medium text-gray-900 mb-1">{link.description}</p>
                    )}
                    <div className="flex items-center gap-2">
                      <span className={`inline-flex items-center px-2 py-1 rounded text-xs font-medium ${
                        inactive ? 'bg-gray-200 text-gray-700' : 'bg-green-100 text-green-800'
                      }`}>
                        {inactive ? 'Inactive' : 'Active'}
                      </span>
                      {expired && (
                        <span className="text-xs text-red-600">Expired</span>
                      )}
                      {maxReached && (
                        <span className="text-xs text-orange-600">Max downloads reached</span>
                      )}
                    </div>
                  </div>
                  <div className="flex gap-2">
                    <button
                      onClick={() => handleCopyLink(link)}
                      className="p-2 text-blue-600 hover:bg-blue-50 rounded transition-colors"
                      title="Copy link"
                    >
                      {copiedLinkId === link.id ? (
                        <svg className="w-5 h-5 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 13l4 4L19 7" />
                        </svg>
                      ) : (
                        <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8 16H6a2 2 0 01-2-2V6a2 2 0 012-2h8a2 2 0 012 2v2m-6 12h8a2 2 0 002-2v-8a2 2 0 00-2-2h-8a2 2 0 00-2 2v8a2 2 0 002 2z" />
                        </svg>
                      )}
                    </button>
                    <button
                      onClick={() => handleShowQRCode(link)}
                      className="p-2 text-purple-600 hover:bg-purple-50 rounded transition-colors"
                      title="Show QR Code"
                    >
                      <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v1m6 11h2m-6 0h-2v4m0-11v3m0 0h.01M12 12h4.01M16 20h4M4 12h4m12 0h.01M5 8h2a1 1 0 001-1V5a1 1 0 00-1-1H5a1 1 0 00-1 1v2a1 1 0 001 1zm12 0h2a1 1 0 001-1V5a1 1 0 00-1-1h-2a1 1 0 00-1 1v2a1 1 0 001 1zM5 20h2a1 1 0 001-1v-2a1 1 0 00-1-1H5a1 1 0 00-1 1v2a1 1 0 001 1z" />
                      </svg>
                    </button>
                    {link.is_active && (
                      <button
                        onClick={() => setConfirmDialog({ isOpen: true, type: 'revoke', linkId: link.id })}
                        className="p-2 text-orange-600 hover:bg-orange-50 rounded transition-colors"
                        title="Revoke link"
                      >
                        <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
                        </svg>
                      </button>
                    )}
                    {!link.is_active && !expired && !maxReached && (
                      <button
                        onClick={() => setConfirmDialog({ isOpen: true, type: 'reactivate', linkId: link.id })}
                        className="p-2 text-green-600 hover:bg-green-50 rounded transition-colors"
                        title="Reactivate link"
                      >
                        <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                        </svg>
                      </button>
                    )}
                    <button
                      onClick={() => setConfirmDialog({ isOpen: true, type: 'delete', linkId: link.id })}
                      className="p-2 text-red-600 hover:bg-red-50 rounded transition-colors"
                      title="Delete link"
                    >
                      <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                      </svg>
                    </button>
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-4 text-sm text-gray-600">
                  <div>
                    <span className="font-medium">Created:</span> {formatDate(link.created_at)}
                  </div>
                  <div>
                    <span className="font-medium">Expires:</span> {formatDate(link.expires_at)}
                  </div>
                  <div>
                    <span className="font-medium">Downloads:</span> {getDownloadsDisplay(link)}
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      )}

      {showCreateDialog && (
        <CreateShareLink
          artifactId={artifactId}
          onClose={() => setShowCreateDialog(false)}
          onSuccess={(result) => {
            loadLinks();
            // Optionally show the new link URL and copy to clipboard
            if (result.shareable_url) {
              navigator.clipboard.writeText(result.shareable_url);
              showToast.success('Link created and copied to clipboard!');
            } else {
              showToast.success('Link created successfully!');
            }
          }}
        />
      )}

      <QRCodeModal
        isOpen={qrCodeModal.isOpen}
        onClose={() => setQrCodeModal({ isOpen: false, url: '', title: '' })}
        url={qrCodeModal.url}
        title={qrCodeModal.title}
      />

      <ConfirmDialog
        isOpen={confirmDialog.isOpen}
        onClose={() => setConfirmDialog({ isOpen: false, type: '', linkId: '' })}
        onConfirm={() => {
          if (confirmDialog.type === 'revoke') {
            handleRevokeLink(confirmDialog.linkId);
          } else if (confirmDialog.type === 'reactivate') {
            handleReactivateLink(confirmDialog.linkId);
          } else if (confirmDialog.type === 'delete') {
            handleDeleteLink(confirmDialog.linkId);
          }
          setConfirmDialog({ isOpen: false, type: '', linkId: '' });
        }}
        title={
          confirmDialog.type === 'revoke' ? 'Revoke Link' :
          confirmDialog.type === 'reactivate' ? 'Reactivate Link' :
          'Delete Link'
        }
        message={
          confirmDialog.type === 'revoke'
            ? 'Are you sure you want to revoke this link? It will no longer work.'
            : confirmDialog.type === 'reactivate'
            ? 'Are you sure you want to reactivate this link? It will become active and usable again.'
            : 'Are you sure you want to permanently delete this link? This action cannot be undone.'
        }
        confirmText={
          confirmDialog.type === 'revoke' ? 'Revoke' :
          confirmDialog.type === 'reactivate' ? 'Reactivate' :
          'Delete'
        }
        type={
          confirmDialog.type === 'revoke' ? 'warning' :
          confirmDialog.type === 'reactivate' ? 'info' :
          'danger'
        }
      />
    </div>
  );
};

export default ShareLinkManager;
