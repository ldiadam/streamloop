package api

import (
	"streamloop-backend/internal/config"
	"streamloop-backend/internal/services"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, videoService *services.VideoService, streamService *services.StreamService, userService *services.UserService, config *config.Config) {
	// Set the database for stream service
	streamService.SetDB(videoService.GetDB())

	// Initialize admin service and handlers
	adminService := services.NewAdminService(videoService.GetDB(), userService)
	adminHandlers := NewAdminHandlers(adminService)

	// Initialize subscription service and handlers
	subscriptionService := services.NewSubscriptionService(videoService.GetDB())
	subscriptionHandlers := NewSubscriptionHandlers(subscriptionService)

	// Initialize payment service and handlers
	paymentService := services.NewPaymentService(videoService.GetDB(), config)
	paymentHandlers := NewPaymentHandlers(paymentService)

	// Public routes
	public := router.Group("/api/v1")
	{
		public.POST("/auth/register", RegisterHandler(userService))
		public.POST("/auth/login", LoginHandler(userService))
		public.GET("/health", HealthHandler())

		// Webhook routes (public for external services)
		public.POST("/webhooks/tripay", paymentHandlers.ProcessWebhook)
	}

	// Protected routes
	protected := router.Group("/api/v1")
	protected.Use(AuthMiddleware(userService))
	{
		// User routes
		protected.GET("/user/profile", GetProfileHandler(userService))
		protected.PUT("/user/profile", UpdateProfileHandler(userService))
		protected.POST("/user/change-password", ChangePasswordHandler(userService))
		protected.GET("/user/storage", GetStorageUsageHandler(videoService))

		// Video routes
		protected.POST("/videos/upload", UploadVideoHandler(videoService))
		protected.GET("/videos", GetVideosHandler(videoService))
		protected.GET("/videos/:id", GetVideoHandler(videoService))
		protected.GET("/videos/:id/download", DownloadVideoHandler(videoService))
		protected.DELETE("/videos/:id", DeleteVideoHandler(videoService))
		protected.POST("/videos/:id/process", ProcessVideoHandler(videoService))

		// Stream routes
		protected.POST("/streams", CreateStreamHandler(streamService))
		protected.GET("/streams", GetStreamsHandler(streamService))
		protected.GET("/streams/:id", GetStreamHandler(streamService))
		protected.PUT("/streams/:id", UpdateStreamHandler(streamService))
		protected.DELETE("/streams/:id", DeleteStreamHandler(streamService))
		protected.POST("/streams/:id/control", StreamControlHandler(streamService))
		protected.GET("/streams/:id/status", GetStreamStatusHandler(streamService))
		protected.GET("/streams/:id/logs", GetStreamLogsHandler(streamService))

		// Subscription routes
		protected.GET("/subscription-plans", subscriptionHandlers.GetSubscriptionPlans)
		protected.POST("/subscriptions", subscriptionHandlers.CreateSubscription)
		protected.GET("/subscriptions/current", subscriptionHandlers.GetUserSubscription)
		protected.PUT("/subscriptions/cancel", subscriptionHandlers.CancelSubscription)

		// Payment routes
		protected.POST("/payments", paymentHandlers.CreatePayment)
		protected.GET("/payments", paymentHandlers.GetUserPayments)
		protected.GET("/payments/:id", paymentHandlers.GetPaymentStatus)
		protected.GET("/payment-channels", paymentHandlers.GetPaymentChannels)
	}

	// SSE routes (require special auth handling for query parameters)
	sse := router.Group("/api/v1")
	sse.Use(SSEAuthMiddleware(userService))
	{
		sse.GET("/streams/:id/logs/stream", StreamLogsSSEHandler(streamService))
	}

	// Admin routes (require admin role)
	admin := router.Group("/api/v1/admin")
	{
		// Admin authentication
		admin.POST("/login", adminHandlers.AdminLogin)

		// Protected admin routes
		adminProtected := admin.Group("")
		adminProtected.Use(AdminMiddleware(userService))
		{
			// Dashboard
			adminProtected.GET("/dashboard/stats", adminHandlers.GetDashboardStats)

			// User management
			adminProtected.GET("/users", adminHandlers.GetAllUsers)
			adminProtected.POST("/users", adminHandlers.CreateUser)
			adminProtected.PUT("/users/:id", adminHandlers.UpdateUser)
			adminProtected.DELETE("/users/:id", adminHandlers.DeleteUser)

			// Subscription plan management
			adminProtected.GET("/subscription-plans", adminHandlers.GetAllSubscriptionPlans)
			adminProtected.POST("/subscription-plans", adminHandlers.CreateSubscriptionPlan)
			adminProtected.PUT("/subscription-plans/:id", adminHandlers.UpdateSubscriptionPlan)
			adminProtected.DELETE("/subscription-plans/:id", adminHandlers.DeleteSubscriptionPlan)

			// Subscription management
			adminProtected.GET("/subscriptions", adminHandlers.GetAllSubscriptions)
			adminProtected.POST("/subscriptions", adminHandlers.CreateSubscription)
			adminProtected.PUT("/subscriptions/:id/cancel", adminHandlers.CancelSubscription)
		}
	}

	// Static file serving for uploaded videos
	router.Static("/uploads", "./uploads")
}
