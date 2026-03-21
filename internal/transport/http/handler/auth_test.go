package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"test-backend-1-pon4ik7/internal/auth"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
)

func TestAuthHandlerDummyLoginSuccess(t *testing.T) {
	manager, err := auth.NewTokenManager("secret", time.Hour)
	if err != nil {
		t.Fatalf("create token manager: %v", err)
	}
	h := NewAuthHandler(manager)

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", strings.NewReader(`{"role":"admin"}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.DummyLogin(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: got %d, want %d", rr.Code, http.StatusOK)
	}

	var resp dto.Token
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Token == "" {
		t.Fatal("expected token in response")
	}

	claims, err := manager.Parse(resp.Token)
	if err != nil {
		t.Fatalf("parse returned token: %v", err)
	}
	if claims.Role != auth.AdminRole {
		t.Fatalf("unexpected role in token: got %s", claims.Role)
	}
	if claims.UserID != auth.AdminUserID {
		t.Fatalf("unexpected user_id in token: got %s", claims.UserID)
	}
}

func TestAuthHandlerDummyLoginInvalidRole(t *testing.T) {
	manager, err := auth.NewTokenManager("secret", time.Hour)
	if err != nil {
		t.Fatalf("create token manager: %v", err)
	}
	h := NewAuthHandler(manager)

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", strings.NewReader(`{"role":"guest"}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.DummyLogin(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status: got %d, want %d", rr.Code, http.StatusBadRequest)
	}

	var resp dto.ErrorResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if resp.Error.Code != "INVALID_REQUEST" {
		t.Fatalf("unexpected error code: got %s", resp.Error.Code)
	}
}
