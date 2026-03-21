package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_NAME", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_SSLMODE", "")

	cfg := Load()

	if cfg.HTTPPort != "8080" {
		t.Fatalf("unexpected HTTPPort: %s", cfg.HTTPPort)
	}
	if cfg.JWTSecret != "dev-jwt-secret" {
		t.Fatalf("unexpected JWTSecret: %s", cfg.JWTSecret)
	}
	if cfg.DBHost != "postgres" {
		t.Fatalf("unexpected DBHost: %s", cfg.DBHost)
	}
}

func TestDatabaseDSNUsesEscapedValues(t *testing.T) {
	cfg := Config{
		DBHost:     "localhost",
		DBPort:     "5432",
		DBName:     "room_booking",
		DBUser:     "user+name",
		DBPassword: "p@ss",
		DBSSLMode:  "disable",
	}

	dsn := cfg.DatabaseDSN()
	want := "postgres://user%2Bname:p%40ss@localhost:5432/room_booking?sslmode=disable"
	if dsn != want {
		t.Fatalf("unexpected DSN: got %s, want %s", dsn, want)
	}
}
