package database

import (
	"database/sql"
	"log"

	"golang.org/x/crypto/bcrypt"
)

// SeedDatabase creates default data if it doesn't exist
func SeedDatabase(db *sql.DB) error {
	// Check if admin user already exists
	var adminExists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE role = 'admin')`
	err := db.QueryRow(query).Scan(&adminExists)
	if err != nil {
		return err
	}

	// Create default admin user if none exists
	if !adminExists {
		log.Println("Creating default admin user...")

		// Hash default password
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		if err != nil {
			return err
		}

		// Insert admin user
		insertQuery := `
			INSERT INTO users (username, email, password_hash, role, is_active) 
			VALUES (?, ?, ?, 'admin', true)
		`

		_, err = db.Exec(insertQuery, "admin", "admin@streamloop.com", string(hashedPassword))
		if err != nil {
			return err
		}

		log.Println("Default admin user created successfully!")
		log.Println("Username: admin")
		log.Println("Password: admin123")
		log.Println("Email: admin@streamloop.com")
		log.Println("Please change the default password after first login!")
	}

	// Create default subscription plans if none exist
	var plansExist bool
	planQuery := `SELECT EXISTS(SELECT 1 FROM subscription_plans)`
	err = db.QueryRow(planQuery).Scan(&plansExist)
	if err != nil {
		return err
	}

	if !plansExist {
		log.Println("Creating default subscription plans...")

		plans := []struct {
			name        string
			description string
			price       float64
			duration    int
			features    string
		}{
			{
				name:        "Basic",
				description: "Perfect for getting started with video streaming",
				price:       25000,
				duration:    1,
				features:    `["Up to 5 videos", "720p streaming", "Basic analytics", "Email support"]`,
			},
			{
				name:        "Pro",
				description: "Advanced features for content creators",
				price:       250000,
				duration:    1,
				features:    `["Unlimited videos", "1080p streaming", "Advanced analytics", "Priority support", "Custom branding"]`,
			},
			{
				name:        "Enterprise",
				description: "Full-featured solution for businesses",
				price:       499900,
				duration:    1,
				features:    `["Unlimited everything", "4K streaming", "Real-time analytics", "24/7 support", "API access", "White-label solution"]`,
			},
		}

		for _, plan := range plans {
			insertPlanQuery := `
				INSERT INTO subscription_plans (name, description, price, duration, features, is_active) 
				VALUES (?, ?, ?, ?, ?, true)
			`

			_, err = db.Exec(insertPlanQuery, plan.name, plan.description, plan.price, plan.duration, plan.features)
			if err != nil {
				return err
			}
		}

		log.Println("Default subscription plans created successfully!")
	}

	return nil
}
