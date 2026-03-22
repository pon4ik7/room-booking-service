package handler

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"test-backend-1-pon4ik7/internal/auth"
	"test-backend-1-pon4ik7/internal/booking"
	"test-backend-1-pon4ik7/internal/room"
	"test-backend-1-pon4ik7/internal/schedule"
	"test-backend-1-pon4ik7/internal/slot"
	"test-backend-1-pon4ik7/internal/storage/postgres"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
	httpmiddleware "test-backend-1-pon4ik7/internal/transport/http/middleware"
	"test-backend-1-pon4ik7/internal/user"
)

func setupIntegrationRouter(t *testing.T) (*chi.Mux, *sql.DB) {
	t.Helper()
	switchToProjectRoot(t)

	db, err := postgres.Open(context.Background(), integrationTestDSN())
	if err != nil {
		if os.Getenv("INTEGRATION_TEST_REQUIRED") == "1" {
			t.Fatalf("postgres is required for integration tests: %v", err)
		}
		t.Skipf("postgres is unavailable for integration tests: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := postgres.Migrate(context.Background(), db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}
	cleanupIntegrationDB(t, db)

	tokens, err := auth.NewTokenManager("integration-secret", 24*time.Hour)
	if err != nil {
		t.Fatalf("token manager: %v", err)
	}

	authHandler := NewAuthHandler(tokens, user.NewService(postgres.NewUserRepository(db)))
	roomsHandler := NewRoomsHandler(room.NewService(postgres.NewRoomRepository(db)))
	schedulesHandler := NewSchedulesHandler(schedule.NewService(postgres.NewScheduleRepository(db)))
	slotsHandler := NewSlotsHandler(slot.NewService(postgres.NewSlotRepository(db)))
	bookingsHandler := NewBookingsHandler(booking.NewService(postgres.NewBookingRepository(db)))

	r := chi.NewRouter()
	r.Get("/_info", Info)
	r.Post("/register", authHandler.Register)
	r.Post("/login", authHandler.Login)
	r.Post("/dummyLogin", authHandler.DummyLogin)
	r.Group(func(protected chi.Router) {
		protected.Use(httpmiddleware.AuthRequired(tokens))
		protected.Get("/rooms/list", roomsHandler.List)
		protected.Get("/rooms/{roomId}/slots/list", slotsHandler.List)
		protected.With(httpmiddleware.RequireRole(auth.AdminRole)).Post("/rooms/create", roomsHandler.Create)
		protected.With(httpmiddleware.RequireRole(auth.AdminRole)).Post("/rooms/{roomId}/schedule/create", schedulesHandler.Create)
		protected.With(httpmiddleware.RequireRole(auth.AdminRole)).Get("/bookings/list", bookingsHandler.ListAll)
		protected.With(httpmiddleware.RequireRole(auth.UserRole)).Post("/bookings/create", bookingsHandler.Create)
		protected.With(httpmiddleware.RequireRole(auth.UserRole)).Get("/bookings/my", bookingsHandler.My)
		protected.With(httpmiddleware.RequireRole(auth.UserRole)).Post("/bookings/{bookingId}/cancel", bookingsHandler.Cancel)
	})

	return r, db
}

func switchToProjectRoot(t *testing.T) {
	t.Helper()

	currentWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve current test file path")
	}

	projectRoot := filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", "..", ".."))
	if err := os.Chdir(projectRoot); err != nil {
		t.Fatalf("chdir to project root: %v", err)
	}

	t.Cleanup(func() {
		_ = os.Chdir(currentWD)
	})
}

func cleanupIntegrationDB(t *testing.T, db *sql.DB) {
	t.Helper()

	_, err := db.ExecContext(context.Background(), `
TRUNCATE TABLE bookings, slots, schedules, rooms, users RESTART IDENTITY CASCADE;
`)
	if err != nil {
		t.Fatalf("truncate tables: %v", err)
	}

	_, err = db.ExecContext(context.Background(), `
INSERT INTO users (id, email, role, password_hash)
VALUES
    ($1, 'dummy-admin@example.local', 'admin', NULL),
    ($2, 'dummy-user@example.local', 'user', NULL)
ON CONFLICT (id) DO NOTHING;
`, auth.AdminUserID, auth.UserUserID)
	if err != nil {
		t.Fatalf("insert fixed users: %v", err)
	}
}

func integrationTestDSN() string {
	if dsn := os.Getenv("INTEGRATION_TEST_DSN"); dsn != "" {
		return dsn
	}

	host := envOr("INTEGRATION_TEST_DB_HOST", "localhost")
	port := envOr("INTEGRATION_TEST_DB_PORT", "5432")
	name := envOr("INTEGRATION_TEST_DB_NAME", "room_booking")
	userName := envOr("INTEGRATION_TEST_DB_USER", "room_booking")
	password := envOr("INTEGRATION_TEST_DB_PASSWORD", "room_booking")
	sslMode := envOr("INTEGRATION_TEST_DB_SSLMODE", "disable")

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s", userName, password, host, port, name, sslMode)
}

func envOr(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func doJSONRequest(t *testing.T, r http.Handler, method, path, token string, body any, out any) int {
	t.Helper()

	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}

	req := httptest.NewRequest(method, path, reader)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if out != nil && rr.Body.Len() > 0 {
		if err := json.Unmarshal(rr.Body.Bytes(), out); err != nil {
			t.Fatalf("decode response: %v", err)
		}
	}

	return rr.Code
}

func issueDummyToken(t *testing.T, r http.Handler, role string) string {
	t.Helper()

	var resp dto.Token
	status := doJSONRequest(t, r, http.MethodPost, "/dummyLogin", "", map[string]any{"role": role}, &resp)
	if status != http.StatusOK {
		t.Fatalf("dummyLogin %s status: %d", role, status)
	}
	if resp.Token == "" {
		t.Fatalf("dummyLogin %s returned empty token", role)
	}
	return resp.Token
}

func createRoomAndSchedule(t *testing.T, r http.Handler, adminToken string) (string, string) {
	t.Helper()

	var roomResp dto.RoomsCreateResponse
	status := doJSONRequest(t, r, http.MethodPost, "/rooms/create", adminToken, map[string]any{
		"name":     "Room A",
		"capacity": 6,
	}, &roomResp)
	if status != http.StatusCreated {
		t.Fatalf("rooms/create status: %d", status)
	}

	futureDate := time.Now().UTC().AddDate(0, 0, 1)
	day := int(futureDate.Weekday())
	if day == 0 {
		day = 7
	}

	status = doJSONRequest(t, r, http.MethodPost, "/rooms/"+roomResp.Room.ID+"/schedule/create", adminToken, map[string]any{
		"roomId":     roomResp.Room.ID,
		"daysOfWeek": []int{day},
		"startTime":  "09:00",
		"endTime":    "10:00",
	}, nil)
	if status != http.StatusCreated {
		t.Fatalf("schedule/create status: %d", status)
	}

	return roomResp.Room.ID, futureDate.Format("2006-01-02")
}

func TestIntegrationCreateRoomScheduleBookingFlow(t *testing.T) {
	r, _ := setupIntegrationRouter(t)

	adminToken := issueDummyToken(t, r, auth.AdminRole)
	userToken := issueDummyToken(t, r, auth.UserRole)
	roomID, date := createRoomAndSchedule(t, r, adminToken)

	var slotsResp dto.SlotsListResponse
	status := doJSONRequest(t, r, http.MethodGet, "/rooms/"+roomID+"/slots/list?date="+date, userToken, nil, &slotsResp)
	if status != http.StatusOK {
		t.Fatalf("slots/list status: %d", status)
	}
	if len(slotsResp.Slots) == 0 {
		t.Fatal("expected non-empty slots list")
	}

	var bookingResp dto.BookingResponse
	status = doJSONRequest(t, r, http.MethodPost, "/bookings/create", userToken, map[string]any{"slotId": slotsResp.Slots[0].ID}, &bookingResp)
	if status != http.StatusCreated {
		t.Fatalf("bookings/create status: %d", status)
	}
	if bookingResp.Booking.Status != "active" {
		t.Fatalf("expected active status, got %s", bookingResp.Booking.Status)
	}
	if bookingResp.Booking.UserID != auth.UserUserID {
		t.Fatalf("expected booking user from token %s, got %s", auth.UserUserID, bookingResp.Booking.UserID)
	}
}

func TestIntegrationCancelBookingIdempotent(t *testing.T) {
	r, _ := setupIntegrationRouter(t)

	adminToken := issueDummyToken(t, r, auth.AdminRole)
	userToken := issueDummyToken(t, r, auth.UserRole)
	roomID, date := createRoomAndSchedule(t, r, adminToken)

	var slotsResp dto.SlotsListResponse
	if status := doJSONRequest(t, r, http.MethodGet, "/rooms/"+roomID+"/slots/list?date="+date, userToken, nil, &slotsResp); status != http.StatusOK {
		t.Fatalf("slots/list status: %d", status)
	}

	var bookingResp dto.BookingResponse
	if status := doJSONRequest(t, r, http.MethodPost, "/bookings/create", userToken, map[string]any{"slotId": slotsResp.Slots[0].ID}, &bookingResp); status != http.StatusCreated {
		t.Fatalf("bookings/create status: %d", status)
	}

	cancelPath := "/bookings/" + bookingResp.Booking.ID + "/cancel"
	var cancelResp dto.BookingResponse
	if status := doJSONRequest(t, r, http.MethodPost, cancelPath, userToken, nil, &cancelResp); status != http.StatusOK {
		t.Fatalf("first cancel status: %d", status)
	}
	if cancelResp.Booking.Status != "cancelled" {
		t.Fatalf("expected cancelled status after first cancel, got %s", cancelResp.Booking.Status)
	}

	if status := doJSONRequest(t, r, http.MethodPost, cancelPath, userToken, nil, &cancelResp); status != http.StatusOK {
		t.Fatalf("second cancel status: %d", status)
	}
	if cancelResp.Booking.Status != "cancelled" {
		t.Fatalf("expected cancelled status after second cancel, got %s", cancelResp.Booking.Status)
	}
}

func TestIntegrationRoomWithoutScheduleReturnsEmptySlots(t *testing.T) {
	r, _ := setupIntegrationRouter(t)

	adminToken := issueDummyToken(t, r, auth.AdminRole)
	userToken := issueDummyToken(t, r, auth.UserRole)

	var roomResp dto.RoomsCreateResponse
	status := doJSONRequest(t, r, http.MethodPost, "/rooms/create", adminToken, map[string]any{
		"name": "Room Without Schedule",
	}, &roomResp)
	if status != http.StatusCreated {
		t.Fatalf("rooms/create status: %d", status)
	}

	date := time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")
	var slotsResp dto.SlotsListResponse
	status = doJSONRequest(t, r, http.MethodGet, "/rooms/"+roomResp.Room.ID+"/slots/list?date="+date, userToken, nil, &slotsResp)
	if status != http.StatusOK {
		t.Fatalf("slots/list status: %d", status)
	}
	if len(slotsResp.Slots) != 0 {
		t.Fatalf("expected empty slots for room without schedule, got %d", len(slotsResp.Slots))
	}
}

func TestIntegrationAdminCannotCreateBooking(t *testing.T) {
	r, _ := setupIntegrationRouter(t)

	adminToken := issueDummyToken(t, r, auth.AdminRole)
	roomID, date := createRoomAndSchedule(t, r, adminToken)

	var slotsResp dto.SlotsListResponse
	if status := doJSONRequest(t, r, http.MethodGet, "/rooms/"+roomID+"/slots/list?date="+date, adminToken, nil, &slotsResp); status != http.StatusOK {
		t.Fatalf("slots/list status: %d", status)
	}
	if len(slotsResp.Slots) == 0 {
		t.Fatal("expected non-empty slots list")
	}

	status := doJSONRequest(t, r, http.MethodPost, "/bookings/create", adminToken, map[string]any{
		"slotId": slotsResp.Slots[0].ID,
	}, nil)
	if status != http.StatusForbidden {
		t.Fatalf("expected 403 for admin booking create, got %d", status)
	}
}

func TestIntegrationBookingInPastRejected(t *testing.T) {
	r, db := setupIntegrationRouter(t)

	adminToken := issueDummyToken(t, r, auth.AdminRole)
	userToken := issueDummyToken(t, r, auth.UserRole)

	var roomResp dto.RoomsCreateResponse
	status := doJSONRequest(t, r, http.MethodPost, "/rooms/create", adminToken, map[string]any{
		"name": "Past Slot Room",
	}, &roomResp)
	if status != http.StatusCreated {
		t.Fatalf("rooms/create status: %d", status)
	}

	pastStart := time.Now().UTC().Add(-2 * time.Hour).Truncate(time.Minute)
	pastEnd := pastStart.Add(30 * time.Minute)
	slotID := "90000000-0000-0000-0000-000000000001"
	_, err := db.ExecContext(context.Background(), `
INSERT INTO slots (id, room_id, start_at, end_at)
VALUES ($1, $2, $3, $4);
`, slotID, roomResp.Room.ID, pastStart, pastEnd)
	if err != nil {
		t.Fatalf("insert past slot: %v", err)
	}

	status = doJSONRequest(t, r, http.MethodPost, "/bookings/create", userToken, map[string]any{
		"slotId": slotID,
	}, nil)
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for past slot booking, got %d", status)
	}
}

