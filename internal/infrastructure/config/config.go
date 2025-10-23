package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config はアプリケーション設定
type Config struct {
	Environment string
	Port        string
	LogLevel    string

	// データベース設定
	UseDynamoDB   bool
	ContactsTable string
	AWSEndpoint   string
	AWSRegion     string
	SQLiteDBPath  string

	// メール設定
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string
	SMTPTo       string
}

// Load は設定を読み込む
func Load() (*Config, error) {
	// .envファイルの読み込み
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	smtpPort := 587
	if portStr := os.Getenv("SMTP_PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil {
			smtpPort = port
		}
	}

	return &Config{
		Environment: getEnv("ENVIRONMENT", "development"),
		Port:        getEnv("PORT", "8080"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),

		// データベース設定
		UseDynamoDB:   getEnv("USE_DYNAMODB", "false") == "true",
		ContactsTable: getEnv("CONTACTS_TABLE", "dev-contacts"),
		AWSEndpoint:   getEnv("AWS_ENDPOINT_URL", ""),
		AWSRegion:     getEnv("AWS_REGION", "ap-northeast-1"),
		SQLiteDBPath:  getEnv("SQLITE_DB_PATH", "/tmp/contacts.db"),

		// メール設定
		SMTPHost:     getEnv("SMTP_HOST", ""),
		SMTPPort:     smtpPort,
		SMTPUsername: getEnv("SMTP_USERNAME", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		SMTPFrom:     getEnv("SMTP_FROM", ""),
		SMTPTo:       getEnv("SMTP_TO", ""),
	}, nil
}

// getEnv は環境変数を取得（デフォルト値付き）
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
