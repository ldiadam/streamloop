package services

import (
	"database/sql"
	"errors"
	"time"

	"streamloop-backend/internal/models"
	"golang.org/x/crypto/bcrypt"
)

type AdminService struct {
	db          *sql.DB
	userService *UserService
}

func NewAdminService(db *sql.DB, userService *UserService) *AdminService {
	return &AdminService{
		db:          db,
		userService: userService,
	}
}

// Admin Authentication
func (s *AdminService) AdminLogin(username, password string) (*models.User, string, error) {
	user, token, err := s.userService.Login(username, password)
	if err != nil {
		return nil, "", err
	}

	if user.Role != "admin" {
		return nil, "", errors.New("access denied: admin privileges required")
	}

	return user, token, nil
}

// User Management
func (s *AdminService) GetAllUsers(limit, offset int) ([]models.User, error) {
	query := `
		SELECT id, username, email, role, subscription_id, is_active, created_at, updated_at 
		FROM users 
		ORDER BY created_at DESC 
		LIMIT ? OFFSET ?
	`

	rows, err := s.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var user models.User
		err := rows.Scan(
			&user.ID,
			&user.Username,
			&user.Email,
			&user.Role,
			&user.SubscriptionID,
			&user.IsActive,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}

func (s *AdminService) CreateUser(req models.CreateUserRequest) (*models.User, error) {
	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Insert user
	query := `
		INSERT INTO users (username, email, password_hash, role, subscription_id, is_active) 
		VALUES (?, ?, ?, ?, ?, true)
	`

	result, err := s.db.Exec(query, req.Username, req.Email, string(hashedPassword), req.Role, req.SubscriptionID)
	if err != nil {
		return nil, err
	}

	userID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return s.userService.GetUserByID(int(userID))
}

func (s *AdminService) UpdateUser(userID int, req models.UpdateUserRequest) (*models.User, error) {
	query := `
		UPDATE users 
		SET username = ?, email = ?, role = ?, subscription_id = ?, is_active = ?, updated_at = CURRENT_TIMESTAMP 
		WHERE id = ?
	`

	_, err := s.db.Exec(query, req.Username, req.Email, req.Role, req.SubscriptionID, req.IsActive, userID)
	if err != nil {
		return nil, err
	}

	return s.userService.GetUserByID(userID)
}

func (s *AdminService) DeleteUser(userID int) error {
	query := `DELETE FROM users WHERE id = ?`
	_, err := s.db.Exec(query, userID)
	return err
}

// Subscription Plan Management
func (s *AdminService) GetAllSubscriptionPlans() ([]models.SubscriptionPlan, error) {
	query := `
		SELECT id, name, description, price, duration, features, is_active, created_at, updated_at 
		FROM subscription_plans 
		ORDER BY created_at DESC
	`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plans []models.SubscriptionPlan
	for rows.Next() {
		var plan models.SubscriptionPlan
		err := rows.Scan(
			&plan.ID,
			&plan.Name,
			&plan.Description,
			&plan.Price,
			&plan.Duration,
			&plan.Features,
			&plan.IsActive,
			&plan.CreatedAt,
			&plan.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}

	return plans, nil
}

func (s *AdminService) CreateSubscriptionPlan(req models.CreateSubscriptionPlanRequest) (*models.SubscriptionPlan, error) {
	query := `
		INSERT INTO subscription_plans (name, description, price, duration, features, is_active) 
		VALUES (?, ?, ?, ?, ?, true)
	`

	result, err := s.db.Exec(query, req.Name, req.Description, req.Price, req.Duration, req.Features)
	if err != nil {
		return nil, err
	}

	planID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return s.GetSubscriptionPlanByID(int(planID))
}

func (s *AdminService) GetSubscriptionPlanByID(planID int) (*models.SubscriptionPlan, error) {
	query := `
		SELECT id, name, description, price, duration, features, is_active, created_at, updated_at 
		FROM subscription_plans 
		WHERE id = ?
	`

	var plan models.SubscriptionPlan
	err := s.db.QueryRow(query, planID).Scan(
		&plan.ID,
		&plan.Name,
		&plan.Description,
		&plan.Price,
		&plan.Duration,
		&plan.Features,
		&plan.IsActive,
		&plan.CreatedAt,
		&plan.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &plan, nil
}

func (s *AdminService) UpdateSubscriptionPlan(planID int, req models.UpdateSubscriptionPlanRequest) (*models.SubscriptionPlan, error) {
	query := `
		UPDATE subscription_plans 
		SET name = ?, description = ?, price = ?, duration = ?, features = ?, is_active = ?, updated_at = CURRENT_TIMESTAMP 
		WHERE id = ?
	`

	_, err := s.db.Exec(query, req.Name, req.Description, req.Price, req.Duration, req.Features, req.IsActive, planID)
	if err != nil {
		return nil, err
	}

	return s.GetSubscriptionPlanByID(planID)
}

func (s *AdminService) DeleteSubscriptionPlan(planID int) error {
	query := `DELETE FROM subscription_plans WHERE id = ?`
	_, err := s.db.Exec(query, planID)
	return err
}

// Dashboard Statistics
func (s *AdminService) GetDashboardStats() (*models.AdminDashboardStats, error) {
	stats := &models.AdminDashboardStats{}

	// Total users
	err := s.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&stats.TotalUsers)
	if err != nil {
		return nil, err
	}

	// Active users
	err = s.db.QueryRow("SELECT COUNT(*) FROM users WHERE is_active = true").Scan(&stats.ActiveUsers)
	if err != nil {
		return nil, err
	}

	// Total streams
	err = s.db.QueryRow("SELECT COUNT(*) FROM streams").Scan(&stats.TotalStreams)
	if err != nil {
		return nil, err
	}

	// Active streams
	err = s.db.QueryRow("SELECT COUNT(*) FROM streams WHERE status = 'active'").Scan(&stats.ActiveStreams)
	if err != nil {
		return nil, err
	}

	// Total videos
	err = s.db.QueryRow("SELECT COUNT(*) FROM videos").Scan(&stats.TotalVideos)
	if err != nil {
		return nil, err
	}

	// Total subscriptions
	err = s.db.QueryRow("SELECT COUNT(*) FROM subscriptions WHERE status = 'active'").Scan(&stats.TotalSubscriptions)
	if err != nil {
		return nil, err
	}

	// Monthly revenue (current month)
	currentMonth := time.Now().Format("2006-01")
	query := `
		SELECT COALESCE(SUM(sp.price), 0) 
		FROM subscriptions s 
		JOIN subscription_plans sp ON s.plan_id = sp.id 
		WHERE s.status = 'active' AND strftime('%Y-%m', s.start_date) = ?
	`
	err = s.db.QueryRow(query, currentMonth).Scan(&stats.MonthlyRevenue)
	if err != nil {
		return nil, err
	}

	return stats, nil
}

// Subscription Management
func (s *AdminService) GetAllSubscriptions(limit, offset int) ([]models.Subscription, error) {
	query := `
		SELECT id, user_id, plan_id, status, start_date, end_date, created_at, updated_at 
		FROM subscriptions 
		ORDER BY created_at DESC 
		LIMIT ? OFFSET ?
	`

	rows, err := s.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subscriptions []models.Subscription
	for rows.Next() {
		var sub models.Subscription
		err := rows.Scan(
			&sub.ID,
			&sub.UserID,
			&sub.PlanID,
			&sub.Status,
			&sub.StartDate,
			&sub.EndDate,
			&sub.CreatedAt,
			&sub.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		subscriptions = append(subscriptions, sub)
	}

	return subscriptions, nil
}

func (s *AdminService) CreateSubscription(userID, planID int, duration int) (*models.Subscription, error) {
	startDate := time.Now()
	endDate := startDate.AddDate(0, duration, 0)

	query := `
		INSERT INTO subscriptions (user_id, plan_id, status, start_date, end_date) 
		VALUES (?, ?, 'active', ?, ?)
	`

	result, err := s.db.Exec(query, userID, planID, startDate, endDate)
	if err != nil {
		return nil, err
	}

	subID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	// Update user's subscription_id
	updateUserQuery := `UPDATE users SET subscription_id = ? WHERE id = ?`
	_, err = s.db.Exec(updateUserQuery, subID, userID)
	if err != nil {
		return nil, err
	}

	return s.GetSubscriptionByID(int(subID))
}

func (s *AdminService) GetSubscriptionByID(subID int) (*models.Subscription, error) {
	query := `
		SELECT id, user_id, plan_id, status, start_date, end_date, created_at, updated_at 
		FROM subscriptions 
		WHERE id = ?
	`

	var sub models.Subscription
	err := s.db.QueryRow(query, subID).Scan(
		&sub.ID,
		&sub.UserID,
		&sub.PlanID,
		&sub.Status,
		&sub.StartDate,
		&sub.EndDate,
		&sub.CreatedAt,
		&sub.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &sub, nil
}

func (s *AdminService) CancelSubscription(subID int) error {
	query := `UPDATE subscriptions SET status = 'cancelled', updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := s.db.Exec(query, subID)
	return err
}