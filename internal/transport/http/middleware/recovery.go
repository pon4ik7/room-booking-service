package middleware

import (
	"net/http"

	"test-backend-1-pon4ik7/internal/transport/http/apierror"
	"test-backend-1-pon4ik7/internal/transport/http/respond"
)

func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				respond.Error(w, apierror.Internal("internal server error"))
			}
		}()

		next.ServeHTTP(w, r)
	})
}
