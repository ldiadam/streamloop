package services

import (
	"database/sql"
	"errors"
	"time"

	"streamloop-backend/internal/config"
	"streamloop-backend/internal/models"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	db  *sql.DB
	cfg *config.Config
}

type Claims struct {
	UserID   int    `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func NewUserService(db *sql.DB, cfg *config.Config) *UserService {
	return &UserService{
		db:  db,
		cfg: cfg,
	}
}

func (us *UserService) Register(username, email, password string) (*models.User, error) {
	// Check if user already exists
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE username = ? OR email = ?)`
	err := us.db.QueryRow(query, username, email).Scan(&exists)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, errors.New("user with this username or email already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Create user
	user := &models.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hashedPassword),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	query = `
		INSERT INTO users (username, email, password_hash, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)
	`

	result, err := us.db.Exec(query, user.Username, user.Email, user.PasswordHash,
		user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	user.ID = int(id)
	return user, nil
}

func (us *UserService) Login(username, password string) (*models.User, string, error) {
	user := &models.User{}
	query := `
		SELECT id, username, email, password_hash, role, subscription_id, is_active, created_at, updated_at
		FROM users
		WHERE username = ?
	`

	err := us.db.QueryRow(query, username).Scan(
		&user.ID, &user.Username, &user.Email, &user.PasswordHash, &user.Role,
		&user.SubscriptionID, &user.IsActive, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, "", errors.New("invalid username or password")
		}
		return nil, "", err
	}

	// Verify password
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, "", errors.New("invalid username or password")
	}

	// Generate JWT token
	token, err := us.GenerateToken(user)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (us *UserService) GenerateToken(user *models.User) (string, error) {
	claims := &Claims{
		UserID:   user.ID,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "streamloop",
			Subject:   user.Username,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(us.cfg.JWTSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (us *UserService) ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(us.cfg.JWTSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

func (us *UserService) GetUserByID(userID int) (*models.User, error) {
	user := &models.User{}
	query := `
		SELECT id, username, email, created_at, updated_at
		FROM users
		WHERE id = ?
	`

	err := us.db.QueryRow(query, userID).Scan(
		&user.ID, &user.Username, &user.Email, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (us *UserService) UpdateUser(userID int, username, email string) (*models.User, error) {
	// Check if username/email is already taken by another user
	var exists bool
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE (username = ? OR email = ?) AND id != ?)`
	err := us.db.QueryRow(query, username, email, userID).Scan(&exists)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, errors.New("username or email already taken")
	}

	// Update user
	query = `UPDATE users SET username = ?, email = ?, updated_at = ? WHERE id = ?`
	_, err = us.db.Exec(query, username, email, time.Now(), userID)
	if err != nil {
		return nil, err
	}

	return us.GetUserByID(userID)
}

func (us *UserService) ChangePassword(userID int, currentPassword, newPassword string) error {
	// Get current password hash
	var passwordHash string
	query := `SELECT password_hash FROM users WHERE id = ?`
	err := us.db.QueryRow(query, userID).Scan(&passwordHash)
	if err != nil {
		return err
	}

	// Verify current password
	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(currentPassword))
	if err != nil {
		return errors.New("current password is incorrect")
	}

	// Hash new password
	newHashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Update password
	query = `UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?`
	_, err = us.db.Exec(query, string(newHashedPassword), time.Now(), userID)
	return err
}
