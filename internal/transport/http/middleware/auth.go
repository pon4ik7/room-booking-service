package middleware

import (
	"context"
	"net/http"
	"strings"

	"test-backend-1-pon4ik7/internal/auth"
	"test-backend-1-pon4ik7/internal/transport/http/apierror"
	"test-backend-1-pon4ik7/internal/transport/http/respond"
)

type contextKey string

const claimsContextKey contextKey = "jwt_claims"

func AuthRequired(tokens *auth.TokenManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := extractBearerToken(r.Header.Get("Authorization"))
			if token == "" {
				respond.Error(w, apierror.Unauthorized("missing or invalid authorization header"))
				return
			}

			claims, err := tokens.Parse(token)
			if err != nil {
				respond.Error(w, apierror.Unauthorized("invalid token"))
				return
			}

			ctx := context.WithValue(r.Context(), claimsContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				respond.Error(w, apierror.Unauthorized("missing token claims"))
				return
			}
			if claims.Role != role {
				respond.Error(w, apierror.Forbidden("forbidden"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func ClaimsFromContext(ctx context.Context) (*auth.Claims, bool) {
	claims, ok := ctx.Value(claimsContextKey).(*auth.Claims)
	return claims, ok
}

func extractBearerToken(value string) string {
	const prefix = "Bearer "
	if !strings.HasPrefix(value, prefix) {
		return ""
	}

	token := strings.TrimSpace(strings.TrimPrefix(value, prefix))
	if token == "" {
		return ""
	}

	return token
}
