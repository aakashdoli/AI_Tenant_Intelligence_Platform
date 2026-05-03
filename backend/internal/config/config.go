package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Server    ServerConfig
	Database  DatabaseConfig
	Redis     RedisConfig
	JWT       JWTConfig
	AIService AIServiceConfig
	Upload    UploadConfig
}

type ServerConfig struct {
	Port    string
	Mode    string
	Version string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode,
	)
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

func (r RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%s", r.Host, r.Port)
}

type JWTConfig struct {
	Secret          string
	AccessTokenTTL  int
	RefreshTokenTTL int
}

type AIServiceConfig struct {
	BaseURL string
	Timeout int
}

type UploadConfig struct {
	MaxSizeMB   int64
	StoragePath string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	redisDB := mustAtoi(getEnv("REDIS_DB", "0"))
	jwtAccessTTL := mustAtoi(getEnv("JWT_ACCESS_TTL_HOURS", "24"))
	jwtRefreshTTL := mustAtoi(getEnv("JWT_REFRESH_TTL_DAYS", "7"))
	aiTimeout := mustAtoi(getEnv("AI_SERVICE_TIMEOUT_SECONDS", "60"))
	maxUploadMB := int64(mustAtoi(getEnv("UPLOAD_MAX_SIZE_MB", "50")))

	cfg := &Config{
		Server: ServerConfig{
			Port:    getEnv("SERVER_PORT", "8080"),
			Mode:    getEnv("GIN_MODE", "debug"),
			Version: getEnv("API_VERSION", "v1"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("POSTGRES_HOST", "localhost"),
			Port:     getEnv("POSTGRES_PORT", "5432"),
			User:     getEnv("POSTGRES_USER", "tenantiq"),
			Password: getEnv("POSTGRES_PASSWORD", ""),
			Name:     getEnv("POSTGRES_DB", "tenantiq"),
			SSLMode:  getEnv("POSTGRES_SSLMODE", "disable"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       redisDB,
		},
		JWT: JWTConfig{
			Secret:          getEnv("JWT_SECRET", ""),
			AccessTokenTTL:  jwtAccessTTL,
			RefreshTokenTTL: jwtRefreshTTL,
		},
		AIService: AIServiceConfig{
			BaseURL: getEnv("AI_SERVICE_URL", "http://localhost:8000"),
			Timeout: aiTimeout,
		},
		Upload: UploadConfig{
			MaxSizeMB:   maxUploadMB,
			StoragePath: getEnv("UPLOAD_STORAGE_PATH", "./uploads"),
		},
	}

	if cfg.JWT.Secret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required and must not be empty")
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}

func mustAtoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}
