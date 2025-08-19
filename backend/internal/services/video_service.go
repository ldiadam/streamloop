package services

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"streamloop-backend/internal/config"
	"streamloop-backend/internal/models"

	"github.com/google/uuid"
)

type VideoService struct {
	db  *sql.DB
	cfg *config.Config
}

func NewVideoService(db *sql.DB, cfg *config.Config) *VideoService {
	return &VideoService{
		db:  db,
		cfg: cfg,
	}
}

func (vs *VideoService) GetDB() *sql.DB {
	return vs.db
}

func (vs *VideoService) CreateVideo(userID int, filename, originalName, filePath string, fileSize int64) (*models.Video, error) {
	video := &models.Video{
		ID:           uuid.New().String(),
		UserID:       userID,
		Filename:     filename,
		OriginalName: originalName,
		FilePath:     filePath,
		FileSize:     fileSize,
		Status:       "uploaded",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Get video duration using FFprobe
	duration, err := vs.getVideoDuration(filePath)
	if err == nil {
		video.Duration = &duration
	}

	query := `
		INSERT INTO videos (id, user_id, filename, original_name, file_path, file_size, duration, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	_, err = vs.db.Exec(query, video.ID, video.UserID, video.Filename, video.OriginalName,
		video.FilePath, video.FileSize, video.Duration, video.Status, video.CreatedAt, video.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return video, nil
}

func (vs *VideoService) GetVideosByUserID(userID int) ([]*models.Video, error) {
	query := `
		SELECT id, user_id, filename, original_name, file_path, file_size, duration, status, created_at, updated_at
		FROM videos
		WHERE user_id = ?
		ORDER BY created_at DESC
	`

	rows, err := vs.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var videos []*models.Video
	for rows.Next() {
		video := &models.Video{}
		err := rows.Scan(&video.ID, &video.UserID, &video.Filename, &video.OriginalName,
			&video.FilePath, &video.FileSize, &video.Duration, &video.Status,
			&video.CreatedAt, &video.UpdatedAt)
		if err != nil {
			return nil, err
		}
		videos = append(videos, video)
	}

	return videos, nil
}

func (vs *VideoService) GetVideoByID(videoID string, userID int) (*models.Video, error) {
	query := `
		SELECT id, user_id, filename, original_name, file_path, file_size, duration, status, created_at, updated_at
		FROM videos
		WHERE id = ? AND user_id = ?
	`

	video := &models.Video{}
	err := vs.db.QueryRow(query, videoID, userID).Scan(
		&video.ID, &video.UserID, &video.Filename, &video.OriginalName,
		&video.FilePath, &video.FileSize, &video.Duration, &video.Status,
		&video.CreatedAt, &video.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return video, nil
}

func (vs *VideoService) DeleteVideo(videoID string, userID int) error {
	// Get video info first
	video, err := vs.GetVideoByID(videoID, userID)
	if err != nil {
		return err
	}

	// Delete file from filesystem
	if err := os.Remove(video.FilePath); err != nil && !os.IsNotExist(err) {
		return err
	}

	// Delete from database
	query := `DELETE FROM videos WHERE id = ? AND user_id = ?`
	_, err = vs.db.Exec(query, videoID, userID)
	return err
}

func (vs *VideoService) getVideoDuration(filePath string) (float64, error) {
	cmd := exec.Command("ffprobe", "-v", "quiet", "-show_entries", "format=duration", "-of", "csv=p=0", filePath)
	output, err := cmd.Output()
	if err != nil {
		return 0, err
	}

	durationStr := strings.TrimSpace(string(output))
	duration, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		return 0, err
	}

	return duration, nil
}

func (vs *VideoService) ProcessVideo(videoID string, userID int) error {
	video, err := vs.GetVideoByID(videoID, userID)
	if err != nil {
		return err
	}

	// Update status to processing
	if err := vs.updateVideoStatus(videoID, "processing"); err != nil {
		return err
	}

	// Create processed directory
	processedDir := filepath.Join(vs.cfg.UploadsPath, "processed")
	if err := os.MkdirAll(processedDir, 0755); err != nil {
		return err
	}

	// Generate output filename
	ext := filepath.Ext(video.Filename)
	processedFilename := fmt.Sprintf("%s_processed%s", strings.TrimSuffix(video.Filename, ext), ext)
	processedPath := filepath.Join(processedDir, processedFilename)

	// Process video with FFmpeg (example: re-encode for streaming)
	cmd := exec.Command(vs.cfg.FFmpegPath,
		"-i", video.FilePath,
		"-c:v", "libx264",
		"-preset", "fast",
		"-crf", "23",
		"-c:a", "aac",
		"-b:a", "128k",
		"-f", "mp4",
		"-y", // Overwrite output file
		processedPath)

	if err := cmd.Run(); err != nil {
		vs.updateVideoStatus(videoID, "failed")
		return fmt.Errorf("video processing failed: %v", err)
	}

	// Update video record with processed file path
	query := `UPDATE videos SET file_path = ?, status = ?, updated_at = ? WHERE id = ?`
	_, err = vs.db.Exec(query, processedPath, "processed", time.Now(), videoID)
	return err
}

func (vs *VideoService) updateVideoStatus(videoID, status string) error {
	query := `UPDATE videos SET status = ?, updated_at = ? WHERE id = ?`
	_, err := vs.db.Exec(query, status, time.Now(), videoID)
	return err
}

func (vs *VideoService) GetUserStorageUsage(userID int) (int64, error) {
	query := `SELECT COALESCE(SUM(file_size), 0) FROM videos WHERE user_id = ?`
	var totalSize int64
	err := vs.db.QueryRow(query, userID).Scan(&totalSize)
	return totalSize, err
}
