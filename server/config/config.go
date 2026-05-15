package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	AdminUser   string
	AdminPass   string
	JWTSecret   string
	Port        string

	// Storage
	StorageType         string // "local" | "s3"
	UploadMaxSizeMB     int64
	S3Endpoint          string
	S3Bucket            string
	S3Region            string
	S3AccessKeyID       string
	S3SecretAccessKey   string
	S3PublicURL         string
}

var C *Config

func Load() error {
	if err := godotenv.Load(); err != nil {
		return fmt.Errorf("load .env: %w", err)
	}

	C = &Config{
		DatabaseURL: os.Getenv("DATABASE_URL"),
		AdminUser:   getEnvOrDefault("ADMIN_USER", "admin"),
		AdminPass:   getEnvOrDefault("ADMIN_PASS", ""),
		JWTSecret:   getEnvOrDefault("JWT_SECRET", "mblog-default-secret"),
		Port:        getEnvOrDefault("PORT", "9123"),

		StorageType:       getEnvOrDefault("STORAGE_TYPE", "local"),
		UploadMaxSizeMB:   getEnvInt64("UPLOAD_MAX_SIZE_MB", 10),
		S3Endpoint:        os.Getenv("S3_ENDPOINT"),
		S3Bucket:          os.Getenv("S3_BUCKET"),
		S3Region:          getEnvOrDefault("S3_REGION", "auto"),
		S3AccessKeyID:     os.Getenv("S3_ACCESS_KEY_ID"),
		S3SecretAccessKey: os.Getenv("S3_SECRET_ACCESS_KEY"),
		S3PublicURL:       os.Getenv("S3_PUBLIC_URL"),
	}
	fmt.Printf("默认的配置数据：%v", C)

	if C.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}
	if C.AdminPass == "" {
		return fmt.Errorf("ADMIN_PASS is required")
	}

	return nil
}

func getEnvOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getEnvInt64(key string, defaultVal int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return defaultVal
}
