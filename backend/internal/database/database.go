package database

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

func Initialize(dbPath string) (*sql.DB, error) {
	// Create data directory if it doesn't exist
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	// Open database connection
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, err
	}

	// Create tables
	if err := createTables(db); err != nil {
		return nil, err
	}

	return db, nil
}

func createTables(db *sql.DB) error {
	// Users table
	usersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		email TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		role TEXT DEFAULT 'user',
		subscription_id INTEGER,
		is_active BOOLEAN DEFAULT true,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (subscription_id) REFERENCES subscriptions(id)
	);`

	// Videos table
	videosTable := `
	CREATE TABLE IF NOT EXISTS videos (
		id TEXT PRIMARY KEY,
		user_id INTEGER NOT NULL,
		filename TEXT NOT NULL,
		original_name TEXT NOT NULL,
		file_path TEXT NOT NULL,
		file_size INTEGER NOT NULL,
		duration REAL,
		status TEXT DEFAULT 'uploaded',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);`

	// Streams table
	streamsTable := `
	CREATE TABLE IF NOT EXISTS streams (
		id TEXT PRIMARY KEY,
		video_id TEXT NOT NULL,
		user_id INTEGER NOT NULL,
		youtube_stream_key TEXT,
		status TEXT DEFAULT 'inactive',
		loop_enabled BOOLEAN DEFAULT false,
		started_at DATETIME,
		stopped_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (video_id) REFERENCES videos(id),
		FOREIGN KEY (user_id) REFERENCES users(id)
	);`

	// Stream logs table
	streamLogsTable := `
	CREATE TABLE IF NOT EXISTS stream_logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		stream_id TEXT NOT NULL,
		level TEXT NOT NULL,
		message TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (stream_id) REFERENCES streams(id)
	);`

	// Subscription plans table
	subscriptionPlansTable := `
	CREATE TABLE IF NOT EXISTS subscription_plans (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		price REAL NOT NULL,
		duration INTEGER NOT NULL,
		features TEXT NOT NULL,
		is_active BOOLEAN DEFAULT true,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	// Subscriptions table
	subscriptionsTable := `
	CREATE TABLE IF NOT EXISTS subscriptions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		plan_id INTEGER NOT NULL,
		status TEXT DEFAULT 'active',
		start_date DATETIME NOT NULL,
		end_date DATETIME NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (user_id) REFERENCES users(id),
		FOREIGN KEY (plan_id) REFERENCES subscription_plans(id)
	);`

	// Payments table
	paymentsTable := `
	CREATE TABLE IF NOT EXISTS payments (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		subscription_id INTEGER,
		plan_id INTEGER NOT NULL,
		tripay_reference TEXT UNIQUE NOT NULL,
		merchant_ref TEXT UNIQUE NOT NULL,
		payment_selection_type TEXT NOT NULL DEFAULT 'static',
		payment_method TEXT NOT NULL,
		payment_name TEXT NOT NULL,
		customer_name TEXT NOT NULL,
		customer_email TEXT NOT NULL,
		customer_phone TEXT NOT NULL,
		callback_url TEXT NOT NULL,
		return_url TEXT NOT NULL,
		amount REAL NOT NULL,
		fee_merchant REAL DEFAULT 0,
		fee_customer REAL DEFAULT 0,
		total_fee REAL DEFAULT 0,
		amount_received REAL DEFAULT 0,
		pay_code TEXT,
		pay_url TEXT,
		checkout_url TEXT NOT NULL,
		status TEXT DEFAULT 'UNPAID',
		expired_time INTEGER NOT NULL,
		qr_string TEXT,
		qr_url TEXT,
		paid_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		-- Legacy fields for backward compatibility
		payment_url TEXT,
		payment_code TEXT,
		expired_at DATETIME,
		FOREIGN KEY (user_id) REFERENCES users(id),
		FOREIGN KEY (subscription_id) REFERENCES subscriptions(id),
		FOREIGN KEY (plan_id) REFERENCES subscription_plans(id)
	);`

	tables := []string{subscriptionPlansTable, subscriptionsTable, usersTable, videosTable, streamsTable, streamLogsTable, paymentsTable}

	for _, table := range tables {
		if _, err := db.Exec(table); err != nil {
			return err
		}
	}

	return nil
}
