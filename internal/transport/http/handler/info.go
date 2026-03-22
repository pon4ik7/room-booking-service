package handler

import "net/http"

// Info godoc
// @Summary Healthcheck
// @Description Returns 200 OK for any request.
// @Tags System
// @Success 200 {string} string "OK"
// @Router /_info [get]
func Info(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}
