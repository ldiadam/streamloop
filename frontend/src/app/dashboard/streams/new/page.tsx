'use client';

import { useEffect, useState } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import { Video, CreateStreamRequest } from '@/types';
import { api } from '@/lib/api';
import LoadingSpinner from '@/components/ui/LoadingSpinner';
import { formatDuration } from '@/lib/utils';
import { Video as VideoIcon, Radio, ArrowLeft } from 'lucide-react';
import Link from 'next/link';
import toast from 'react-hot-toast';

export default function NewStreamPage() {
  const [videos, setVideos] = useState<Video[]>([]);
  const [loading, setLoading] = useState(true);
  const [creating, setCreating] = useState(false);
  const [formData, setFormData] = useState<CreateStreamRequest>({
    title: '',
    description: '',
    video_id: '',
    youtube_stream_key: '',
    youtube_stream_url: '',
    loop_enabled: true,
    auto_start: false
  });
  
  const router = useRouter();
  const searchParams = useSearchParams();
  const preselectedVideoId = searchParams.get('videoId');

  useEffect(() => {
    fetchVideos();
  }, []);

  useEffect(() => {
    if (preselectedVideoId && videos.length > 0) {
      const selectedVideo = videos.find(v => v.id === preselectedVideoId);
      if (selectedVideo) {
        setFormData(prev => ({
          ...prev,
          video_id: selectedVideo.id,
          title: `Stream: ${selectedVideo.filename.replace(/\.[^/.]+$/, '')}`
        }));
      }
    }
  }, [preselectedVideoId, videos]);

  const fetchVideos = async () => {
    try {
      const response = await api.get('/videos');
      setVideos(response.data.data || []);
    } catch (error) {
      console.error('Failed to fetch videos:', error);
      toast.error('Failed to load videos');
    } finally {
      setLoading(false);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!formData.video_id) {
      toast.error('Please select a video');
      return;
    }
    
    if (!formData.title.trim()) {
      toast.error('Please enter a title');
      return;
    }

    setCreating(true);
    try {
      const response = await api.post('/streams', formData);
      toast.success('Stream created successfully');
      router.push('/dashboard/streams');
    } catch (error: any) {
      console.error('Failed to create stream:', error);
      toast.error(error.response?.data?.message || 'Failed to create stream');
    } finally {
      setCreating(false);
    }
  };

  const handleInputChange = (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>) => {
    const { name, value, type } = e.target;
    setFormData(prev => ({
      ...prev,
      [name]: type === 'checkbox' ? (e.target as HTMLInputElement).checked : value
    }));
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
      <div className="flex items-center space-x-4">
        <Link
          href="/dashboard/streams"
          className="inline-flex items-center text-sm font-medium text-gray-500 hover:text-gray-700"
        >
          <ArrowLeft className="mr-2 h-4 w-4" />
          Back to Streams
        </Link>
      </div>
      
      <div>
        <h1 className="text-2xl font-bold text-gray-900">Create New Stream</h1>
        <p className="mt-1 text-sm text-gray-500">
          Set up a new live stream from one of your uploaded videos.
        </p>
      </div>

      {/* Create Stream Form */}
      <div className="bg-white shadow rounded-lg">
        <form onSubmit={handleSubmit} className="space-y-6 p-6">
          {/* Video Selection */}
          <div>
            <label htmlFor="video_id" className="block text-sm font-medium text-gray-700">
              Select Video *
            </label>
            <select
              id="video_id"
              name="video_id"
              value={formData.video_id}
              onChange={handleInputChange}
              required
              className="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
            >
              <option value="">Choose a video...</option>
              {videos.map((video) => (
                <option key={video.id} value={video.id}>
                  {video.filename} ({formatDuration(video.duration)})
                </option>
              ))}
            </select>
            {videos.length === 0 && (
              <p className="mt-2 text-sm text-gray-500">
                No videos available. <Link href="/dashboard/upload" className="text-primary-600 hover:text-primary-500">Upload a video</Link> first.
              </p>
            )}
          </div>

          {/* Stream Title */}
          <div>
            <label htmlFor="title" className="block text-sm font-medium text-gray-700">
              Stream Title *
            </label>
            <input
              type="text"
              id="title"
              name="title"
              value={formData.title}
              onChange={handleInputChange}
              required
              className="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
              placeholder="Enter stream title"
            />
          </div>

          {/* Stream Description */}
          <div>
            <label htmlFor="description" className="block text-sm font-medium text-gray-700">
              Description
            </label>
            <textarea
              id="description"
              name="description"
              value={formData.description}
              onChange={handleInputChange}
              rows={3}
              className="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
              placeholder="Enter stream description (optional)"
            />
          </div>

          {/* YouTube Settings */}
          <div className="space-y-4">
            <h3 className="text-lg font-medium text-gray-900">YouTube Settings</h3>
            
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
                className="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                placeholder="Enter your YouTube stream key"
              />
              <p className="mt-2 text-sm text-gray-500">
                You can find your stream key in YouTube Studio under "Go live" → "Stream"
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
                className="mt-1 block w-full border-gray-300 rounded-md shadow-sm focus:ring-primary-500 focus:border-primary-500 sm:text-sm"
                placeholder="https://www.youtube.com/watch?v=..."
              />
              <p className="mt-2 text-sm text-gray-500">
                Optional: Link to your YouTube stream page
              </p>
            </div>
          </div>

          {/* Stream Options */}
          <div className="space-y-4">
            <h3 className="text-lg font-medium text-gray-900">Stream Options</h3>
            
            <div className="flex items-center">
              <input
                id="loop_enabled"
                name="loop_enabled"
                type="checkbox"
                checked={formData.loop_enabled}
                onChange={handleInputChange}
                className="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <label htmlFor="loop_enabled" className="ml-2 block text-sm text-gray-900">
                Enable looping (video will repeat continuously)
              </label>
            </div>

            <div className="flex items-center">
              <input
                id="auto_start"
                name="auto_start"
                type="checkbox"
                checked={formData.auto_start}
                onChange={handleInputChange}
                className="h-4 w-4 text-primary-600 focus:ring-primary-500 border-gray-300 rounded"
              />
              <label htmlFor="auto_start" className="ml-2 block text-sm text-gray-900">
                Auto-start stream after creation
              </label>
            </div>
          </div>

          {/* Submit Button */}
          <div className="flex justify-end space-x-3">
            <Link
              href="/dashboard/streams"
              className="inline-flex items-center px-4 py-2 border border-gray-300 shadow-sm text-sm font-medium rounded-md text-gray-700 bg-white hover:bg-gray-50"
            >
              Cancel
            </Link>
            <button
              type="submit"
              disabled={creating || !formData.video_id || !formData.title.trim()}
              className="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md shadow-sm text-white bg-primary-600 hover:bg-primary-700 disabled:opacity-50 disabled:cursor-not-allowed"
            >
              {creating ? (
                <>
                  <LoadingSpinner size="sm" className="mr-2" />
                  Creating...
                </>
              ) : (
                <>
                  <Radio className="-ml-1 mr-2 h-5 w-5" />
                  Create Stream
                </>
              )}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}