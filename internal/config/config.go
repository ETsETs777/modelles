package config

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server      ServerConfig
	Database    DatabaseConfig
	Redis       RedisConfig
	JWT         JWTConfig
	Email       EmailConfig
	Monitoring  MonitoringConfig
	Subscription SubscriptionConfig
	Logging     LoggingConfig
}

type ServerConfig struct {
	Host         string
	Port         int
	Mode         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type DatabaseConfig struct {
	Host             string
	Port             int
	User             string
	Password         string
	DBName           string
	SSLMode          string
	MaxConnections   int
	MaxIdleConnections int
}

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
	PoolSize int
}

type JWTConfig struct {
	Secret           string
	Expiration       time.Duration
	RefreshExpiration time.Duration
}

type EmailConfig struct {
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	From         string
}

type MonitoringConfig struct {
	CheckTimeout   time.Duration
	MaxWorkers     int
	DefaultInterval time.Duration
}

type SubscriptionConfig struct {
	Free  PlanConfig
	Basic PlanConfig
	Pro   PlanConfig
}

type PlanConfig struct {
	Monitors int
	Interval time.Duration
}

type LoggingConfig struct {
	Level  string
	Format string
	Output string
}

var AppConfig *Config

func Load() error {
	// Load .env file if exists
	_ = godotenv.Load()

	config := &Config{}

	// Load from YAML if exists
	if err := loadFromYAML(config); err != nil {
		// If YAML doesn't exist, load from environment
		loadFromEnv(config)
	}

	AppConfig = config
	return nil
}

func loadFromYAML(config *Config) error {
	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "configs/config.yaml"
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}

	return yaml.Unmarshal(data, config)
}

func loadFromEnv(config *Config) {
	// Server
	config.Server.Host = getEnv("SERVER_HOST", "0.0.0.0")
	config.Server.Port = getEnvInt("SERVER_PORT", 8080)
	config.Server.Mode = getEnv("SERVER_MODE", "debug")
	config.Server.ReadTimeout = getEnvDuration("SERVER_READ_TIMEOUT", 10*time.Second)
	config.Server.WriteTimeout = getEnvDuration("SERVER_WRITE_TIMEOUT", 10*time.Second)

	// Database
	config.Database.Host = getEnv("DB_HOST", "localhost")
	config.Database.Port = getEnvInt("DB_PORT", 5432)
	config.Database.User = getEnv("DB_USER", "postgres")
	config.Database.Password = getEnv("DB_PASSWORD", "postgres")
	config.Database.DBName = getEnv("DB_NAME", "gobot_monitoring")
	config.Database.SSLMode = getEnv("DB_SSLMODE", "disable")
	config.Database.MaxConnections = getEnvInt("DB_MAX_CONNECTIONS", 25)
	config.Database.MaxIdleConnections = getEnvInt("DB_MAX_IDLE_CONNECTIONS", 5)

	// Redis
	config.Redis.Host = getEnv("REDIS_HOST", "localhost")
	config.Redis.Port = getEnvInt("REDIS_PORT", 6379)
	config.Redis.Password = getEnv("REDIS_PASSWORD", "")
	config.Redis.DB = getEnvInt("REDIS_DB", 0)
	config.Redis.PoolSize = getEnvInt("REDIS_POOL_SIZE", 10)

	// JWT
	config.JWT.Secret = getEnv("JWT_SECRET", "change-me-in-production")
	config.JWT.Expiration = getEnvDuration("JWT_EXPIRATION", 24*time.Hour)
	config.JWT.RefreshExpiration = getEnvDuration("JWT_REFRESH_EXPIRATION", 168*time.Hour)

	// Email
	config.Email.SMTPHost = getEnv("SMTP_HOST", "smtp.gmail.com")
	config.Email.SMTPPort = getEnvInt("SMTP_PORT", 587)
	config.Email.SMTPUser = getEnv("SMTP_USER", "")
	config.Email.SMTPPassword = getEnv("SMTP_PASSWORD", "")
	config.Email.From = getEnv("SMTP_FROM", "noreply@gobot.com")

	// Monitoring
	config.Monitoring.CheckTimeout = getEnvDuration("CHECK_TIMEOUT", 10*time.Second)
	config.Monitoring.MaxWorkers = getEnvInt("MAX_WORKERS", 50)
	config.Monitoring.DefaultInterval = getEnvDuration("DEFAULT_CHECK_INTERVAL", 5*time.Minute)

	// Subscription
	config.Subscription.Free.Monitors = getEnvInt("FREE_PLAN_MONITORS", 5)
	config.Subscription.Free.Interval = getEnvDuration("FREE_PLAN_INTERVAL", 15*time.Minute)
	config.Subscription.Basic.Monitors = getEnvInt("BASIC_PLAN_MONITORS", 20)
	config.Subscription.Basic.Interval = getEnvDuration("BASIC_PLAN_INTERVAL", 5*time.Minute)
	config.Subscription.Pro.Monitors = getEnvInt("PRO_PLAN_MONITORS", 100)
	config.Subscription.Pro.Interval = getEnvDuration("PRO_PLAN_INTERVAL", 1*time.Minute)

	// Logging
	config.Logging.Level = getEnv("LOG_LEVEL", "info")
	config.Logging.Format = getEnv("LOG_FORMAT", "json")
	config.Logging.Output = getEnv("LOG_OUTPUT", "stdout")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	var result int
	fmt.Sscanf(value, "%d", &result)
	return result
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return defaultValue
	}
	return duration
}

