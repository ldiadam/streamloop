package config

import (
	"os"
	"path/filepath"
)

type Config struct {
	Port         string
	DatabasePath string
	UploadsPath  string
	JWTSecret    string
	FFmpegPath   string
	YouTubeKey   string
	MaxFileSize  int64
	// Tripay Payment Configuration
	TripayAPIKey       string
	TripayPrivateKey   string
	TripayMerchantCode string
	TripayEnvironment  string // "sandbox" or "production"
}

func Load() *Config {
	// Get current working directory
	cwd, _ := os.Getwd()

	return &Config{
		Port:         getEnv("PORT", "8080"),
		DatabasePath: getEnv("DATABASE_PATH", filepath.Join(cwd, "data", "streamloop.db")),
		UploadsPath:  getEnv("UPLOADS_PATH", filepath.Join(cwd, "uploads")),
		JWTSecret:    getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		FFmpegPath:   getEnv("FFMPEG_PATH", "ffmpeg"),
		YouTubeKey:   getEnv("YOUTUBE_API_KEY", ""),
		MaxFileSize:  getEnvInt64("MAX_FILE_SIZE", 500*1024*1024), // 500MB default
		// Tripay Configuration
		TripayAPIKey:       getEnv("TRIPAY_API_KEY", ""),
		TripayPrivateKey:   getEnv("TRIPAY_PRIVATE_KEY", ""),
		TripayMerchantCode: getEnv("TRIPAY_MERCHANT_CODE", ""),
		TripayEnvironment:  getEnv("TRIPAY_ENVIRONMENT", "sandbox"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt64(key string, defaultValue int64) int64 {
	if value := os.Getenv(key); value != "" {
		// Simple conversion, in production you'd want proper error handling
		if len(value) > 0 {
			return defaultValue
		}
	}
	return defaultValue
}
