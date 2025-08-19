'use client';

import { useEffect, useState } from 'react';
import { Stream } from '@/types';
import { api } from '@/lib/api';
import LoadingSpinner from '@/components/ui/LoadingSpinner';
import { formatDate, getStatusColor } from '@/lib/utils';
import { Radio, Plus, Play, Square, RotateCcw, Trash2, ExternalLink, Settings, FileText } from 'lucide-react';
import Link from 'next/link';
import toast from 'react-hot-toast';
import StreamLogs from '@/components/StreamLogs';

export default function StreamsPage() {
  const [streams, setStreams] = useState<Stream[]>([]);
  const [loading, setLoading] = useState(true);
  const [actionLoading, setActionLoading] = useState<string | null>(null);
  const [logsModalOpen, setLogsModalOpen] = useState(false);
  const [selectedStreamId, setSelectedStreamId] = useState<string | null>(null);

  useEffect(() => {
    fetchStreams();
  }, []);

  const getStatusLabel = (status: string): string => {
    switch (status) {
      case 'inactive':
        return 'Idle';
      case 'active':
        return 'Streaming';
      case 'starting':
        return 'Starting';
      case 'error':
        return 'Error';
      default:
        return status;
    }
  };

  const fetchStreams = async () => {
    try {
      const response = await api.get('/streams');
      setStreams(response.data.data || []);
    } catch (error) {
      console.error('Failed to fetch streams:', error);
      toast.error('Failed to load streams');
    } finally {
      setLoading(false);
    }
  };

  const handleStreamAction = async (streamId: string, action: 'start' | 'stop' | 'restart') => {
    setActionLoading(streamId);
    try {
      await api.post(`/streams/${streamId}/control`, { action });
      await fetchStreams(); // Refresh the list
      toast.success(`Stream ${action}ed successfully`);
    } catch (error: any) {
      console.error(`Failed to ${action} stream:`, error);
      toast.error(error.response?.data?.message || `Failed to ${action} stream`);
    } finally {
      setActionLoading(null);
    }
  };

  const handleDeleteStream = async (streamId: string) => {
    if (!confirm('Are you sure you want to delete this stream? This action cannot be undone.')) {
      return;
    }

    setActionLoading(streamId);
    try {
      await api.delete(`/streams/${streamId}`);
      setStreams(streams.filter(stream => stream.id !== streamId));
      toast.success('Stream deleted successfully');
    } catch (error) {
      console.error('Failed to delete stream:', error);
      toast.error('Failed to delete stream');
    } finally {
      setActionLoading(null);
    }
  };

  const handleViewLogs = (streamId: string) => {
    setSelectedStreamId(streamId);
    setLogsModalOpen(true);
  };

  const handleCloseLogsModal = () => {
    setLogsModalOpen(false);
    setSelectedStreamId(null);
  };

  const getActionButton = (stream: Stream) => {
    const isLoading = actionLoading === stream.id;
    
    switch (stream.status) {
      case 'inactive':
        return (
          <button
            onClick={() => handleStreamAction(stream.id, 'start')}
            disabled={isLoading}
            className="inline-flex items-center px-3 py-2 border border-transparent text-sm leading-4 font-medium rounded-md text-white bg-green-600 hover:bg-green-700 disabled:opacity-50"
          >
            {isLoading ? <LoadingSpinner size="sm" className="mr-2" /> : <Play className="-ml-1 mr-2 h-4 w-4" />}
            Start
          </button>
        );
      case 'active':
      case 'starting':
        return (
          <div className="flex space-x-2">
            <button
              onClick={() => handleStreamAction(stream.id, 'stop')}
              disabled={isLoading}
              className="inline-flex items-center px-3 py-2 border border-transparent text-sm leading-4 font-medium rounded-md text-white bg-red-600 hover:bg-red-700 disabled:opacity-50"
            >
              {isLoading ? <LoadingSpinner size="sm" className="mr-2" /> : <Square className="-ml-1 mr-2 h-4 w-4" />}
              Stop
            </button>
            <button
              onClick={() => handleStreamAction(stream.id, 'restart')}
              disabled={isLoading}
              className="inline-flex items-center px-3 py-2 border border-gray-300 text-sm leading-4 font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50 disabled:opacity-50"
            >
              {isLoading ? <LoadingSpinner size="sm" className="mr-2" /> : <RotateCcw className="-ml-1 mr-2 h-4 w-4" />}
              Restart
            </button>
          </div>
        );
      case 'error':
        return (
          <button
            onClick={() => handleStreamAction(stream.id, 'start')}
            disabled={isLoading}
            className="inline-flex items-center px-3 py-2 border border-transparent text-sm leading-4 font-medium rounded-md text-white bg-yellow-600 hover:bg-yellow-700 disabled:opacity-50"
          >
            {isLoading ? <LoadingSpinner size="sm" className="mr-2" /> : <RotateCcw className="-ml-1 mr-2 h-4 w-4" />}
            Retry
          </button>
        );
      default:
        return null;
    }
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center py-12">
        <LoadingSpinner size="lg" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Page Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Streams</h1>
          <p className="mt-1 text-sm text-gray-500">
            Manage your live streams and broadcast to YouTube.
          </p>
        </div>
        <Link
          href="/dashboard/streams/new"
          className="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700"
        >
          <Plus className="-ml-1 mr-2 h-5 w-5" />
          Create Stream
        </Link>
      </div>

      {/* Streams List */}
      {streams.length === 0 ? (
        <div className="text-center py-12">
          <Radio className="mx-auto h-12 w-12 text-gray-400" />
          <h3 className="mt-2 text-sm font-medium text-gray-900">No streams</h3>
          <p className="mt-1 text-sm text-gray-500">
            Create your first stream to start broadcasting.
          </p>
          <div className="mt-6">
            <Link
              href="/dashboard/streams/new"
              className="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700"
            >
              <Plus className="-ml-1 mr-2 h-5 w-5" />
              Create Stream
            </Link>
          </div>
        </div>
      ) : (
        <div className="bg-white shadow overflow-hidden sm:rounded-md">
          <ul className="divide-y divide-gray-200">
            {streams.map((stream) => (
              <li key={stream.id}>
                <div className="px-4 py-4 sm:px-6">
                  <div className="flex items-center justify-between">
                    <div className="flex items-center">
                      <div className="flex-shrink-0">
                        <Radio className="h-10 w-10 text-gray-400" />
                      </div>
                      <div className="ml-4">
                        <div className="flex items-center">
                          <p className="text-sm font-medium text-gray-900 truncate">
                            {stream.title}
                          </p>
                          <span className={`ml-2 inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${getStatusColor(stream.status)}`}>
                            {getStatusLabel(stream.status)}
                          </span>
                        </div>
                        {stream.description && (
                          <p className="mt-1 text-sm text-gray-500 truncate">
                            {stream.description}
                          </p>
                        )}
                        <div className="mt-2 flex items-center text-sm text-gray-500">
                          <span>Created {formatDate(stream.created_at)}</span>
                          {stream.youtube_stream_key && (
                            <>
                              <span className="mx-2">•</span>
                              <span>YouTube Ready</span>
                            </>
                          )}
                        </div>
                      </div>
                    </div>
                    <div className="flex items-center space-x-2">
                      {stream.youtube_stream_url && (
                        <a
                          href={stream.youtube_stream_url}
                          target="_blank"
                          rel="noopener noreferrer"
                          className="inline-flex items-center p-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
                          title="View on YouTube"
                        >
                          <ExternalLink className="h-4 w-4" />
                        </a>
                      )}
                      <button
                        onClick={() => handleViewLogs(stream.id)}
                        className="inline-flex items-center p-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
                        title="View Logs"
                      >
                        <FileText className="h-4 w-4" />
                      </button>
                      <Link
                        href={`/dashboard/streams/${stream.id}/edit`}
                        className="inline-flex items-center p-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
                        title="Edit Stream"
                      >
                        <Settings className="h-4 w-4" />
                      </Link>
                      {getActionButton(stream)}
                      <button
                        onClick={() => handleDeleteStream(stream.id)}
                        disabled={actionLoading === stream.id}
                        className="inline-flex items-center p-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-red-700 bg-white hover:bg-red-50 disabled:opacity-50"
                        title="Delete Stream"
                      >
                        {actionLoading === stream.id ? (
                          <LoadingSpinner size="sm" />
                        ) : (
                          <Trash2 className="h-4 w-4" />
                        )}
                      </button>
                    </div>
                  </div>
                </div>
              </li>
            ))}
          </ul>
        </div>
      )}
      
      {/* Stream Logs Modal */}
      {selectedStreamId && (
        <StreamLogs
          streamId={selectedStreamId}
          isOpen={logsModalOpen}
          onClose={handleCloseLogsModal}
        />
      )}
    </div>
  );
}