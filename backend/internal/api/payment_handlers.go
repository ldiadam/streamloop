package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"streamloop-backend/internal/models"
	"streamloop-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type PaymentHandlers struct {
	paymentService *services.PaymentService
}

func NewPaymentHandlers(paymentService *services.PaymentService) *PaymentHandlers {
	return &PaymentHandlers{
		paymentService: paymentService,
	}
}

// CreatePayment creates a new payment transaction
func (h *PaymentHandlers) CreatePayment(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	var req models.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid request data",
		})
		return
	}

	// Create payment
	payment, err := h.paymentService.CreatePayment(userID.(int), req.PlanID, req.PaymentMethod)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to create payment: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.APIResponse{
		Success: true,
		Data:    payment,
	})
}

// GetUserPayments gets all payments for the authenticated user
func (h *PaymentHandlers) GetUserPayments(c *gin.Context) {
	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	// Get payments
	payments, err := h.paymentService.GetPaymentsByUser(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to get payments: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    payments,
	})
}

// GetPaymentChannels gets available payment channels from Tripay
func (h *PaymentHandlers) GetPaymentChannels(c *gin.Context) {
	// Get payment channels from Tripay API
	channels, err := h.paymentService.GetPaymentChannels()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to get payment channels: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    channels,
	})
}

// ProcessWebhook handles Tripay webhook notifications
func (h *PaymentHandlers) ProcessWebhook(c *gin.Context) {
	// Get raw body for signature validation
	body, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to read request body"})
		return
	}

	// Validate webhook signature
	signature := c.GetHeader("X-Callback-Signature")
	if !h.paymentService.ValidateWebhookSignature(string(body), signature) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid signature"})
		return
	}

	// Parse webhook data
	var webhook models.TripayWebhookRequest
	if err := json.Unmarshal(body, &webhook); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid webhook data"})
		return
	}

	// Process the webhook
	err = h.paymentService.ProcessWebhook(&webhook)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process webhook"})
		return
	}

	// Return success response (required by Tripay)
	c.JSON(http.StatusOK, gin.H{"success": true})
}

// GetPaymentStatus gets the status of a specific payment
func (h *PaymentHandlers) GetPaymentStatus(c *gin.Context) {
	// Get user ID from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	// Get payment ID from URL parameter
	paymentIDStr := c.Param("id")
	paymentID, err := strconv.Atoi(paymentIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.APIResponse{
			Success: false,
			Error:   "Invalid payment ID",
		})
		return
	}

	// Get user's payments to verify ownership
	payments, err := h.paymentService.GetPaymentsByUser(userID.(int))
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to get payments",
		})
		return
	}

	// Find the specific payment
	var targetPayment *models.Payment
	for _, payment := range payments {
		if payment.ID == paymentID {
			targetPayment = &payment
			break
		}
	}

	if targetPayment == nil {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Error:   "Payment not found",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    targetPayment,
	})
}
