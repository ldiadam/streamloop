'use client';

import { useState, useEffect, useRef } from 'react';
import { X, Download, Pause, Play } from 'lucide-react';
import { StreamLog } from '@/types';

interface StreamLogsProps {
  streamId: string;
  isOpen: boolean;
  onClose: () => void;
}

export default function StreamLogs({ streamId, isOpen, onClose }: StreamLogsProps) {
  const [logs, setLogs] = useState<StreamLog[]>([]);
  const [isConnected, setIsConnected] = useState(false);
  const [isPaused, setIsPaused] = useState(false);
  const [autoScroll, setAutoScroll] = useState(true);
  const logsContainerRef = useRef<HTMLDivElement>(null);
  const eventSourceRef = useRef<EventSource | null>(null);

  useEffect(() => {
    if (!isOpen || !streamId) return;

    // Fetch initial logs
    fetchInitialLogs();

    // Connect to SSE stream
    connectToLogStream();

    return () => {
      if (eventSourceRef.current) {
        eventSourceRef.current.close();
      }
    };
  }, [isOpen, streamId]);

  useEffect(() => {
    if (autoScroll && logsContainerRef.current) {
      logsContainerRef.current.scrollTop = logsContainerRef.current.scrollHeight;
    }
  }, [logs, autoScroll]);

  const fetchInitialLogs = async () => {
    try {
      const token = localStorage.getItem('token');
      const response = await fetch(`/api/v1/streams/${streamId}/logs?limit=100`, {
        headers: {
          'Authorization': `Bearer ${token}`,
        },
      });
      
      if (response.ok) {
        const data = await response.json();
        setLogs(data.data.reverse()); // Reverse to show oldest first
      }
    } catch (error) {
      console.error('Failed to fetch initial logs:', error);
    }
  };

  const connectToLogStream = () => {
    const token = localStorage.getItem('token');
    const eventSource = new EventSource(`/api/v1/streams/${streamId}/logs/stream?token=${token}`);
    
    eventSource.onopen = () => {
      setIsConnected(true);
    };

    eventSource.addEventListener('connected', (event) => {
      console.log('Connected to log stream:', event.data);
    });

    eventSource.addEventListener('log', (event) => {
      if (!isPaused) {
        const logData = JSON.parse(event.data);
        setLogs(prev => [...prev, logData]);
      }
    });

    eventSource.addEventListener('keepalive', () => {
      // Handle keepalive
    });

    eventSource.onerror = () => {
      setIsConnected(false);
    };

    eventSourceRef.current = eventSource;
  };

  const downloadLogs = () => {
    const logText = logs.map(log => 
      `[${log.created_at}] [${log.level.toUpperCase()}] ${log.message}`
    ).join('\n');
    
    const blob = new Blob([logText], { type: 'text/plain' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `stream-${streamId}-logs.txt`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
  };

  const getLogLevelColor = (level: string) => {
    switch (level.toLowerCase()) {
      case 'error':
        return 'text-red-400';
      case 'warning':
        return 'text-yellow-400';
      case 'info':
        return 'text-blue-400';
      default:
        return 'text-gray-300';
    }
  };

  const formatTimestamp = (timestamp: string) => {
    return new Date(timestamp).toLocaleTimeString();
  };

  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
      <div className="bg-white rounded-lg shadow-xl w-full max-w-4xl h-3/4 flex flex-col">
        {/* Header */}
        <div className="flex items-center justify-between p-4 border-b">
          <div className="flex items-center space-x-4">
            <h2 className="text-lg font-semibold">Stream Logs</h2>
            <div className="flex items-center space-x-2">
              <div className={`w-2 h-2 rounded-full ${
                isConnected ? 'bg-green-500' : 'bg-red-500'
              }`}></div>
              <span className="text-sm text-gray-600">
                {isConnected ? 'Connected' : 'Disconnected'}
              </span>
            </div>
          </div>
          
          <div className="flex items-center space-x-2">
            <button
              onClick={() => setIsPaused(!isPaused)}
              className="p-2 text-gray-600 hover:text-gray-800 rounded"
              title={isPaused ? 'Resume' : 'Pause'}
            >
              {isPaused ? <Play className="w-4 h-4" /> : <Pause className="w-4 h-4" />}
            </button>
            
            <button
              onClick={downloadLogs}
              className="p-2 text-gray-600 hover:text-gray-800 rounded"
              title="Download Logs"
            >
              <Download className="w-4 h-4" />
            </button>
            
            <button
              onClick={onClose}
              className="p-2 text-gray-600 hover:text-gray-800 rounded"
            >
              <X className="w-4 h-4" />
            </button>
          </div>
        </div>

        {/* Controls */}
        <div className="px-4 py-2 border-b bg-gray-50">
          <label className="flex items-center space-x-2">
            <input
              type="checkbox"
              checked={autoScroll}
              onChange={(e) => setAutoScroll(e.target.checked)}
              className="rounded"
            />
            <span className="text-sm text-gray-600">Auto-scroll to bottom</span>
          </label>
        </div>

        {/* Logs Container */}
        <div 
          ref={logsContainerRef}
          className="flex-1 overflow-y-auto p-4 bg-gray-900 text-white font-mono text-sm"
        >
          {logs.length === 0 ? (
            <div className="text-gray-400 text-center py-8">
              No logs available
            </div>
          ) : (
            logs.map((log, index) => (
              <div key={index} className="mb-1 flex">
                <span className="text-gray-500 mr-2">
                  [{formatTimestamp(log.created_at)}]
                </span>
                <span className={`mr-2 font-semibold ${getLogLevelColor(log.level)}`}>
                  [{log.level.toUpperCase()}]
                </span>
                <span className="flex-1">{log.message}</span>
              </div>
            ))
          )}
        </div>

        {/* Footer */}
        <div className="px-4 py-2 border-t bg-gray-50 text-sm text-gray-600">
          {logs.length} log entries • Stream ID: {streamId}
        </div>
      </div>
    </div>
  );
}