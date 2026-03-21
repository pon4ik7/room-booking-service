package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"test-backend-1-pon4ik7/internal/auth"
	"test-backend-1-pon4ik7/internal/room"
	"test-backend-1-pon4ik7/internal/transport/http/apierror"
	httphandler "test-backend-1-pon4ik7/internal/transport/http/handler"
	httpmiddleware "test-backend-1-pon4ik7/internal/transport/http/middleware"
	"test-backend-1-pon4ik7/internal/transport/http/respond"
)

const defaultHTTPPort = "8080"
const defaultJWTSecret = "dev-jwt-secret"
const defaultJWTLifetime = 24 * time.Hour

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = defaultJWTSecret
	}

	tokenManager, err := auth.NewTokenManager(jwtSecret, defaultJWTLifetime)
	if err != nil {
		logger.Error("jwt initialization failed", "error", err)
		os.Exit(1)
	}
	authHandler := httphandler.NewAuthHandler(tokenManager)
	roomService := room.NewService()
	roomsHandler := httphandler.NewRoomsHandler(roomService)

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
	r.Post("/dummyLogin", authHandler.DummyLogin)
	r.Group(func(protected chi.Router) {
		protected.Use(httpmiddleware.AuthRequired(tokenManager))
		protected.Get("/rooms/list", roomsHandler.List)
		protected.With(httpmiddleware.RequireRole(auth.AdminRole)).Post("/rooms/create", roomsHandler.Create)
	})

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
