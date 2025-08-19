package services

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"streamloop-backend/internal/config"
	"streamloop-backend/internal/models"

	tripay "github.com/ldiadam/tripay-go-sdk"
)

type PaymentService struct {
	db           *sql.DB
	tripayClient *tripay.Client
	config       *config.Config
}

// TripayFullResponse represents the complete Tripay API response
type TripayFullResponse struct {
	Success bool `json:"success"`
	Message string `json:"message"`
	Data TripayTransactionData `json:"data"`
}

type TripayTransactionData struct {
	Reference            string                    `json:"reference"`
	MerchantRef          string                    `json:"merchant_ref"`
	PaymentSelectionType string                    `json:"payment_selection_type"`
	PaymentMethod        string                    `json:"payment_method"`
	PaymentName          string                    `json:"payment_name"`
	CustomerName         string                    `json:"customer_name"`
	CustomerEmail        string                    `json:"customer_email"`
	CustomerPhone        string                    `json:"customer_phone"`
	CallbackURL          string                    `json:"callback_url"`
	ReturnURL            string                    `json:"return_url"`
	Amount               int                       `json:"amount"`
	FeeMerchant          int                       `json:"fee_merchant"`
	FeeCustomer          int                       `json:"fee_customer"`
	TotalFee             int                       `json:"total_fee"`
	AmountReceived       int                       `json:"amount_received"`
	PayCode              *string                   `json:"pay_code"`
	PayURL               *string                   `json:"pay_url"`
	CheckoutURL          string                    `json:"checkout_url"`
	Status               string                    `json:"status"`
	ExpiredTime          int64                     `json:"expired_time"`
	QRString             string                    `json:"qr_string"`
	QRURL                string                    `json:"qr_url"`
	OrderItems           []TripayOrderItem         `json:"order_items"`
	Instructions         []TripayInstruction       `json:"instructions"`
}

type TripayOrderItem struct {
	SKU        string  `json:"sku"`
	Name       string  `json:"name"`
	Price      int     `json:"price"`
	Quantity   int     `json:"quantity"`
	Subtotal   int     `json:"subtotal"`
	ProductURL *string `json:"product_url"`
	ImageURL   *string `json:"image_url"`
}

type TripayInstruction struct {
	Title string   `json:"title"`
	Steps []string `json:"steps"`
}

func NewPaymentService(db *sql.DB, cfg *config.Config) *PaymentService {
	// Initialize Tripay client
	tripayConfig := &tripay.Config{
		APIKey:       cfg.TripayAPIKey,
		PrivateKey:   cfg.TripayPrivateKey,
		MerchantCode: cfg.TripayMerchantCode,
		Environment:  getTripayEnvironment(cfg.TripayEnvironment),
	}

	client := tripay.NewClient(tripayConfig)

	return &PaymentService{
		db:           db,
		tripayClient: client,
		config:       cfg,
	}
}

func getTripayEnvironment(env string) tripay.Environment {
	if env == "production" {
		return tripay.Production
	}
	return tripay.Sandbox
}

