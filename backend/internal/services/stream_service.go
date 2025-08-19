package services

import (
	"bufio"
	"database/sql"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"time"

	"streamloop-backend/internal/config"
	"streamloop-backend/internal/models"

	"github.com/google/uuid"
)

type StreamService struct {
	db            *sql.DB
	cfg           *config.Config
	activeStreams map[string]*StreamProcess
	streamsMutex  sync.RWMutex
}

type StreamProcess struct {
	ID      string
	Cmd     *exec.Cmd
	Cancel  chan bool
	Done    chan bool
	Status  string
	LogChan chan models.StreamLog
	Clients map[string]chan models.StreamLog
	Mutex   sync.RWMutex
}

func NewStreamService(cfg *config.Config) *StreamService {
	return &StreamService{
		cfg:           cfg,
		activeStreams: make(map[string]*StreamProcess),
	}
}

func (ss *StreamService) SetDB(db *sql.DB) {
	ss.db = db
}

func (ss *StreamService) CreateStream(userID int, videoID, youtubeStreamKey string, loopEnabled bool) (*models.Stream, error) {
	stream := &models.Stream{
		ID:          uuid.New().String(),
		VideoID:     videoID,
		UserID:      userID,
		Status:      "inactive",
		LoopEnabled: loopEnabled,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if youtubeStreamKey != "" {
		stream.YouTubeStreamKey = &youtubeStreamKey
	}

	query := `
		INSERT INTO streams (id, video_id, user_id, youtube_stream_key, status, loop_enabled, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err := ss.db.Exec(query, stream.ID, stream.VideoID, stream.UserID,
		stream.YouTubeStreamKey, stream.Status, stream.LoopEnabled,
		stream.CreatedAt, stream.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return stream, nil
}

func (ss *StreamService) GetStreamsByUserID(userID int) ([]*models.Stream, error) {
	query := `
		SELECT id, video_id, user_id, youtube_stream_key, status, loop_enabled,
		       started_at, stopped_at, created_at, updated_at
		FROM streams
		WHERE user_id = ?
		ORDER BY created_at DESC
	`

	rows, err := ss.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var streams []*models.Stream
	for rows.Next() {
		stream := &models.Stream{}
		err := rows.Scan(&stream.ID, &stream.VideoID, &stream.UserID,
			&stream.YouTubeStreamKey, &stream.Status, &stream.LoopEnabled,
			&stream.StartedAt, &stream.StoppedAt, &stream.CreatedAt, &stream.UpdatedAt)
		if err != nil {
			return nil, err
		}
		streams = append(streams, stream)
	}

	return streams, nil
}

func (ss *StreamService) GetStreamByID(streamID string, userID int) (*models.Stream, error) {
	query := `
		SELECT id, video_id, user_id, youtube_stream_key, status, loop_enabled,
		       started_at, stopped_at, created_at, updated_at
		FROM streams
		WHERE id = ? AND user_id = ?
	`

	stream := &models.Stream{}
	err := ss.db.QueryRow(query, streamID, userID).Scan(
		&stream.ID, &stream.VideoID, &stream.UserID,
		&stream.YouTubeStreamKey, &stream.Status, &stream.LoopEnabled,
		&stream.StartedAt, &stream.StoppedAt, &stream.CreatedAt, &stream.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return stream, nil
}

func (ss *StreamService) StartStream(streamID string, userID int) error {
	stream, err := ss.GetStreamByID(streamID, userID)
	if err != nil {
		return err
	}

	if stream.YouTubeStreamKey == nil || *stream.YouTubeStreamKey == "" {
		return fmt.Errorf("YouTube stream key is required")
	}

	// Get video file path
	videoQuery := `SELECT file_path FROM videos WHERE id = ?`
	var videoPath string
	err = ss.db.QueryRow(videoQuery, stream.VideoID).Scan(&videoPath)
	if err != nil {
		return fmt.Errorf("video not found: %v", err)
	}

	// Check if stream is already active
	ss.streamsMutex.RLock()
	if _, exists := ss.activeStreams[streamID]; exists {
		ss.streamsMutex.RUnlock()
		return fmt.Errorf("stream is already active")
	}
	ss.streamsMutex.RUnlock()

	// Build FFmpeg command for YouTube streaming
	args := []string{
		"-re", // Read input at native frame rate
	}

	// Add loop option if enabled
	if stream.LoopEnabled {
		args = append(args, "-stream_loop", "-1")
	}

	args = append(args,
		"-re",
		"-stream_loop", "-1",
		"-i", videoPath,
		//"-vf", "scale=720:1280:force_original_aspect_ratio=decrease,pad=720:1280:(ow-iw)/2:(oh-ih)/2,fps=30",
		"-c:v", "libx264",
		"-pix_fmt", "yuv420p",
		"-preset", "veryfast",
		"-b:v", "2000k",
		"-maxrate", "2200k",
		"-bufsize", "4400k",
		"-profile:v", "high",
		"-r", "30",
		"-g", "60",
		"-sc_threshold", "0",
		"-c:a", "aac",
		"-b:a", "128k",
		"-ar", "44100",
		"-f", "flv",
		fmt.Sprintf("rtmp://a.rtmp.youtube.com/live2/%s", *stream.YouTubeStreamKey),
	)

	cmd := exec.Command(ss.cfg.FFmpegPath, args...)
	cancelChan := make(chan bool)
	doneChan := make(chan bool)
	logChan := make(chan models.StreamLog, 100)

	// Create pipes for capturing FFmpeg output
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("failed to create stdout pipe: %v", err)
	}
	stderrPipe, err := cmd.StderrPipe()
	if err != nil {
		return fmt.Errorf("failed to create stderr pipe: %v", err)
	}

	// Create stream process
	streamProcess := &StreamProcess{
		ID:      streamID,
		Cmd:     cmd,
		Cancel:  cancelChan,
		Done:    doneChan,
		Status:  "starting",
		LogChan: logChan,
		Clients: make(map[string]chan models.StreamLog),
	}

	// Add to active streams
	ss.streamsMutex.Lock()
	ss.activeStreams[streamID] = streamProcess
	ss.streamsMutex.Unlock()

	// Try to start FFmpeg process first
	if err := cmd.Start(); err != nil {
		ss.streamsMutex.Lock()
		delete(ss.activeStreams, streamID)
		ss.streamsMutex.Unlock()
		return fmt.Errorf("failed to start FFmpeg process: %v", err)
	}

	// Start goroutines to read FFmpeg output
	go ss.readFFmpegOutput(streamProcess, stdoutPipe, "info")
	go ss.readFFmpegOutput(streamProcess, stderrPipe, "error")
	go ss.broadcastLogs(streamProcess)

	// Update status to active after successful start
	startTime := time.Now()
	ss.updateStreamStatus(streamID, "active", &startTime, nil)
	streamProcess.Status = "active"

	// Continue monitoring the stream in a goroutine
	go func() {
		defer func() {
			// Signal that stream is done to stop readFFmpegOutput goroutines
			close(streamProcess.Done)
			// Wait a moment for goroutines to finish
			time.Sleep(100 * time.Millisecond)
			// Close log channel to stop broadcasting
			close(streamProcess.LogChan)
			// Close all client channels
			streamProcess.Mutex.Lock()
			for _, clientChan := range streamProcess.Clients {
				close(clientChan)
			}
			streamProcess.Mutex.Unlock()
			// Remove from active streams
			ss.streamsMutex.Lock()
			delete(ss.activeStreams, streamID)
			ss.streamsMutex.Unlock()
			ss.updateStreamStatus(streamID, "inactive", nil, timePtr(time.Now()))
		}()

		// Wait for process to complete or be cancelled
		done := make(chan error, 1)
		go func() {
			done <- cmd.Wait()
		}()

		select {
		case <-cancelChan:
			if cmd.Process != nil {
				cmd.Process.Kill()
			}
			ss.logStreamInfo(streamID, "Stream stopped by user")
		case err := <-done:
			if err != nil {
				ss.logStreamError(streamID, fmt.Sprintf("Stream ended with error: %v", err))
				ss.updateStreamStatus(streamID, "error", nil, nil)
			} else {
				ss.logStreamInfo(streamID, "Stream completed successfully")
			}
		}
	}()

	return nil
}

func (ss *StreamService) StopStream(streamID string, userID int) error {
	ss.streamsMutex.RLock()
	streamProcess, exists := ss.activeStreams[streamID]
	ss.streamsMutex.RUnlock()

	if !exists {
		return fmt.Errorf("stream is not active")
	}

	// Send cancel signal
	select {
	case streamProcess.Cancel <- true:
	default:
	}

	return nil
}

func (ss *StreamService) GetStreamStatus(streamID string, userID int) (string, error) {
	ss.streamsMutex.RLock()
	streamProcess, exists := ss.activeStreams[streamID]
	ss.streamsMutex.RUnlock()

	if exists {
		return streamProcess.Status, nil
	}

	// Get status from database
	stream, err := ss.GetStreamByID(streamID, userID)
	if err != nil {
		return "", err
	}

	return stream.Status, nil
}

func (ss *StreamService) updateStreamStatus(streamID, status string, startedAt, stoppedAt *time.Time) error {
	query := `UPDATE streams SET status = ?, started_at = ?, stopped_at = ?, updated_at = ? WHERE id = ?`
	_, err := ss.db.Exec(query, status, startedAt, stoppedAt, time.Now(), streamID)
	return err
}

func (ss *StreamService) logStreamInfo(streamID, message string) {
	ss.logStream(streamID, "info", message)
}

func (ss *StreamService) logStreamError(streamID, message string) {
	ss.logStream(streamID, "error", message)
}

func (ss *StreamService) logStream(streamID, level, message string) {
	query := `INSERT INTO stream_logs (stream_id, level, message, created_at) VALUES (?, ?, ?, ?)`
	ss.db.Exec(query, streamID, level, message, time.Now())
}

func (ss *StreamService) DeleteStream(streamID string, userID int) error {
	// First, stop the stream if it's active
	ss.StopStream(streamID, userID)

	// Delete from database
	query := `DELETE FROM streams WHERE id = ? AND user_id = ?`
	result, err := ss.db.Exec(query, streamID, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("stream not found or not owned by user")
	}

	return nil
}

func (ss *StreamService) UpdateStream(streamID string, userID int, req models.UpdateStreamRequest) (*models.Stream, error) {
	// Get existing stream
	stream, err := ss.GetStreamByID(streamID, userID)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if req.YouTubeStreamKey != nil {
		stream.YouTubeStreamKey = req.YouTubeStreamKey
	}
	if req.LoopEnabled != nil {
		stream.LoopEnabled = *req.LoopEnabled
	}
	stream.UpdatedAt = time.Now()

	// Update in database
	query := `UPDATE streams SET youtube_stream_key = ?, loop_enabled = ?, updated_at = ? WHERE id = ? AND user_id = ?`
	_, err = ss.db.Exec(query, stream.YouTubeStreamKey, stream.LoopEnabled, stream.UpdatedAt, streamID, userID)
	if err != nil {
		return nil, err
	}

	return stream, nil
}

func (ss *StreamService) readFFmpegOutput(streamProcess *StreamProcess, pipe io.ReadCloser, level string) {
	defer pipe.Close()
	scanner := bufio.NewScanner(pipe)

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}

		log := models.StreamLog{
			StreamID:  streamProcess.ID,
			Level:     level,
			Message:   line,
			CreatedAt: time.Now(),
		}

		// Store in database
		ss.logStream(streamProcess.ID, level, line)

		// Send to log channel for broadcasting (with panic protection)
		select {
		case streamProcess.LogChan <- log:
		default:
			// Channel is full, skip this log
		case <-streamProcess.Cancel:
			// Stream is being cancelled, stop reading
			return
		case <-streamProcess.Done:
			// Stream is done, stop reading
			return
		}
	}
}

func (ss *StreamService) broadcastLogs(streamProcess *StreamProcess) {
	for log := range streamProcess.LogChan {
		streamProcess.Mutex.RLock()
		for _, clientChan := range streamProcess.Clients {
			select {
			case clientChan <- log:
			default:
				// Client channel is full, skip
			}
		}
		streamProcess.Mutex.RUnlock()
	}
}

func (ss *StreamService) SubscribeToLogs(streamID, clientID string) (chan models.StreamLog, error) {
	ss.streamsMutex.RLock()
	streamProcess, exists := ss.activeStreams[streamID]
	ss.streamsMutex.RUnlock()

	if exists {
		// Stream is active, subscribe to live logs
		clientChan := make(chan models.StreamLog, 50)
		streamProcess.Mutex.Lock()
		streamProcess.Clients[clientID] = clientChan
		streamProcess.Mutex.Unlock()
		return clientChan, nil
	}

	// Stream is not active, create a channel for historical logs only
	clientChan := make(chan models.StreamLog, 50)
	return clientChan, nil
}

func (ss *StreamService) UnsubscribeFromLogs(streamID, clientID string) {
	ss.streamsMutex.RLock()
	streamProcess, exists := ss.activeStreams[streamID]
	ss.streamsMutex.RUnlock()

	if !exists {
		// Stream is not active, nothing to unsubscribe from
		return
	}

	streamProcess.Mutex.Lock()
	if clientChan, exists := streamProcess.Clients[clientID]; exists {
		close(clientChan)
		delete(streamProcess.Clients, clientID)
	}
	streamProcess.Mutex.Unlock()
}

func (ss *StreamService) GetStreamLogs(streamID string, userID int, limit int) ([]*models.StreamLog, error) {
	// Verify user owns the stream
	_, err := ss.GetStreamByID(streamID, userID)
	if err != nil {
		return nil, err
	}

	query := `SELECT id, stream_id, level, message, created_at FROM stream_logs WHERE stream_id = ? ORDER BY created_at DESC LIMIT ?`
	rows, err := ss.db.Query(query, streamID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*models.StreamLog
	for rows.Next() {
		log := &models.StreamLog{}
		err := rows.Scan(&log.ID, &log.StreamID, &log.Level, &log.Message, &log.CreatedAt)
		if err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}

	return logs, nil
}

func timePtr(t time.Time) *time.Time {
	return &t
}
