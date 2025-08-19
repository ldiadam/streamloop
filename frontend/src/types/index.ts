export interface User {
  id: number;
  username: string;
  email: string;
  created_at: string;
  updated_at: string;
}

export interface Video {
  id: string;
  user_id: number;
  filename: string;
  original_name: string;
  file_path: string;
  file_size: number;
  duration?: number;
  status: 'uploaded' | 'processing' | 'processed' | 'failed';
  created_at: string;
  updated_at: string;
}

export interface Stream {
  id: string;
  video_id: string;
  user_id: number;
  youtube_stream_key?: string;
  status: 'inactive' | 'starting' | 'active' | 'stopping' | 'failed';
  loop_enabled: boolean;
  started_at?: string;
  stopped_at?: string;
  created_at: string;
  updated_at: string;
}

export interface StreamLog {
  id: string;
  stream_id: string;
  level: string;
  message: string;
  created_at: string;
}

export interface APIResponse<T = any> {
  success: boolean;
  message?: string;
  data?: T;
  error?: string;
}

export interface AuthResponse {
  token: string;
  user: User;
}

export interface LoginRequest {
  username: string;
  password: string;
}

export interface RegisterRequest {
  username: string;
  email: string;
  password: string;
}

export interface CreateStreamRequest {
  video_id: string;
  youtube_stream_key?: string;
  loop_enabled: boolean;
}

export interface UpdateStreamRequest {
  youtube_stream_key?: string;
  loop_enabled?: boolean;
}

export interface StreamControlRequest {
  action: 'start' | 'stop' | 'restart';
}

export interface UploadProgress {
  loaded: number;
  total: number;
  percentage: number;
}