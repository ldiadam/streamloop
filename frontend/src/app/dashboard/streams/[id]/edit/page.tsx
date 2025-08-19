'use client';

import { useEffect, useState } from 'react';
import { useRouter, useParams } from 'next/navigation';
import { Stream, UpdateStreamRequest } from '@/types';
import { api } from '@/lib/api';
import LoadingSpinner from '@/components/ui/LoadingSpinner';
import { ArrowLeft, Save } from 'lucide-react';
import Link from 'next/link';
import toast from 'react-hot-toast';

export default function EditStreamPage() {
  const router = useRouter();
  const params = useParams();
  const streamId = params.id as string;
  
  const [stream, setStream] = useState<Stream | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [formData, setFormData] = useState({
    title: '',
    description: '',
    youtube_stream_key: '',
    youtube_stream_url: '',
    loop_enabled: false,
  });

  useEffect(() => {
    if (streamId) {
      fetchStream();
    }
  }, [streamId]);

  const fetchStream = async () => {
    try {
      const response = await api.get(`/streams/${streamId}`);
      const streamData = response.data.data;
      setStream(streamData);
      setFormData({
        title: streamData.title || '',
        description: streamData.description || '',
        youtube_stream_key: streamData.youtube_stream_key || '',
        youtube_stream_url: streamData.youtube_stream_url || '',
        loop_enabled: streamData.loop_enabled || false,
      });
    } catch (error) {
      console.error('Failed to fetch stream:', error);
      toast.error('Failed to load stream');
      router.push('/dashboard/streams');
    } finally {
      setLoading(false);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);

    try {
      const updateData: UpdateStreamRequest = {
        youtube_stream_key: formData.youtube_stream_key || undefined,
        loop_enabled: formData.loop_enabled,
      };

      await api.put(`/streams/${streamId}`, updateData);
      toast.success('Stream updated successfully');
      router.push('/dashboard/streams');
    } catch (error: any) {
      console.error('Failed to update stream:', error);
      toast.error(error.response?.data?.message || 'Failed to update stream');
    } finally {
      setSaving(false);
    }
  };

  const handleInputChange = (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => {
    const { name, value, type } = e.target;
    setFormData(prev => ({
      ...prev,
      [name]: type === 'checkbox' ? (e.target as HTMLInputElement).checked : value,
    }));
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center py-12">
        <LoadingSpinner size="lg" />
      </div>
    );
  }

  if (!stream) {
    return (
      <div className="text-center py-12">
        <h3 className="text-lg font-medium text-gray-900">Stream not found</h3>
        <p className="mt-1 text-sm text-gray-500">The stream you're looking for doesn't exist.</p>
        <div className="mt-6">
          <Link
            href="/dashboard/streams"
            className="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700"
          >
            <ArrowLeft className="-ml-1 mr-2 h-5 w-5" />
            Back to Streams
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      {/* Page Header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center space-x-4">
          <Link
            href="/dashboard/streams"
            className="inline-flex items-center p-2 border border-gray-300 rounded-md shadow-sm text-sm font-medium text-gray-700 bg-white hover:bg-gray-50"
          >
            <ArrowLeft className="h-4 w-4" />
          </Link>
          <div>
            <h1 className="text-2xl font-bold text-gray-900">Edit Stream</h1>
            <p className="mt-1 text-sm text-gray-500">
              Update your stream settings and configuration.
            </p>
          </div>
        </div>
      </div>

      {/* Edit Form */}
      <div className="bg-white shadow rounded-lg">
        <form onSubmit={handleSubmit} className="space-y-6 p-6">
          {/* Stream Information */}
          <div>
            <h3 className="text-lg font-medium text-gray-900 mb-4">Stream Information</h3>
            <div className="grid grid-cols-1 gap-6">
              <div>
                <label htmlFor="title" className="block text-sm font-medium text-gray-700">
                  Title
                </label>
                <input
                  type="text"
                  id="title"
                  name="title"
                  value={formData.title}
                  onChange={handleInputChange}
                  className="input mt-1"
                  placeholder="Enter stream title"
                  disabled
                />
                <p className="mt-1 text-xs text-gray-500">Stream title cannot be changed after creation.</p>
              </div>

              <div>
                <label htmlFor="description" className="block text-sm font-medium text-gray-700">
                  Description
                </label>
                <textarea
                  id="description"
                  name="description"
                  rows={3}
                  value={formData.description}
                  onChange={handleInputChange}
                  className="input mt-1"
                  placeholder="Enter stream description"
                  disabled
                />
                <p className="mt-1 text-xs text-gray-500">Stream description cannot be changed after creation.</p>
              </div>
            </div>
          </div>

          {/* YouTube Configuration */}
          <div>
            <h3 className="text-lg font-medium text-gray-900 mb-4">YouTube Configuration</h3>
            <div className="grid grid-cols-1 gap-6">
              <div>
                <label htmlFor="youtube_stream_key" className="block text-sm font-medium text-gray-700">
                  YouTube Stream Key
                </label>
                <input
                  type="password"
                  id="youtube_stream_key"
                  name="youtube_stream_key"
                  value={formData.youtube_stream_key}
                  onChange={handleInputChange}
                  className="input mt-1"
                  placeholder="Enter your YouTube stream key"
                />
                <p className="mt-1 text-xs text-gray-500">
                  Get your stream key from YouTube Studio → Go live → Stream
                </p>
              </div>

              <div>
                <label htmlFor="youtube_stream_url" className="block text-sm font-medium text-gray-700">
                  YouTube Stream URL
                </label>
                <input
                  type="url"
                  id="youtube_stream_url"
                  name="youtube_stream_url"
                  value={formData.youtube_stream_url}
                  onChange={handleInputChange}
                  className="input mt-1"
                  placeholder="https://youtube.com/watch?v=..."
                  disabled
                />
                <p className="mt-1 text-xs text-gray-500">YouTube stream URL cannot be changed after creation.</p>
              </div>
            </div>
          </div>

          {/* Stream Settings */}
          <div>
            <h3 className="text-lg font-medium text-gray-900 mb-4">Stream Settings</h3>
            <div className="space-y-4">
              <div className="flex items-center">
                <input
                  type="checkbox"
                  id="loop_enabled"
                  name="loop_enabled"
                  checked={formData.loop_enabled}
                  onChange={handleInputChange}
                  className="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
                />
                <label htmlFor="loop_enabled" className="ml-2 block text-sm text-gray-900">
                  Enable looping
                </label>
              </div>
              <p className="text-xs text-gray-500 ml-6">
                When enabled, the video will automatically restart when it reaches the end.
              </p>
            </div>
          </div>

          {/* Form Actions */}
          <div className="flex items-center justify-end space-x-4 pt-6 border-t border-gray-200">
            <Link
              href="/dashboard/streams"
              className="inline-flex items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50"
            >
              Cancel
            </Link>
            <button
              type="submit"
              disabled={saving}
              className="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50"
            >
              {saving ? (
                <LoadingSpinner size="sm" className="mr-2" />
              ) : (
                <Save className="-ml-1 mr-2 h-5 w-5" />
              )}
              {saving ? 'Saving...' : 'Save Changes'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}