func TestIntegrationInfoAlwaysOK(t *testing.T) {
	r, _ := setupIntegrationRouter(t)

	status := doJSONRequest(t, r, http.MethodGet, "/_info", "", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("expected 200 for /_info, got %d", status)
	}
}

func TestIntegrationBookingsMyReturnsOnlyFuture(t *testing.T) {
	r, db := setupIntegrationRouter(t)

	adminToken := issueDummyToken(t, r, auth.AdminRole)
	userToken := issueDummyToken(t, r, auth.UserRole)

	var roomResp dto.RoomsCreateResponse
	status := doJSONRequest(t, r, http.MethodPost, "/rooms/create", adminToken, map[string]any{
		"name": "My Bookings Room",
	}, &roomResp)
	if status != http.StatusCreated {
		t.Fatalf("rooms/create status: %d", status)
	}

	pastStart := time.Now().UTC().Add(-3 * time.Hour).Truncate(time.Minute)
	pastEnd := pastStart.Add(30 * time.Minute)
	futureStart := time.Now().UTC().Add(3 * time.Hour).Truncate(time.Minute)
	futureEnd := futureStart.Add(30 * time.Minute)

	pastSlotID := "90000000-0000-0000-0000-000000000011"
	futureSlotID := "90000000-0000-0000-0000-000000000012"
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO slots (id, room_id, start_at, end_at)
VALUES
	($1, $2, $3, $4),
	($5, $2, $6, $7);
`, pastSlotID, roomResp.Room.ID, pastStart, pastEnd, futureSlotID, futureStart, futureEnd); err != nil {
		t.Fatalf("insert slots: %v", err)
	}

	pastBookingID := "91000000-0000-0000-0000-000000000011"
	futureBookingID := "91000000-0000-0000-0000-000000000012"
	if _, err := db.ExecContext(context.Background(), `
INSERT INTO bookings (id, slot_id, user_id, status)
VALUES
	($1, $2, $3, 'active'),
	($4, $5, $3, 'active');
`, pastBookingID, pastSlotID, auth.UserUserID, futureBookingID, futureSlotID); err != nil {
		t.Fatalf("insert bookings: %v", err)
	}

	var myResp dto.BookingsMyResponse
	status = doJSONRequest(t, r, http.MethodGet, "/bookings/my", userToken, nil, &myResp)
	if status != http.StatusOK {
		t.Fatalf("bookings/my status: %d", status)
	}
	if len(myResp.Bookings) != 1 {
		t.Fatalf("expected only future booking, got %d records", len(myResp.Bookings))
	}
	if myResp.Bookings[0].ID != futureBookingID {
		t.Fatalf("expected future booking id %s, got %s", futureBookingID, myResp.Bookings[0].ID)
	}
}
