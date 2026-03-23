// Room Booking Service API.
//
// @title Room Booking Service API
// @version 1.0
// @description API for room booking service test assignment.
// @BasePath /
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "test-backend-1-pon4ik7/docs"
	"test-backend-1-pon4ik7/internal/auth"
	"test-backend-1-pon4ik7/internal/booking"
	"test-backend-1-pon4ik7/internal/config"
	"test-backend-1-pon4ik7/internal/room"
	"test-backend-1-pon4ik7/internal/schedule"
	"test-backend-1-pon4ik7/internal/slot"
	"test-backend-1-pon4ik7/internal/storage/postgres"
	"test-backend-1-pon4ik7/internal/transport/http/apierror"
	httphandler "test-backend-1-pon4ik7/internal/transport/http/handler"
	httpmiddleware "test-backend-1-pon4ik7/internal/transport/http/middleware"
	"test-backend-1-pon4ik7/internal/transport/http/respond"
	"test-backend-1-pon4ik7/internal/user"
)

const defaultJWTLifetime = 24 * time.Hour
const startupTimeout = 10 * time.Second

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	cfg := config.Load()

	tokenManager, err := auth.NewTokenManager(cfg.JWTSecret, defaultJWTLifetime)
	if err != nil {
		logger.Error("jwt initialization failed", "error", err)
		os.Exit(1)
	}

	startupCtx, cancel := context.WithTimeout(context.Background(), startupTimeout)
	defer cancel()

	db, err := postgres.Open(startupCtx, cfg.DatabaseDSN())
	if err != nil {
		logger.Error("postgres initialization failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := postgres.Migrate(startupCtx, db); err != nil {
		logger.Error("postgres migration failed", "error", err)
		os.Exit(1)
	}

	userRepository := postgres.NewUserRepository(db)
	userService := user.NewService(userRepository)
	authHandler := httphandler.NewAuthHandler(tokenManager, userService)
	roomRepository := postgres.NewRoomRepository(db)
	roomService := room.NewService(roomRepository)
	roomsHandler := httphandler.NewRoomsHandler(roomService)
	scheduleRepository := postgres.NewScheduleRepository(db)
	scheduleService := schedule.NewService(scheduleRepository)
	schedulesHandler := httphandler.NewSchedulesHandler(scheduleService)
	slotRepository := postgres.NewSlotRepository(db)
	slotService := slot.NewService(slotRepository)
	slotsHandler := httphandler.NewSlotsHandler(slotService)
	bookingRepository := postgres.NewBookingRepository(db)
	bookingService := booking.NewService(bookingRepository)
	bookingsHandler := httphandler.NewBookingsHandler(bookingService)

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
	r.Get("/swagger/*", httpSwagger.WrapHandler)
	r.Post("/register", authHandler.Register)
	r.Post("/login", authHandler.Login)
	r.Post("/dummyLogin", authHandler.DummyLogin)
	r.Group(func(protected chi.Router) {
		protected.Use(httpmiddleware.AuthRequired(tokenManager))
		protected.Get("/rooms/list", roomsHandler.List)
		protected.Get("/rooms/{roomId}/slots/list", slotsHandler.List)
		protected.With(httpmiddleware.RequireRole(auth.AdminRole)).Get("/bookings/list", bookingsHandler.ListAll)
		protected.With(httpmiddleware.RequireRole(auth.AdminRole)).Post("/rooms/create", roomsHandler.Create)
		protected.With(httpmiddleware.RequireRole(auth.AdminRole)).Post("/rooms/{roomId}/schedule/create", schedulesHandler.Create)
		protected.With(httpmiddleware.RequireRole(auth.UserRole)).Post("/bookings/create", bookingsHandler.Create)
		protected.With(httpmiddleware.RequireRole(auth.UserRole)).Get("/bookings/my", bookingsHandler.My)
		protected.With(httpmiddleware.RequireRole(auth.UserRole)).Post("/bookings/{bookingId}/cancel", bookingsHandler.Cancel)
	})

	port := cfg.HTTPPort

	server := &http.Server{
		Addr:              fmt.Sprintf(":%s", port),
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Info("starting server", "port", port)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}
