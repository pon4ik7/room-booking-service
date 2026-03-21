package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"test-backend-1-pon4ik7/internal/auth"
)

func TestAuthRequiredSuccess(t *testing.T) {
	manager, err := auth.NewTokenManager("secret", time.Hour)
	if err != nil {
		t.Fatalf("new token manager: %v", err)
	}
	token, err := manager.Generate(auth.UserUserID, auth.UserRole)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	called := false
	h := AuthRequired(manager)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		claims, ok := ClaimsFromContext(r.Context())
		if !ok {
			t.Fatal("claims not found in context")
		}
		if claims.Role != auth.UserRole {
			t.Fatalf("unexpected role: %s", claims.Role)
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()

	h.ServeHTTP(rr, req)

	if !called {
		t.Fatal("expected next handler to be called")
	}
	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestAuthRequiredMissingToken(t *testing.T) {
	manager, _ := auth.NewTokenManager("secret", time.Hour)
	h := AuthRequired(manager)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestRequireRole(t *testing.T) {
	middleware := RequireRole(auth.AdminRole)

	okReq := httptest.NewRequest(http.MethodGet, "/", nil)
	okReq = okReq.WithContext(context.WithValue(okReq.Context(), claimsContextKey, &auth.Claims{
		UserID: auth.AdminUserID,
		Role:   auth.AdminRole,
	}))
	okRR := httptest.NewRecorder()
	middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(okRR, okReq)
	if okRR.Code != http.StatusOK {
		t.Fatalf("unexpected status for admin: %d", okRR.Code)
	}

	forbiddenReq := httptest.NewRequest(http.MethodGet, "/", nil)
	forbiddenReq = forbiddenReq.WithContext(context.WithValue(forbiddenReq.Context(), claimsContextKey, &auth.Claims{
		UserID: auth.UserUserID,
		Role:   auth.UserRole,
	}))
	forbiddenRR := httptest.NewRecorder()
	middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})).ServeHTTP(forbiddenRR, forbiddenReq)
	if forbiddenRR.Code != http.StatusForbidden {
		t.Fatalf("unexpected status for user: %d", forbiddenRR.Code)
	}
}

func TestRequireRoleMissingClaims(t *testing.T) {
	h := RequireRole(auth.AdminRole)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestExtractBearerToken(t *testing.T) {
	if token := extractBearerToken("Bearer abc"); token != "abc" {
		t.Fatalf("unexpected token: %q", token)
	}
	if token := extractBearerToken("Basic abc"); token != "" {
		t.Fatalf("expected empty token, got %q", token)
	}
}
