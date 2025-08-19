package api

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"streamloop-backend/internal/models"
	"streamloop-backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func CreateStreamHandler(streamService *services.StreamService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error:   "User not authenticated",
			})
			return
		}

		var req models.CreateStreamRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   "Invalid request data",
			})
			return
		}

		stream, err := streamService.CreateStream(userID.(int), req.VideoID, req.YouTubeStreamKey, req.LoopEnabled)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to create stream",
			})
			return
		}

		c.JSON(http.StatusCreated, models.APIResponse{
			Success: true,
			Message: "Stream created successfully",
			Data:    stream,
		})
	}
}

func GetStreamsHandler(streamService *services.StreamService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error:   "User not authenticated",
			})
			return
		}

		streams, err := streamService.GetStreamsByUserID(userID.(int))
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to retrieve streams",
			})
			return
		}

		c.JSON(http.StatusOK, models.APIResponse{
			Success: true,
			Data:    streams,
		})
	}
}

func GetStreamHandler(streamService *services.StreamService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error:   "User not authenticated",
			})
			return
		}

		streamID := c.Param("id")
		stream, err := streamService.GetStreamByID(streamID, userID.(int))
		if err != nil {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "Stream not found",
			})
			return
		}

		c.JSON(http.StatusOK, models.APIResponse{
			Success: true,
			Data:    stream,
		})
	}
}

func UpdateStreamHandler(streamService *services.StreamService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error:   "User not authenticated",
			})
			return
		}

		streamID := c.Param("id")
		var req models.UpdateStreamRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   "Invalid request data",
			})
			return
		}

		// Update stream
		stream, err := streamService.UpdateStream(streamID, userID.(int), req)
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to update stream",
			})
			return
		}

		c.JSON(http.StatusOK, models.APIResponse{
			Success: true,
			Message: "Stream updated successfully",
			Data:    stream,
		})
	}
}

func DeleteStreamHandler(streamService *services.StreamService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error:   "User not authenticated",
			})
			return
		}

		streamID := c.Param("id")

		// Delete stream
		err := streamService.DeleteStream(streamID, userID.(int))
		if err != nil {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   "Failed to delete stream",
			})
			return
		}

		c.JSON(http.StatusOK, models.APIResponse{
			Success: true,
			Message: "Stream deleted successfully",
		})
	}
}

func StreamControlHandler(streamService *services.StreamService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error:   "User not authenticated",
			})
			return
		}

		streamID := c.Param("id")
		var req models.StreamControlRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   "Invalid request data",
			})
			return
		}

		var err error
		var message string

		switch req.Action {
		case "start":
			err = streamService.StartStream(streamID, userID.(int))
			message = "Stream started successfully"
		case "stop":
			err = streamService.StopStream(streamID, userID.(int))
			message = "Stream stopped successfully"
		case "restart":
			streamService.StopStream(streamID, userID.(int))
			err = streamService.StartStream(streamID, userID.(int))
			message = "Stream restarted successfully"
		default:
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   "Invalid action",
			})
			return
		}

		if err != nil {
			c.JSON(http.StatusInternalServerError, models.APIResponse{
				Success: false,
				Error:   err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, models.APIResponse{
			Success: true,
			Message: message,
		})
	}
}

func GetStreamStatusHandler(streamService *services.StreamService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error:   "User not authenticated",
			})
			return
		}

		streamID := c.Param("id")
		status, err := streamService.GetStreamStatus(streamID, userID.(int))
		if err != nil {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "Stream not found",
			})
			return
		}

		c.JSON(http.StatusOK, models.APIResponse{
			Success: true,
			Data: gin.H{
				"status": status,
			},
		})
	}
}

func GetStreamLogsHandler(streamService *services.StreamService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error:   "User not authenticated",
			})
			return
		}

		streamID := c.Param("id")
		limitStr := c.DefaultQuery("limit", "50")
		limit, _ := strconv.Atoi(limitStr)

		logs, err := streamService.GetStreamLogs(streamID, userID.(int), limit)
		if err != nil {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "Stream not found or access denied",
			})
			return
		}

		c.JSON(http.StatusOK, models.APIResponse{
			Success: true,
			Data:    logs,
		})
	}
}

func StreamLogsSSEHandler(streamService *services.StreamService) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, models.APIResponse{
				Success: false,
				Error:   "User not authenticated",
			})
			return
		}

		streamID := c.Param("id")
		clientID := uuid.New().String()

		// Verify user owns the stream
		_, err := streamService.GetStreamByID(streamID, userID.(int))
		if err != nil {
			c.JSON(http.StatusNotFound, models.APIResponse{
				Success: false,
				Error:   "Stream not found or access denied",
			})
			return
		}

		// Subscribe to logs (works for both active and inactive streams)
		logChan, err := streamService.SubscribeToLogs(streamID, clientID)
		if err != nil {
			c.JSON(http.StatusBadRequest, models.APIResponse{
				Success: false,
				Error:   err.Error(),
			})
			return
		}

		// Set SSE headers
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("Access-Control-Allow-Origin", "*")

		// Send initial connection message
		c.SSEvent("connected", "Stream log connection established")
		c.Writer.Flush()

		// Handle client disconnect
		defer streamService.UnsubscribeFromLogs(streamID, clientID)

		// Stream logs
		for {
			select {
			case log, ok := <-logChan:
				if !ok {
					return
				}
				logJSON, _ := json.Marshal(log)
				c.SSEvent("log", string(logJSON))
				c.Writer.Flush()
			case <-c.Request.Context().Done():
				return
			case <-time.After(30 * time.Second):
				// Send keepalive
				c.SSEvent("keepalive", "ping")
				c.Writer.Flush()
			}
		}
	}
}
