package handler

import "net/http"

func Info(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}
