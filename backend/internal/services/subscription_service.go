package services

import (
	"database/sql"
	"streamloop-backend/internal/models"
)

type SubscriptionService struct {
	db *sql.DB
}

func NewSubscriptionService(db *sql.DB) *SubscriptionService {
	return &SubscriptionService{db: db}
}

// CreateSubscription creates a new subscription
func (s *SubscriptionService) CreateSubscription(subscription *models.Subscription) error {
	query := `
		INSERT INTO subscriptions (user_id, plan_id, status, start_date, end_date, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`
	result, err := s.db.Exec(query, subscription.UserID, subscription.PlanID, subscription.Status,
		subscription.StartDate, subscription.EndDate, subscription.CreatedAt)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	subscription.ID = int(id)
	return nil
}

// GetUserSubscription gets the active subscription for a user
func (s *SubscriptionService) GetUserSubscription(userID int) (*models.Subscription, error) {
	query := `
		SELECT id, user_id, plan_id, status, start_date, end_date, created_at
		FROM subscriptions
		WHERE user_id = ? AND status = 'active'
		ORDER BY created_at DESC
		LIMIT 1
	`
	row := s.db.QueryRow(query, userID)

	var subscription models.Subscription
	err := row.Scan(&subscription.ID, &subscription.UserID, &subscription.PlanID,
		&subscription.Status, &subscription.StartDate, &subscription.EndDate, &subscription.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &subscription, nil
}

// UpdateSubscription updates an existing subscription
func (s *SubscriptionService) UpdateSubscription(subscription *models.Subscription) error {
	query := `
		UPDATE subscriptions
		SET status = ?, end_date = ?
		WHERE id = ?
	`
	_, err := s.db.Exec(query, subscription.Status, subscription.EndDate, subscription.ID)
	return err
}

// GetAllPlans gets all subscription plans
func (s *SubscriptionService) GetAllPlans() ([]models.SubscriptionPlan, error) {
	query := `
		SELECT id, name, description, price, duration, features, is_active, created_at, updated_at
		FROM subscription_plans
		ORDER BY price ASC
	`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var plans []models.SubscriptionPlan
	for rows.Next() {
		var plan models.SubscriptionPlan
		err := rows.Scan(&plan.ID, &plan.Name, &plan.Description, &plan.Price, &plan.Duration, &plan.Features, &plan.IsActive, &plan.CreatedAt, &plan.UpdatedAt)
		if err != nil {
			return nil, err
		}
		plans = append(plans, plan)
	}

	return plans, nil
}

// GetPlanByID gets a subscription plan by ID
func (s *SubscriptionService) GetPlanByID(id int) (*models.SubscriptionPlan, error) {
	query := `
		SELECT id, name, description, price, duration, features, is_active, created_at, updated_at
		FROM subscription_plans
		WHERE id = ?
	`
	row := s.db.QueryRow(query, id)

	var plan models.SubscriptionPlan
	err := row.Scan(&plan.ID, &plan.Name, &plan.Description, &plan.Price, &plan.Duration, &plan.Features, &plan.IsActive, &plan.CreatedAt, &plan.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &plan, nil
}

// CreatePlan creates a new subscription plan
func (s *SubscriptionService) CreatePlan(plan *models.SubscriptionPlan) error {
	query := `
		INSERT INTO subscription_plans (name, price, features, created_at)
		VALUES (?, ?, ?, ?)
	`
	result, err := s.db.Exec(query, plan.Name, plan.Price, plan.Features, plan.CreatedAt)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	plan.ID = int(id)
	return nil
}

// UpdatePlan updates an existing subscription plan
func (s *SubscriptionService) UpdatePlan(plan *models.SubscriptionPlan) error {
	query := `
		UPDATE subscription_plans
		SET name = ?, price = ?, features = ?
		WHERE id = ?
	`
	_, err := s.db.Exec(query, plan.Name, plan.Price, plan.Features, plan.ID)
	return err
}

// DeletePlan deletes a subscription plan
func (s *SubscriptionService) DeletePlan(id int) error {
	query := `DELETE FROM subscription_plans WHERE id = ?`
	_, err := s.db.Exec(query, id)
	return err
}

// GetAllSubscriptions gets all subscriptions (for admin)
func (s *SubscriptionService) GetAllSubscriptions() ([]models.Subscription, error) {
	query := `
		SELECT id, user_id, plan_id, status, start_date, end_date, created_at
		FROM subscriptions
		ORDER BY created_at DESC
	`
	rows, err := s.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var subscriptions []models.Subscription
	for rows.Next() {
		var subscription models.Subscription
		err := rows.Scan(&subscription.ID, &subscription.UserID, &subscription.PlanID,
			&subscription.Status, &subscription.StartDate, &subscription.EndDate, &subscription.CreatedAt)
		if err != nil {
			return nil, err
		}
		subscriptions = append(subscriptions, subscription)
	}

	return subscriptions, nil
}