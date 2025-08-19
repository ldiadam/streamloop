package models

import (
	"time"
)

type User struct {
	ID             int       `json:"id" db:"id"`
	Username       string    `json:"username" db:"username"`
	Email          string    `json:"email" db:"email"`
	PasswordHash   string    `json:"-" db:"password_hash"`
	Role           string    `json:"role" db:"role"`
	SubscriptionID *int      `json:"subscription_id" db:"subscription_id"`
	IsActive       bool      `json:"is_active" db:"is_active"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

type Video struct {
	ID           string    `json:"id" db:"id"`
	UserID       int       `json:"user_id" db:"user_id"`
	Filename     string    `json:"filename" db:"filename"`
	OriginalName string    `json:"original_name" db:"original_name"`
	FilePath     string    `json:"file_path" db:"file_path"`
	FileSize     int64     `json:"file_size" db:"file_size"`
	Duration     *float64  `json:"duration" db:"duration"`
	Status       string    `json:"status" db:"status"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type Stream struct {
	ID               string     `json:"id" db:"id"`
	VideoID          string     `json:"video_id" db:"video_id"`
	UserID           int        `json:"user_id" db:"user_id"`
	YouTubeStreamKey *string    `json:"youtube_stream_key,omitempty" db:"youtube_stream_key"`
	Status           string     `json:"status" db:"status"`
	LoopEnabled      bool       `json:"loop_enabled" db:"loop_enabled"`
	StartedAt        *time.Time `json:"started_at" db:"started_at"`
	StoppedAt        *time.Time `json:"stopped_at" db:"stopped_at"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at" db:"updated_at"`
}

type StreamLog struct {
	ID        int       `json:"id" db:"id"`
	StreamID  string    `json:"stream_id" db:"stream_id"`
	Level     string    `json:"level" db:"level"`
	Message   string    `json:"message" db:"message"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type SubscriptionPlan struct {
	ID          int       `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	Price       float64   `json:"price" db:"price"`
	Duration    int       `json:"duration" db:"duration"` // Duration in days
	Features    string    `json:"features" db:"features"` // JSON string of features
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type Subscription struct {
	ID        int       `json:"id" db:"id"`
	UserID    int       `json:"user_id" db:"user_id"`
	PlanID    int       `json:"plan_id" db:"plan_id"`
	Status    string    `json:"status" db:"status"` // active, expired, cancelled
	StartDate time.Time `json:"start_date" db:"start_date"`
	EndDate   time.Time `json:"end_date" db:"end_date"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Request/Response DTOs
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type CreateStreamRequest struct {
	VideoID          string `json:"video_id" binding:"required"`
	YouTubeStreamKey string `json:"youtube_stream_key"`
	LoopEnabled      bool   `json:"loop_enabled"`
}

type UpdateStreamRequest struct {
	YouTubeStreamKey *string `json:"youtube_stream_key"`
	LoopEnabled      *bool   `json:"loop_enabled"`
}

type StreamControlRequest struct {
	Action string `json:"action" binding:"required,oneof=start stop restart"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// Admin DTOs
type AdminLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type CreateUserRequest struct {
	Username       string `json:"username" binding:"required"`
	Email          string `json:"email" binding:"required,email"`
	Password       string `json:"password" binding:"required,min=6"`
	Role           string `json:"role" binding:"required,oneof=user admin"`
	SubscriptionID *int   `json:"subscription_id"`
}

type UpdateUserRequest struct {
	Username       string `json:"username" binding:"required"`
	Email          string `json:"email" binding:"required,email"`
	Role           string `json:"role" binding:"required,oneof=user admin"`
	SubscriptionID *int   `json:"subscription_id"`
	IsActive       bool   `json:"is_active"`
}

type CreateSubscriptionPlanRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description" binding:"required"`
	Price       float64 `json:"price" binding:"required,min=0"`
	Duration    int     `json:"duration" binding:"required,min=1"`
	Features    string  `json:"features" binding:"required"`
}

type UpdateSubscriptionPlanRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description" binding:"required"`
	Price       float64 `json:"price" binding:"required,min=0"`
	Duration    int     `json:"duration" binding:"required,min=1"`
	Features    string  `json:"features" binding:"required"`
	IsActive    bool    `json:"is_active"`
}

type AdminDashboardStats struct {
	TotalUsers         int     `json:"total_users"`
	ActiveUsers        int     `json:"active_users"`
	TotalStreams       int     `json:"total_streams"`
	ActiveStreams      int     `json:"active_streams"`
	TotalVideos        int     `json:"total_videos"`
	TotalSubscriptions int     `json:"total_subscriptions"`
	MonthlyRevenue     float64 `json:"monthly_revenue"`
}

// Payment Models
type Payment struct {
	ID                   int        `json:"id" db:"id"`
	UserID               int        `json:"user_id" db:"user_id"`
	SubscriptionID       *int       `json:"subscription_id" db:"subscription_id"`
	PlanID               int        `json:"plan_id" db:"plan_id"`
	TripayReference      string     `json:"tripay_reference" db:"tripay_reference"`
	MerchantRef          string     `json:"merchant_ref" db:"merchant_ref"`
	PaymentSelectionType string     `json:"payment_selection_type" db:"payment_selection_type"`
	PaymentMethod        string     `json:"payment_method" db:"payment_method"`
	PaymentName          string     `json:"payment_name" db:"payment_name"`
	CustomerName         string     `json:"customer_name" db:"customer_name"`
	CustomerEmail        string     `json:"customer_email" db:"customer_email"`
	CustomerPhone        string     `json:"customer_phone" db:"customer_phone"`
	CallbackURL          string     `json:"callback_url" db:"callback_url"`
	ReturnURL            string     `json:"return_url" db:"return_url"`
	Amount               float64    `json:"amount" db:"amount"`
	FeeMerchant          float64    `json:"fee_merchant" db:"fee_merchant"`
	FeeCustomer          float64    `json:"fee_customer" db:"fee_customer"`
	TotalFee             float64    `json:"total_fee" db:"total_fee"`
	AmountReceived       float64    `json:"amount_received" db:"amount_received"`
	PayCode              *string    `json:"pay_code" db:"pay_code"`
	PayURL               *string    `json:"pay_url" db:"pay_url"`
	CheckoutURL          string     `json:"checkout_url" db:"checkout_url"`
	Status               string     `json:"status" db:"status"` // UNPAID, PAID, FAILED, EXPIRED, CANCELLED
	ExpiredTime          int64      `json:"expired_time" db:"expired_time"`
	QRString             *string    `json:"qr_string" db:"qr_string"`
	QRURL                *string    `json:"qr_url" db:"qr_url"`
	PaidAt               *time.Time `json:"paid_at" db:"paid_at"`
	CreatedAt            time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at" db:"updated_at"`

	// Legacy fields for backward compatibility
	PaymentURL  *string    `json:"payment_url" db:"payment_url"`
	PaymentCode *string    `json:"payment_code" db:"payment_code"`
	ExpiredAt   *time.Time `json:"expired_at" db:"expired_at"`
}

// Payment Request DTOs
type CreatePaymentRequest struct {
	PlanID        int    `json:"plan_id" binding:"required"`
	PaymentMethod string `json:"payment_method" binding:"required"`
}

type PaymentResponse struct {
	Reference            string               `json:"reference"`
	MerchantRef          string               `json:"merchant_ref"`
	PaymentSelectionType string               `json:"payment_selection_type"`
	PaymentMethod        string               `json:"payment_method"`
	PaymentName          string               `json:"payment_name"`
	CustomerName         string               `json:"customer_name"`
	CustomerEmail        string               `json:"customer_email"`
	CustomerPhone        string               `json:"customer_phone"`
	CallbackURL          string               `json:"callback_url"`
	ReturnURL            string               `json:"return_url"`
	Amount               float64              `json:"amount"`
	FeeMerchant          float64              `json:"fee_merchant"`
	FeeCustomer          float64              `json:"fee_customer"`
	TotalFee             float64              `json:"total_fee"`
	AmountReceived       float64              `json:"amount_received"`
	PayCode              *string              `json:"pay_code"`
	PayURL               *string              `json:"pay_url"`
	CheckoutURL          string               `json:"checkout_url"`
	Status               string               `json:"status"`
	ExpiredTime          int64                `json:"expired_time"`
	OrderItems           []OrderItem          `json:"order_items"`
	Instructions         []PaymentInstruction `json:"instructions"`
	QRString             *string              `json:"qr_string"`
	QRURL                *string              `json:"qr_url"`
}

// Order Item for payment
type OrderItem struct {
	SKU        string  `json:"sku"`
	Name       string  `json:"name"`
	Price      float64 `json:"price"`
	Quantity   int     `json:"quantity"`
	Subtotal   float64 `json:"subtotal"`
	ProductURL string  `json:"product_url"`
	ImageURL   string  `json:"image_url"`
}

// Payment Instructions
type PaymentInstruction struct {
	Title string   `json:"title"`
	Steps []string `json:"steps"`
}

// Webhook DTOs
type TripayWebhookRequest struct {
	Reference     string  `json:"reference"`
	MerchantRef   string  `json:"merchant_ref"`
	PaymentMethod string  `json:"payment_method"`
	Amount        float64 `json:"amount"`
	Status        string  `json:"status"`
	PaidAt        *string `json:"paid_at"`
}
