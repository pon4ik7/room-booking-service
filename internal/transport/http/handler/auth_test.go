package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"test-backend-1-pon4ik7/internal/auth"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
	"test-backend-1-pon4ik7/internal/user"
)

type userRepoTestStub struct {
	createFn func(ctx context.Context, input user.CreateInput) (user.User, error)
}

func (s *userRepoTestStub) Create(ctx context.Context, input user.CreateInput) (user.User, error) {
	return s.createFn(ctx, input)
}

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

func TestAuthHandlerRegisterSuccess(t *testing.T) {
	manager, err := auth.NewTokenManager("secret", time.Hour)
	if err != nil {
		t.Fatalf("create token manager: %v", err)
	}

	usersService := user.NewService(&userRepoTestStub{
		createFn: func(_ context.Context, input user.CreateInput) (user.User, error) {
			return user.User{
				ID:        "11111111-1111-1111-1111-111111111111",
				Email:     input.Email,
				Role:      input.Role,
				CreatedAt: time.Date(2026, 3, 22, 10, 0, 0, 0, time.UTC),
			}, nil
		},
	})
	h := NewAuthHandler(manager, usersService)

	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"email":"User@Example.com","password":"secret","role":"user"}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.Register(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("unexpected status: got %d, want %d", rr.Code, http.StatusCreated)
	}

	var resp dto.RegisterResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode register response: %v", err)
	}
	if resp.User.Email != "user@example.com" {
		t.Fatalf("unexpected normalized email: %s", resp.User.Email)
	}
	if resp.User.Role != "user" {
		t.Fatalf("unexpected role: %s", resp.User.Role)
	}
	if resp.User.CreatedAt == nil || *resp.User.CreatedAt == "" {
		t.Fatal("expected createdAt in response")
	}
}

func TestAuthHandlerRegisterDuplicateEmail(t *testing.T) {
	manager, err := auth.NewTokenManager("secret", time.Hour)
	if err != nil {
		t.Fatalf("create token manager: %v", err)
	}

	usersService := user.NewService(&userRepoTestStub{
		createFn: func(_ context.Context, _ user.CreateInput) (user.User, error) {
			return user.User{}, user.ErrEmailAlreadyUsed
		},
	})
	h := NewAuthHandler(manager, usersService)

	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"email":"user@example.com","password":"secret","role":"user"}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.Register(rr, req)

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

func TestAuthHandlerRegisterValidationError(t *testing.T) {
	manager, err := auth.NewTokenManager("secret", time.Hour)
	if err != nil {
		t.Fatalf("create token manager: %v", err)
	}

	usersService := user.NewService(&userRepoTestStub{
		createFn: func(_ context.Context, _ user.CreateInput) (user.User, error) {
			return user.User{}, errors.New("must not be called")
		},
	})
	h := NewAuthHandler(manager, usersService)

	req := httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"email":"invalid","password":"secret","role":"user"}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.Register(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status: got %d, want %d", rr.Code, http.StatusBadRequest)
	}
}
