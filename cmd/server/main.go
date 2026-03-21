package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"test-backend-1-pon4ik7/internal/transport/http/apierror"
	httphandler "test-backend-1-pon4ik7/internal/transport/http/handler"
	httpmiddleware "test-backend-1-pon4ik7/internal/transport/http/middleware"
	"test-backend-1-pon4ik7/internal/transport/http/respond"
)

const defaultHTTPPort = "8080"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	r := chi.NewRouter()
	r.Use(httpmiddleware.Recoverer)
	r.Use(chimiddleware.RequestID)
	r.Use(httpmiddleware.RequestLogger(logger))
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		respond.Error(w, apierror.NotFound("resource not found"))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		respond.Error(w, apierror.InvalidRequest("method not allowed"))
	})

	r.Get("/_info", httphandler.Info)

	port := os.Getenv("PORT")
	if port == "" {
		port = defaultHTTPPort
	}

	server := &http.Server{
		Addr:              fmt.Sprintf(":%s", port),
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Info("starting server", "port", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}
