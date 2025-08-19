package api

import (
	"net/http"
	"time"

	"streamloop-backend/internal/models"
	"streamloop-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type SubscriptionHandlers struct {
	subscriptionService *services.SubscriptionService
}

func NewSubscriptionHandlers(subscriptionService *services.SubscriptionService) *SubscriptionHandlers {
	return &SubscriptionHandlers{
		subscriptionService: subscriptionService,
	}
}

type CreateSubscriptionRequest struct {
	PlanID        string `json:"plan_id" binding:"required"`
	PaymentMethod string `json:"payment_method" binding:"required"`
}

type SubscriptionResponse struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	PlanID    int       `json:"plan_id"`
	PlanName  string    `json:"plan_name"`
	Status    string    `json:"status"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateSubscription handles subscription creation (deprecated - use payment flow instead)
func (h *SubscriptionHandlers) CreateSubscription(c *gin.Context) {
	// Redirect to payment endpoint
	c.JSON(http.StatusBadRequest, models.APIResponse{
		Success: false,
		Message: "Direct subscription creation is deprecated. Please use /api/v1/payments to create a subscription with payment.",
		Data:    nil,
	})
}

// GetUserSubscription gets the current user's subscription
func (h *SubscriptionHandlers) GetUserSubscription(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	subscription, err := h.subscriptionService.GetUserSubscription(userID.(int))
	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Error:   "No active subscription found",
		})
		return
	}

	// Get plan details
	plan, err := h.subscriptionService.GetPlanByID(subscription.PlanID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to get plan details",
		})
		return
	}

	response := SubscriptionResponse{
		ID:        subscription.ID,
		UserID:    subscription.UserID,
		PlanID:    subscription.PlanID,
		PlanName:  plan.Name,
		Status:    subscription.Status,
		StartDate: subscription.StartDate,
		EndDate:   subscription.EndDate,
		CreatedAt: subscription.CreatedAt,
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    response,
	})
}

// CancelSubscription cancels the current user's subscription
func (h *SubscriptionHandlers) CancelSubscription(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, models.APIResponse{
			Success: false,
			Error:   "User not authenticated",
		})
		return
	}

	subscription, err := h.subscriptionService.GetUserSubscription(userID.(int))
	if err != nil {
		c.JSON(http.StatusNotFound, models.APIResponse{
			Success: false,
			Error:   "No active subscription found",
		})
		return
	}

	// Update subscription status to cancelled
	// In production, you might want to set end_date to current billing period end
	subscription.Status = "cancelled"
	if err := h.subscriptionService.UpdateSubscription(subscription); err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to cancel subscription",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    map[string]string{"message": "Subscription cancelled successfully"},
	})
}

// GetSubscriptionPlans gets all available subscription plans
func (h *SubscriptionHandlers) GetSubscriptionPlans(c *gin.Context) {
	plans, err := h.subscriptionService.GetAllPlans()
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.APIResponse{
			Success: false,
			Error:   "Failed to get subscription plans",
		})
		return
	}

	c.JSON(http.StatusOK, models.APIResponse{
		Success: true,
		Data:    plans,
	})
}