// createTripayTransactionDirect makes a direct HTTP request to Tripay API
func (s *PaymentService) createTripayTransactionDirect(req *tripay.CreateTransactionRequest) (*TripayFullResponse, error) {
	// Determine API URL based on environment
	apiURL := "https://tripay.co.id/api-sandbox/transaction/create"
	if s.config.TripayEnvironment == "production" {
		apiURL = "https://tripay.co.id/api/transaction/create"
	}

	// Generate signature: merchant_code + merchant_ref + amount
	signatureData := s.config.TripayMerchantCode + req.MerchantRef + strconv.Itoa(req.Amount)
	h := hmac.New(sha256.New, []byte(s.config.TripayPrivateKey))
	h.Write([]byte(signatureData))
	signature := hex.EncodeToString(h.Sum(nil))

	// Create request payload with signature
	payload := map[string]interface{}{
		"method":         req.Method,
		"merchant_ref":   req.MerchantRef,
		"amount":         req.Amount,
		"customer_name":  req.CustomerName,
		"customer_email": req.CustomerEmail,
		"customer_phone": req.CustomerPhone,
		"order_items":    req.OrderItems,
		"callback_url":   req.CallbackURL,
		"return_url":     req.ReturnURL,
		"signature":      signature,
	}

	// Convert payload to JSON
	reqBody, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Authorization", "Bearer "+s.config.TripayAPIKey)
	httpReq.Header.Set("Content-Type", "application/json")

	// Make HTTP request
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to make HTTP request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Parse response
	var tripayResp TripayFullResponse
	if err := json.Unmarshal(body, &tripayResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if !tripayResp.Success {
		return nil, fmt.Errorf("tripay API error: %s", tripayResp.Message)
	}

	return &tripayResp, nil
}

// CreatePayment creates a new payment transaction with Tripay
func (s *PaymentService) CreatePayment(userID int, planID int, paymentMethod string) (*models.PaymentResponse, error) {
	// Get subscription plan details
	plan, err := s.getSubscriptionPlan(planID)
	if err != nil {
		return nil, fmt.Errorf("failed to get subscription plan: %w", err)
	}

	// Get user details
	user, err := s.getUser(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Generate unique merchant reference
	merchantRef := fmt.Sprintf("SUB_%d_%d_%d", userID, planID, time.Now().Unix())

	// Create Tripay transaction request
	req := &tripay.CreateTransactionRequest{
		Method:        paymentMethod,
		MerchantRef:   merchantRef,
		Amount:        int(plan.Price), // Use int type
		CustomerName:  user.Username,
		CustomerEmail: user.Email,
		OrderItems: []tripay.OrderItem{
			{
				Name:     fmt.Sprintf("%s Subscription", plan.Name),
				Price:    int(plan.Price), // Use int type
				Quantity: 1,
			},
		},
		CallbackURL: fmt.Sprintf("http://localhost:%s/api/v1/webhooks/tripay", s.config.Port),
		ReturnURL:   fmt.Sprintf("http://localhost:3000/dashboard/subscriptions?payment=success"),
	}

	// Create transaction with Tripay using direct HTTP request
	tripayResp, err := s.createTripayTransactionDirect(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create Tripay transaction: %w", err)
	}

	transactionData := tripayResp.Data

	// Convert QR fields to pointers if they have values
	var qrString *string
	if transactionData.QRString != "" {
		qrString = &transactionData.QRString
	}

	var qrURL *string
	if transactionData.QRURL != "" {
		qrURL = &transactionData.QRURL
	}

	// Save payment to database with actual Tripay response data
	payment := &models.Payment{
		UserID:               userID,
		PlanID:               planID,
		TripayReference:      transactionData.Reference,
		MerchantRef:          transactionData.MerchantRef,
		PaymentSelectionType: transactionData.PaymentSelectionType,
		PaymentMethod:        transactionData.PaymentMethod,
		PaymentName:          transactionData.PaymentName,
		CustomerName:         transactionData.CustomerName,
		CustomerEmail:        transactionData.CustomerEmail,
		CustomerPhone:        transactionData.CustomerPhone,
		CallbackURL:          transactionData.CallbackURL,
		ReturnURL:            transactionData.ReturnURL,
		Amount:               float64(transactionData.Amount),
		FeeMerchant:          float64(transactionData.FeeMerchant),
		FeeCustomer:          float64(transactionData.FeeCustomer),
		TotalFee:             float64(transactionData.TotalFee),
		AmountReceived:       float64(transactionData.AmountReceived),
		PayCode:              transactionData.PayCode,
		PayURL:               transactionData.PayURL,
		CheckoutURL:          transactionData.CheckoutURL,
		Status:               transactionData.Status,
		ExpiredTime:          transactionData.ExpiredTime,
		QRString:             qrString,
		QRURL:                qrURL,
		// Legacy fields for backward compatibility
		PaymentURL:           transactionData.PayURL,
		PaymentCode:          transactionData.PayCode,
		CreatedAt:            time.Now(),
		UpdatedAt:            time.Now(),
	}

	_, err = s.savePayment(payment)
	if err != nil {
		return nil, fmt.Errorf("failed to save payment: %w", err)
	}

	// Convert Tripay order items to our model
	orderItems := make([]models.OrderItem, len(transactionData.OrderItems))
	for i, item := range transactionData.OrderItems {
		var productURL, imageURL string
		if item.ProductURL != nil {
			productURL = *item.ProductURL
		}
		if item.ImageURL != nil {
			imageURL = *item.ImageURL
		}

		orderItems[i] = models.OrderItem{
			SKU:        item.SKU,
			Name:       item.Name,
			Price:      float64(item.Price),
			Quantity:   item.Quantity,
			Subtotal:   float64(item.Subtotal),
			ProductURL: productURL,
			ImageURL:   imageURL,
		}
	}

	// Convert Tripay instructions to our model
	instructions := make([]models.PaymentInstruction, len(transactionData.Instructions))
	for i, inst := range transactionData.Instructions {
		instructions[i] = models.PaymentInstruction{
			Title: inst.Title,
			Steps: inst.Steps,
		}
	}

	return &models.PaymentResponse{
		Reference:            transactionData.Reference,
		MerchantRef:          transactionData.MerchantRef,
		PaymentSelectionType: transactionData.PaymentSelectionType,
		PaymentMethod:        transactionData.PaymentMethod,
		PaymentName:          transactionData.PaymentName,
		CustomerName:         transactionData.CustomerName,
		CustomerEmail:        transactionData.CustomerEmail,
		CustomerPhone:        transactionData.CustomerPhone,
		CallbackURL:          transactionData.CallbackURL,
		ReturnURL:            transactionData.ReturnURL,
		Amount:               float64(transactionData.Amount),
		FeeMerchant:          float64(transactionData.FeeMerchant),
		FeeCustomer:          float64(transactionData.FeeCustomer),
		TotalFee:             float64(transactionData.TotalFee),
		AmountReceived:       float64(transactionData.AmountReceived),
		PayCode:              transactionData.PayCode,
		PayURL:               transactionData.PayURL,
		CheckoutURL:          transactionData.CheckoutURL,
		Status:               transactionData.Status,
		ExpiredTime:          transactionData.ExpiredTime,
		OrderItems:           orderItems,
		Instructions:         instructions,
		QRString:             qrString,
		QRURL:                qrURL,
	}, nil
}

// ValidateWebhookSignature validates Tripay webhook signature
func (s *PaymentService) ValidateWebhookSignature(payload, signature string) bool {
	if s.config.TripayPrivateKey == "" {
		// In development mode, skip signature validation if no private key is set
		return true
	}

	// Create HMAC signature
	h := hmac.New(sha256.New, []byte(s.config.TripayPrivateKey))
	h.Write([]byte(payload))
	expectedSignature := hex.EncodeToString(h.Sum(nil))

	return hmac.Equal([]byte(signature), []byte(expectedSignature))
}

// GetPaymentChannels gets available payment channels from Tripay
func (s *PaymentService) GetPaymentChannels() (interface{}, error) {
	// Get payment channels from Tripay
	channels, err := s.tripayClient.GetPaymentChannels()
	if err != nil {
		return nil, fmt.Errorf("failed to get payment channels: %w", err)
	}

	return channels, nil
}

// ProcessWebhook processes Tripay webhook notifications
func (s *PaymentService) ProcessWebhook(webhook *models.TripayWebhookRequest) error {
	// Get payment by Tripay reference
	payment, err := s.getPaymentByReference(webhook.Reference)
	if err != nil {
		return fmt.Errorf("payment not found: %w", err)
	}

	// Update payment status
	payment.Status = webhook.Status
	payment.UpdatedAt = time.Now()

	if webhook.Status == "PAID" && webhook.PaidAt != nil {
		paidAt, _ := time.Parse("2006-01-02 15:04:05", *webhook.PaidAt)
		payment.PaidAt = &paidAt

		// Create subscription when payment is successful
		err = s.createSubscription(payment)
		if err != nil {
			return fmt.Errorf("failed to create subscription: %w", err)
		}
	}

	// Update payment in database
	err = s.updatePayment(payment)
	if err != nil {
		return fmt.Errorf("failed to update payment: %w", err)
	}

	return nil
}

// GetPaymentsByUser gets all payments for a user
func (s *PaymentService) GetPaymentsByUser(userID int) ([]models.Payment, error) {
	query := `
		SELECT id, user_id, subscription_id, plan_id, tripay_reference, merchant_ref,
		       payment_selection_type, payment_method, payment_name, customer_name,
		       customer_email, customer_phone, callback_url, return_url, amount,
		       fee_merchant, fee_customer, total_fee, amount_received, pay_code,
		       pay_url, checkout_url, status, expired_time, qr_string, qr_url,
		       paid_at, created_at, updated_at, payment_url, payment_code, expired_at
		FROM payments 
		WHERE user_id = ? 
		ORDER BY created_at DESC
	`

	rows, err := s.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var payments []models.Payment
	for rows.Next() {
		var payment models.Payment
		err := rows.Scan(
			&payment.ID, &payment.UserID, &payment.SubscriptionID, &payment.PlanID,
			&payment.TripayReference, &payment.MerchantRef, &payment.PaymentSelectionType,
			&payment.PaymentMethod, &payment.PaymentName, &payment.CustomerName,
			&payment.CustomerEmail, &payment.CustomerPhone, &payment.CallbackURL,
			&payment.ReturnURL, &payment.Amount, &payment.FeeMerchant, &payment.FeeCustomer,
			&payment.TotalFee, &payment.AmountReceived, &payment.PayCode, &payment.PayURL,
			&payment.CheckoutURL, &payment.Status, &payment.ExpiredTime, &payment.QRString,
			&payment.QRURL, &payment.PaidAt, &payment.CreatedAt, &payment.UpdatedAt,
			&payment.PaymentURL, &payment.PaymentCode, &payment.ExpiredAt,
		)
		if err != nil {
			return nil, err
		}
		payments = append(payments, payment)
	}

	return payments, nil
}

// Helper functions
func (s *PaymentService) getSubscriptionPlan(planID int) (*models.SubscriptionPlan, error) {
	query := `SELECT id, name, description, price, duration, features, is_active, created_at, updated_at FROM subscription_plans WHERE id = ?`
	row := s.db.QueryRow(query, planID)

	var plan models.SubscriptionPlan
	err := row.Scan(&plan.ID, &plan.Name, &plan.Description, &plan.Price, &plan.Duration, &plan.Features, &plan.IsActive, &plan.CreatedAt, &plan.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &plan, nil
}

func (s *PaymentService) getUser(userID int) (*models.User, error) {
	query := `SELECT id, username, email, role, subscription_id, is_active, created_at, updated_at FROM users WHERE id = ?`
	row := s.db.QueryRow(query, userID)

	var user models.User
	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Role, &user.SubscriptionID, &user.IsActive, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *PaymentService) savePayment(payment *models.Payment) (int, error) {
	query := `
		INSERT INTO payments (
			user_id, plan_id, tripay_reference, merchant_ref, payment_selection_type,
			payment_method, payment_name, customer_name, customer_email, customer_phone,
			callback_url, return_url, amount, fee_merchant, fee_customer, total_fee,
			amount_received, pay_code, pay_url, checkout_url, status, expired_time,
			qr_string, qr_url, created_at, updated_at, payment_url, payment_code, expired_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	result, err := s.db.Exec(query, 
		payment.UserID, payment.PlanID, payment.TripayReference, payment.MerchantRef,
		payment.PaymentSelectionType, payment.PaymentMethod, payment.PaymentName,
		payment.CustomerName, payment.CustomerEmail, payment.CustomerPhone,
		payment.CallbackURL, payment.ReturnURL, payment.Amount, payment.FeeMerchant,
		payment.FeeCustomer, payment.TotalFee, payment.AmountReceived, payment.PayCode,
		payment.PayURL, payment.CheckoutURL, payment.Status, payment.ExpiredTime,
		payment.QRString, payment.QRURL, payment.CreatedAt, payment.UpdatedAt,
		payment.PaymentURL, payment.PaymentCode, payment.ExpiredAt)
	if err != nil {
		return 0, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

func (s *PaymentService) getPaymentByReference(reference string) (*models.Payment, error) {
	query := `
		SELECT id, user_id, subscription_id, plan_id, tripay_reference, merchant_ref,
		       payment_selection_type, payment_method, payment_name, customer_name,
		       customer_email, customer_phone, callback_url, return_url, amount,
		       fee_merchant, fee_customer, total_fee, amount_received, pay_code,
		       pay_url, checkout_url, status, expired_time, qr_string, qr_url,
		       paid_at, created_at, updated_at, payment_url, payment_code, expired_at
		FROM payments 
		WHERE tripay_reference = ?
	`

	row := s.db.QueryRow(query, reference)

	var payment models.Payment
	err := row.Scan(
		&payment.ID, &payment.UserID, &payment.SubscriptionID, &payment.PlanID,
		&payment.TripayReference, &payment.MerchantRef, &payment.PaymentSelectionType,
		&payment.PaymentMethod, &payment.PaymentName, &payment.CustomerName,
		&payment.CustomerEmail, &payment.CustomerPhone, &payment.CallbackURL,
		&payment.ReturnURL, &payment.Amount, &payment.FeeMerchant, &payment.FeeCustomer,
		&payment.TotalFee, &payment.AmountReceived, &payment.PayCode, &payment.PayURL,
		&payment.CheckoutURL, &payment.Status, &payment.ExpiredTime, &payment.QRString,
		&payment.QRURL, &payment.PaidAt, &payment.CreatedAt, &payment.UpdatedAt,
		&payment.PaymentURL, &payment.PaymentCode, &payment.ExpiredAt,
	)
	if err != nil {
		return nil, err
	}

	return &payment, nil
}

func (s *PaymentService) updatePayment(payment *models.Payment) error {
	query := `
		UPDATE payments 
		SET status = ?, paid_at = ?, updated_at = ?
		WHERE id = ?
	`

	_, err := s.db.Exec(query, payment.Status, payment.PaidAt, payment.UpdatedAt, payment.ID)
	return err
}

func (s *PaymentService) createSubscription(payment *models.Payment) error {
	// Get plan details for duration
	plan, err := s.getSubscriptionPlan(payment.PlanID)
	if err != nil {
		return err
	}

	// Calculate subscription dates
	startDate := time.Now()
	endDate := startDate.AddDate(0, 0, plan.Duration)

	// Create subscription
	query := `
		INSERT INTO subscriptions (user_id, plan_id, status, start_date, end_date, created_at, updated_at)
		VALUES (?, ?, 'active', ?, ?, ?, ?)
	`

	result, err := s.db.Exec(query, payment.UserID, payment.PlanID, startDate, endDate, time.Now(), time.Now())
	if err != nil {
		return err
	}

	subscriptionID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	// Update payment with subscription ID
	payment.SubscriptionID = new(int)
	*payment.SubscriptionID = int(subscriptionID)

	// Update user's subscription_id
	updateUserQuery := `UPDATE users SET subscription_id = ? WHERE id = ?`
	_, err = s.db.Exec(updateUserQuery, subscriptionID, payment.UserID)
	if err != nil {
		return err
	}

	return nil
}

func parseExpiredAt(expiredTime string) *time.Time {
	if expiredTime == "" {
		return nil
	}

	// Try parsing Unix timestamp
	if timestamp, err := strconv.ParseInt(expiredTime, 10, 64); err == nil {
		t := time.Unix(timestamp, 0)
		return &t
	}

	// Try parsing RFC3339 format
	if t, err := time.Parse(time.RFC3339, expiredTime); err == nil {
		return &t
	}

	return nil
}
