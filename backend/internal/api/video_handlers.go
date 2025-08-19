package api

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"streamloop-backend/internal/models"
	"streamloop-backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func UploadVideoHandler(videoService *services.VideoService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error:   "User not authenticated",
			})
			return
		}

		// Parse multipart form
		err := c.Request.ParseMultipartForm(500 << 20) // 500MB max
		if err != nil {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   "Failed to parse form data",
			})
			return
		}

		// Get file from form
		file, header, err := c.Request.FormFile("video")
		if err != nil {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   "No video file provided",
			})
			return
		}
		defer file.Close()

		// Validate file type
		if !isValidVideoFile(header.Filename) {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   "Invalid file type. Only video files are allowed",
			})
			return
		}

		// Generate unique filename
		ext := filepath.Ext(header.Filename)
		filename := fmt.Sprintf("%s%s", uuid.New().String(), ext)
		filePath := filepath.Join("uploads", filename)

		// Create uploads directory if it doesn't exist
		if err := os.MkdirAll("uploads", 0755); err != nil {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to create upload directory",
			})
			return
		}

		// Create destination file
		dst, err := os.Create(filePath)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to create file",
			})
			return
		}
		defer dst.Close()

		// Copy file content
		fileSize, err := io.Copy(dst, file)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to save file",
			})
			return
		}

		// Create video record in database
		video, err := videoService.CreateVideo(userID.(int), filename, header.Filename, filePath, fileSize)
		if err != nil {
			// Clean up file if database operation fails
			os.Remove(filePath)
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to save video information",
			})
			return
		}

		c.JSON(http.StatusCreated, models.APIResponse{
			Success: true,
			Message: "Video uploaded successfully",
			Data:    video,
		})
	}
}

func GetVideosHandler(videoService *services.VideoService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error:   "User not authenticated",
			})
			return
		}

		videos, err := videoService.GetVideosByUserID(userID.(int))
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to retrieve videos",
			})
			return
		}

		c.JSON(http.StatusOK, models.APIResponse{
			Success: true,
			Data:    videos,
		})
	}
}

func GetVideoHandler(videoService *services.VideoService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error:   "User not authenticated",
			})
			return
		}

		videoID := c.Param("id")
		video, err := videoService.GetVideoByID(videoID, userID.(int))
		if err != nil {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "Video not found",
			})
			return
		}

		c.JSON(http.StatusOK, models.APIResponse{
			Success: true,
			Data:    video,
		})
	}
}

func DeleteVideoHandler(videoService *services.VideoService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error:   "User not authenticated",
			})
			return
		}

		videoID := c.Param("id")
		err := videoService.DeleteVideo(videoID, userID.(int))
		if err != nil {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "Video not found or failed to delete",
			})
			return
		}

		c.JSON(http.StatusOK, models.APIResponse{
			Success: true,
			Message: "Video deleted successfully",
		})
	}
}

func ProcessVideoHandler(videoService *services.VideoService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error:   "User not authenticated",
			})
			return
		}

		videoID := c.Param("id")

		// Start processing in background
		go func() {
			videoService.ProcessVideo(videoID, userID.(int))
		}()

		c.JSON(http.StatusAccepted, models.APIResponse{
			Success: true,
			Message: "Video processing started",
		})
	}
}

func DownloadVideoHandler(videoService *services.VideoService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error:   "User not authenticated",
			})
			return
		}

		videoID := c.Param("id")
		video, err := videoService.GetVideoByID(videoID, userID.(int))
		if err != nil {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "Video not found",
			})
			return
		}

		// Check if file exists
		if _, err := os.Stat(video.FilePath); os.IsNotExist(err) {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "Video file not found",
			})
			return
		}

		// Set headers for file download
		c.Header("Content-Description", "File Transfer")
		c.Header("Content-Transfer-Encoding", "binary")
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", video.OriginalName))
		c.Header("Content-Type", "application/octet-stream")

		// Serve the file
		c.File(video.FilePath)
	}
}

func isValidVideoFile(filename string) bool {
	validExtensions := []string{".mp4", ".avi", ".mov", ".mkv", ".wmv", ".flv", ".webm", ".m4v"}
	ext := strings.ToLower(filepath.Ext(filename))

	for _, validExt := range validExtensions {
		if ext == validExt {
			return true
		}
	}
	return false
}
