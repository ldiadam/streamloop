# StreamLoop - Video Processing SaaS Platform

A robust and scalable Software-as-a-Service platform for video file processing, looping, and live streaming to YouTube.

## Architecture

### Backend (Go)
- Video file processing with FFmpeg
- Live streaming to YouTube
- RESTful API endpoints
- SQLite database for data persistence
- File upload and management

### Frontend (Next.js)
- Intuitive user interface
- Video upload and management
- Real-time streaming controls
- Dashboard for monitoring

## Features

- **Video Processing**: Upload, process, and loop video files
- **Live Streaming**: Stream processed videos to YouTube
- **User Management**: Authentication and authorization
- **Dashboard**: Real-time monitoring and controls
- **Scalable Architecture**: Designed for growth and performance

## Tech Stack

- **Backend**: Go, Gin framework, FFmpeg, SQLite
- **Frontend**: Next.js, React, TypeScript, Tailwind CSS
- **Database**: SQLite (lightweight and embeddable)
- **Streaming**: FFmpeg for video processing and YouTube streaming

## Getting Started

### Prerequisites
- Go 1.21+
- Node.js 18+
- FFmpeg

### Installation

1. Clone the repository
2. Install backend dependencies: `cd backend && go mod tidy`
3. Install frontend dependencies: `cd frontend && npm install`
4. Configure environment variables
5. Run the application

## Project Structure

```
stremloop/
├── backend/          # Go backend application
├── frontend/         # Next.js frontend application
├── docs/            # Documentation
└── README.md        # This file
```

## License

MIT License