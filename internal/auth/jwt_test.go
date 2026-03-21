package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestTokenManagerGenerateAndParse(t *testing.T) {
	manager, err := NewTokenManager("secret", time.Hour)
	if err != nil {
		t.Fatalf("create token manager: %v", err)
	}

	token, err := manager.Generate(AdminUserID, AdminRole)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	claims, err := manager.Parse(token)
	if err != nil {
		t.Fatalf("parse token: %v", err)
	}

	if claims.UserID != AdminUserID {
		t.Fatalf("unexpected user_id: got %s, want %s", claims.UserID, AdminUserID)
	}
	if claims.Role != AdminRole {
		t.Fatalf("unexpected role: got %s, want %s", claims.Role, AdminRole)
	}
}

func TestTokenManagerParseRejectsInvalidRoleClaim(t *testing.T) {
	manager, err := NewTokenManager("secret", time.Hour)
	if err != nil {
		t.Fatalf("create token manager: %v", err)
	}

	claims := Claims{
		UserID: AdminUserID,
		Role:   "manager",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	custom := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token, err := custom.SignedString([]byte("secret"))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	if _, err := manager.Parse(token); err == nil {
		t.Fatal("expected parse to fail for invalid role claim")
	}
}

func TestNewTokenManagerValidation(t *testing.T) {
	if _, err := NewTokenManager("", time.Hour); err == nil {
		t.Fatal("expected error for empty secret")
	}
	if _, err := NewTokenManager("secret", 0); err == nil {
		t.Fatal("expected error for non-positive lifetime")
	}
}

func TestTokenManagerParseRejectsInvalidToken(t *testing.T) {
	manager, err := NewTokenManager("secret", time.Hour)
	if err != nil {
		t.Fatalf("create token manager: %v", err)
	}

	if _, err := manager.Parse("not-a-token"); err == nil {
		t.Fatal("expected parse to fail for malformed token")
	}
}

func TestTokenManagerParseRejectsUnexpectedSigningMethod(t *testing.T) {
	manager, err := NewTokenManager("secret", time.Hour)
	if err != nil {
		t.Fatalf("create token manager: %v", err)
	}

	claims := Claims{
		UserID: AdminUserID,
		Role:   AdminRole,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	custom := jwt.NewWithClaims(jwt.SigningMethodHS384, claims)
	token, err := custom.SignedString([]byte("secret"))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	if _, err := manager.Parse(token); err == nil {
		t.Fatal("expected parse to fail for unexpected signing method")
	}
}
