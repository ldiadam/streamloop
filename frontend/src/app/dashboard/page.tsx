'use client';

import { useEffect, useState } from 'react';
import { Video, Stream } from '@/types';
import { api } from '@/lib/api';
import LoadingSpinner from '@/components/ui/LoadingSpinner';
import { formatDate, formatDuration, getStatusColor } from '@/lib/utils';
import { Video as VideoIcon, Radio, Upload, Play, Clock, Calendar, CreditCard, Crown } from 'lucide-react';
import Link from 'next/link';

interface DashboardStats {
  totalVideos: number;
  totalStreams: number;
  activeStreams: number;
  totalDuration: number;
}

interface UserSubscription {
  id: number;
  user_id: number;
  plan_id: number;
  plan_name: string;
  status: string;
  start_date: string;
  end_date: string;
  created_at: string;
}

export default function DashboardPage() {
  const [stats, setStats] = useState<DashboardStats | null>(null);
  const [recentVideos, setRecentVideos] = useState<Video[]>([]);
  const [recentStreams, setRecentStreams] = useState<Stream[]>([]);
  const [subscription, setSubscription] = useState<UserSubscription | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const fetchDashboardData = async () => {
      try {
        const [videosResponse, streamsResponse] = await Promise.all([
          api.get('/videos'),
          api.get('/streams')
        ]);

        const videos: Video[] = videosResponse.data.data || [];
        const streams: Stream[] = streamsResponse.data.data || [];

        // Calculate stats
        const totalDuration = videos.reduce((sum, video) => sum + (video.duration || 0), 0);
        const activeStreams = streams.filter(stream => stream.status === 'active').length;

        setStats({
          totalVideos: videos.length,
          totalStreams: streams.length,
          activeStreams,
          totalDuration
        });

        // Get recent items (last 5)
        setRecentVideos(videos.slice(0, 5));
        setRecentStreams(streams.slice(0, 5));

        // Fetch subscription data
        try {
          const subscriptionResponse = await api.get('/subscriptions/current');
          setSubscription(subscriptionResponse.data);
        } catch (error: any) {
          // User might not have a subscription, which is fine
          if (error.response?.status !== 404) {
            console.error('Error fetching subscription:', error);
          }
        }
      } catch (error) {
        console.error('Failed to fetch dashboard data:', error);
      } finally {
        setLoading(false);
      }
    };

    fetchDashboardData();
  }, []);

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
      <div>
        <h1 className="text-2xl font-bold text-gray-900">Dashboard</h1>
        <p className="mt-1 text-sm text-gray-500">
          Welcome back! Here's an overview of your video streaming activity.
        </p>
      </div>

      {/* Subscription Status */}
      {subscription && (
        <div className="bg-gradient-to-r from-blue-500 to-purple-600 rounded-lg shadow-lg">
          <div className="p-6 text-white">
            <div className="flex items-center justify-between">
              <div className="flex items-center space-x-3">
                <Crown className="h-8 w-8 text-yellow-300" />
                <div>
                  <h3 className="text-lg font-semibold">{subscription.plan_name}</h3>
                  <p className="text-blue-100">Active until {new Date(subscription.end_date).toLocaleDateString()}</p>
                </div>
              </div>
              <Link
                href="/dashboard/subscriptions"
                className="bg-white/20 hover:bg-white/30 text-white px-4 py-2 rounded-lg text-sm font-medium transition-colors"
              >
                Manage
              </Link>
            </div>
          </div>
        </div>
      )}

      {!subscription && (
        <div className="bg-gray-50 border-2 border-dashed border-gray-300 rounded-lg">
          <div className="p-6 text-center">
            <CreditCard className="mx-auto h-8 w-8 text-gray-400 mb-3" />
            <h3 className="text-lg font-medium text-gray-900 mb-2">No Active Subscription</h3>
            <p className="text-gray-500 mb-4">Upgrade to unlock premium features and enhanced streaming capabilities.</p>
            <Link
              href="/dashboard/subscriptions"
              className="inline-flex items-center px-4 py-2 border border-transparent text-sm font-medium rounded-md text-white bg-blue-600 hover:bg-blue-700"
            >
              View Plans
            </Link>
          </div>
        </div>
      )}

      {/* Stats Cards */}
      <div className="grid grid-cols-1 gap-5 sm:grid-cols-2 lg:grid-cols-4">
        <div className="bg-white overflow-hidden shadow rounded-lg">
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <VideoIcon className="h-6 w-6 text-gray-400" />
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">Total Videos</dt>
                  <dd className="text-lg font-medium text-gray-900">{stats?.totalVideos || 0}</dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <div className="bg-white overflow-hidden shadow rounded-lg">
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <Radio className="h-6 w-6 text-gray-400" />
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">Total Streams</dt>
                  <dd className="text-lg font-medium text-gray-900">{stats?.totalStreams || 0}</dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <div className="bg-white overflow-hidden shadow rounded-lg">
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <Play className="h-6 w-6 text-green-400" />
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">Active Streams</dt>
                  <dd className="text-lg font-medium text-gray-900">{stats?.activeStreams || 0}</dd>
                </dl>
              </div>
            </div>
          </div>
        </div>

        <div className="bg-white overflow-hidden shadow rounded-lg">
          <div className="p-5">
            <div className="flex items-center">
              <div className="flex-shrink-0">
                <Clock className="h-6 w-6 text-gray-400" />
              </div>
              <div className="ml-5 w-0 flex-1">
                <dl>
                  <dt className="text-sm font-medium text-gray-500 truncate">Total Duration</dt>
                  <dd className="text-lg font-medium text-gray-900">
                    {formatDuration(stats?.totalDuration || 0)}
                  </dd>
                </dl>
              </div>
            </div>
          </div>
        </div>
      </div>

      {/* Recent Activity */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-2">
        {/* Recent Videos */}
        <div className="bg-white shadow rounded-lg">
          <div className="px-4 py-5 sm:p-6">
            <div className="flex items-center justify-between mb-4">
              <h3 className="text-lg leading-6 font-medium text-gray-900">Recent Videos</h3>
              <Link
                href="/dashboard/videos"
                className="text-sm font-medium text-primary-600 hover:text-primary-500"
              >
                View all
              </Link>
            </div>
            {recentVideos.length === 0 ? (
              <div className="text-center py-6">
                <VideoIcon className="mx-auto h-12 w-12 text-gray-400" />
                <h3 className="mt-2 text-sm font-medium text-gray-900">No videos</h3>
                <p className="mt-1 text-sm text-gray-500">Get started by uploading a video.</p>
                <div className="mt-6">
                  <Link
                    href="/dashboard/upload"
                    className="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700"
                  >
                    <Upload className="-ml-1 mr-2 h-5 w-5" />
                    Upload Video
                  </Link>
                </div>
              </div>
            ) : (
              <div className="space-y-3">
                {recentVideos.map((video) => (
                  <div key={video.id} className="flex items-center space-x-3">
                    <div className="flex-shrink-0">
                      <VideoIcon className="h-5 w-5 text-gray-400" />
                    </div>
                    <div className="flex-1 min-w-0">
                      <p className="text-sm font-medium text-gray-900 truncate">{video.filename}</p>
                      <p className="text-sm text-gray-500">
                        {formatDuration(video.duration || 0)} • {formatDate(video.created_at)}
                      </p>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>

        {/* Recent Streams */}
        <div className="bg-white shadow rounded-lg">
          <div className="px-4 py-5 sm:p-6">
            <div className="flex items-center justify-between mb-4">
              <h3 className="text-lg leading-6 font-medium text-gray-900">Recent Streams</h3>
              <Link
                href="/dashboard/streams"
                className="text-sm font-medium text-primary-600 hover:text-primary-500"
              >
                View all
              </Link>
            </div>
            {recentStreams.length === 0 ? (
              <div className="text-center py-6">
                <Radio className="mx-auto h-12 w-12 text-gray-400" />
                <h3 className="mt-2 text-sm font-medium text-gray-900">No streams</h3>
                <p className="mt-1 text-sm text-gray-500">Create your first stream to get started.</p>
                <div className="mt-6">
                  <Link
                    href="/dashboard/streams"
                    className="inline-flex items-center px-4 py-2 border border-transparent shadow-sm text-sm font-medium rounded-md text-white bg-primary-600 hover:bg-primary-700"
                  >
                    <Radio className="-ml-1 mr-2 h-5 w-5" />
                    Create Stream
                  </Link>
                </div>
              </div>
            ) : (
              <div className="space-y-3">
                {recentStreams.map((stream) => (
                  <div key={stream.id} className="flex items-center space-x-3">
                    <div className="flex-shrink-0">
                      <Radio className="h-5 w-5 text-gray-400" />
                    </div>
                    <div className="flex-1 min-w-0">
                      <p className="text-sm font-medium text-gray-900 truncate">{stream.title}</p>
                      <div className="flex items-center space-x-2">
                        <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium ${getStatusColor(stream.status)}`}>
                          {stream.status}
                        </span>
                        <span className="text-sm text-gray-500">
                          {formatDate(stream.created_at)}
                        </span>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  );
}