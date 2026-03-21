package config

import (
	"fmt"
	"net/url"
	"os"
)

const (
	defaultHTTPPort   = "8080"
	defaultJWTSecret  = "dev-jwt-secret"
	defaultDBHost     = "postgres"
	defaultDBPort     = "5432"
	defaultDBName     = "room_booking"
	defaultDBUser     = "room_booking"
	defaultDBPassword = "room_booking"
	defaultDBSSLMode  = "disable"
)

type Config struct {
	HTTPPort   string
	JWTSecret  string
	DBHost     string
	DBPort     string
	DBName     string
	DBUser     string
	DBPassword string
	DBSSLMode  string
}

func Load() Config {
	return Config{
		HTTPPort:   envOrDefault("PORT", defaultHTTPPort),
		JWTSecret:  envOrDefault("JWT_SECRET", defaultJWTSecret),
		DBHost:     envOrDefault("DB_HOST", defaultDBHost),
		DBPort:     envOrDefault("DB_PORT", defaultDBPort),
		DBName:     envOrDefault("DB_NAME", defaultDBName),
		DBUser:     envOrDefault("DB_USER", defaultDBUser),
		DBPassword: envOrDefault("DB_PASSWORD", defaultDBPassword),
		DBSSLMode:  envOrDefault("DB_SSLMODE", defaultDBSSLMode),
	}
}

func (c Config) DatabaseDSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		url.QueryEscape(c.DBUser),
		url.QueryEscape(c.DBPassword),
		c.DBHost,
		c.DBPort,
		c.DBName,
		url.QueryEscape(c.DBSSLMode),
	)
}

func envOrDefault(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
