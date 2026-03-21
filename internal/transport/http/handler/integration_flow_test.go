package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"test-backend-1-pon4ik7/internal/auth"
	"test-backend-1-pon4ik7/internal/booking"
	"test-backend-1-pon4ik7/internal/room"
	"test-backend-1-pon4ik7/internal/schedule"
	"test-backend-1-pon4ik7/internal/slot"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
	httpmiddleware "test-backend-1-pon4ik7/internal/transport/http/middleware"
)

type integrationStore struct {
	mu sync.RWMutex

	rooms map[string]room.Room

	schedules map[string]schedule.Schedule

	slotsByKey map[string]slot.Slot
	slotsByID  map[string]slot.Slot

	bookings     map[string]booking.Booking
	activeBySlot map[string]string
}

func newIntegrationStore() *integrationStore {
	return &integrationStore{
		rooms:        make(map[string]room.Room),
		schedules:    make(map[string]schedule.Schedule),
		slotsByKey:   make(map[string]slot.Slot),
		slotsByID:    make(map[string]slot.Slot),
		bookings:     make(map[string]booking.Booking),
		activeBySlot: make(map[string]string),
	}
}

type roomRepoFake struct{ s *integrationStore }

func (r *roomRepoFake) Create(_ context.Context, input room.CreateInput) (room.Room, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	created := room.Room{
		ID:          uuid.NewString(),
		Name:        input.Name,
		Description: input.Description,
		Capacity:    input.Capacity,
		CreatedAt:   time.Now().UTC(),
	}
	r.s.rooms[created.ID] = created
	return created, nil
}

func (r *roomRepoFake) List(_ context.Context) ([]room.Room, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()

	out := make([]room.Room, 0, len(r.s.rooms))
	for _, item := range r.s.rooms {
		out = append(out, item)
	}
	return out, nil
}

type scheduleRepoFake struct{ s *integrationStore }

func (r *scheduleRepoFake) Create(_ context.Context, input schedule.CreateInput) (schedule.Schedule, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	if _, ok := r.s.rooms[input.RoomID]; !ok {
		return schedule.Schedule{}, schedule.ErrRoomNotFound
	}
	if _, exists := r.s.schedules[input.RoomID]; exists {
		return schedule.Schedule{}, schedule.ErrScheduleExists
	}

	created := schedule.Schedule{
		ID:         uuid.NewString(),
		RoomID:     input.RoomID,
		DaysOfWeek: append([]int(nil), input.DaysOfWeek...),
		StartTime:  input.StartTime,
		EndTime:    input.EndTime,
		CreatedAt:  time.Now().UTC(),
	}
	r.s.schedules[input.RoomID] = created
	return created, nil
}

type slotRepoFake struct{ s *integrationStore }

func (r *slotRepoFake) RoomExists(_ context.Context, roomID string) (bool, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()
	_, ok := r.s.rooms[roomID]
	return ok, nil
}

func (r *slotRepoFake) GetSchedule(_ context.Context, roomID string) (*slot.ScheduleRule, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()

	s, ok := r.s.schedules[roomID]
	if !ok {
		return nil, nil
	}
	return &slot.ScheduleRule{
		DaysOfWeek: append([]int(nil), s.DaysOfWeek...),
		StartTime:  s.StartTime,
		EndTime:    s.EndTime,
	}, nil
}

func (r *slotRepoFake) UpsertSlot(_ context.Context, roomID string, startAt, endAt time.Time) (slot.Slot, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	key := roomID + "|" + startAt.UTC().Format(time.RFC3339) + "|" + endAt.UTC().Format(time.RFC3339)
	if existing, ok := r.s.slotsByKey[key]; ok {
		return existing, nil
	}

	created := slot.Slot{
		ID:     uuid.NewString(),
		RoomID: roomID,
		Start:  startAt.UTC(),
		End:    endAt.UTC(),
	}
	r.s.slotsByKey[key] = created
	r.s.slotsByID[created.ID] = created
	return created, nil
}

func (r *slotRepoFake) ListAvailableSlots(_ context.Context, roomID string, dayStart, dayEnd time.Time) ([]slot.Slot, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()

	out := make([]slot.Slot, 0)
	for _, item := range r.s.slotsByID {
		if item.RoomID != roomID {
			continue
		}
		if item.Start.Before(dayStart) || !item.Start.Before(dayEnd) {
			continue
		}
		if _, booked := r.s.activeBySlot[item.ID]; booked {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

type bookingRepoFake struct{ s *integrationStore }

func (r *bookingRepoFake) GetSlotByID(_ context.Context, slotID string) (booking.SlotInfo, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()

	s, ok := r.s.slotsByID[slotID]
	if !ok {
		return booking.SlotInfo{}, booking.ErrSlotNotFound
	}
	return booking.SlotInfo{ID: s.ID, Start: s.Start, End: s.End}, nil
}

func (r *bookingRepoFake) CreateBooking(_ context.Context, slotInfo booking.SlotInfo, input booking.CreateInput) (booking.Booking, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	if _, exists := r.s.activeBySlot[slotInfo.ID]; exists {
		return booking.Booking{}, booking.ErrSlotAlreadyBooked
	}

	created := booking.Booking{
		ID:        uuid.NewString(),
		SlotID:    slotInfo.ID,
		UserID:    input.UserID,
		Status:    booking.StatusActive,
		CreatedAt: time.Now().UTC(),
	}
	r.s.bookings[created.ID] = created
	r.s.activeBySlot[slotInfo.ID] = created.ID
	return created, nil
}

func (r *bookingRepoFake) ListAllBookings(_ context.Context, page, pageSize int) ([]booking.Booking, int, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()

	all := make([]booking.Booking, 0, len(r.s.bookings))
	for _, item := range r.s.bookings {
		all = append(all, item)
	}

	total := len(all)
	start := (page - 1) * pageSize
	if start >= total {
		return []booking.Booking{}, total, nil
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	return all[start:end], total, nil
}

func (r *bookingRepoFake) ListUserFutureBookings(_ context.Context, userID string, now time.Time) ([]booking.Booking, error) {
	r.s.mu.RLock()
	defer r.s.mu.RUnlock()

	out := make([]booking.Booking, 0)
	for _, item := range r.s.bookings {
		if item.UserID != userID {
			continue
		}
		slotItem, ok := r.s.slotsByID[item.SlotID]
		if !ok {
			continue
		}
		if slotItem.Start.Before(now) {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}

func (r *bookingRepoFake) CancelBooking(_ context.Context, bookingID, userID string) (booking.Booking, error) {
	r.s.mu.Lock()
	defer r.s.mu.Unlock()

	item, ok := r.s.bookings[bookingID]
	if !ok {
		return booking.Booking{}, booking.ErrBookingNotFound
	}
	if item.UserID != userID {
		return booking.Booking{}, booking.ErrForbidden
	}
	if item.Status == "cancelled" {
		return item, nil
	}

	item.Status = "cancelled"
	r.s.bookings[bookingID] = item
	delete(r.s.activeBySlot, item.SlotID)
	return item, nil
}

func setupIntegrationRouter(t *testing.T) (*chi.Mux, *auth.TokenManager) {
	t.Helper()

	store := newIntegrationStore()
	roomService := room.NewService(&roomRepoFake{s: store})
	scheduleService := schedule.NewService(&scheduleRepoFake{s: store})
	slotService := slot.NewService(&slotRepoFake{s: store})
	bookingService := booking.NewService(&bookingRepoFake{s: store})

	tokens, err := auth.NewTokenManager("integration-secret", 24*time.Hour)
	if err != nil {
		t.Fatalf("token manager: %v", err)
	}

	authHandler := NewAuthHandler(tokens)
	roomsHandler := NewRoomsHandler(roomService)
	schedulesHandler := NewSchedulesHandler(scheduleService)
	slotsHandler := NewSlotsHandler(slotService)
	bookingsHandler := NewBookingsHandler(bookingService)

	r := chi.NewRouter()
	r.Post("/dummyLogin", authHandler.DummyLogin)
	r.Group(func(protected chi.Router) {
		protected.Use(httpmiddleware.AuthRequired(tokens))
		protected.Get("/rooms/list", roomsHandler.List)
		protected.Get("/rooms/{roomId}/slots/list", slotsHandler.List)
		protected.With(httpmiddleware.RequireRole(auth.AdminRole)).Post("/rooms/create", roomsHandler.Create)
		protected.With(httpmiddleware.RequireRole(auth.AdminRole)).Post("/rooms/{roomId}/schedule/create", schedulesHandler.Create)
		protected.With(httpmiddleware.RequireRole(auth.UserRole)).Post("/bookings/create", bookingsHandler.Create)
		protected.With(httpmiddleware.RequireRole(auth.UserRole)).Post("/bookings/{bookingId}/cancel", bookingsHandler.Cancel)
	})

	return r, tokens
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

func TestIntegrationCreateRoomScheduleBookingFlow(t *testing.T) {
	r, _ := setupIntegrationRouter(t)

	var adminToken dto.Token
	status := doJSONRequest(t, r, http.MethodPost, "/dummyLogin", "", map[string]any{"role": "admin"}, &adminToken)
	if status != http.StatusOK {
		t.Fatalf("dummyLogin admin status: %d", status)
	}

	var userToken dto.Token
	status = doJSONRequest(t, r, http.MethodPost, "/dummyLogin", "", map[string]any{"role": "user"}, &userToken)
	if status != http.StatusOK {
		t.Fatalf("dummyLogin user status: %d", status)
	}

	var roomResp dto.RoomsCreateResponse
	status = doJSONRequest(t, r, http.MethodPost, "/rooms/create", adminToken.Token, map[string]any{"name": "Room A", "capacity": 6}, &roomResp)
	if status != http.StatusCreated {
		t.Fatalf("rooms/create status: %d", status)
	}

	futureDate := time.Now().UTC().AddDate(0, 0, 1)
	day := int(futureDate.Weekday())
	if day == 0 {
		day = 7
	}

	schedulePath := "/rooms/" + roomResp.Room.ID + "/schedule/create"
	status = doJSONRequest(t, r, http.MethodPost, schedulePath, adminToken.Token, map[string]any{
		"roomId":     roomResp.Room.ID,
		"daysOfWeek": []int{day},
		"startTime":  "09:00",
		"endTime":    "10:00",
	}, nil)
	if status != http.StatusCreated {
		t.Fatalf("schedule/create status: %d", status)
	}

	slotsPath := "/rooms/" + roomResp.Room.ID + "/slots/list?date=" + futureDate.Format("2006-01-02")
	var slotsResp dto.SlotsListResponse
	status = doJSONRequest(t, r, http.MethodGet, slotsPath, userToken.Token, nil, &slotsResp)
	if status != http.StatusOK {
		t.Fatalf("slots/list status: %d", status)
	}
	if len(slotsResp.Slots) == 0 {
		t.Fatal("expected non-empty slots list")
	}

	var bookingResp dto.BookingResponse
	status = doJSONRequest(t, r, http.MethodPost, "/bookings/create", userToken.Token, map[string]any{
		"slotId": slotsResp.Slots[0].ID,
	}, &bookingResp)
	if status != http.StatusCreated {
		t.Fatalf("bookings/create status: %d", status)
	}
	if bookingResp.Booking.Status != "active" {
		t.Fatalf("expected active status, got %s", bookingResp.Booking.Status)
	}
}

func TestIntegrationCancelBookingIdempotent(t *testing.T) {
	r, _ := setupIntegrationRouter(t)

	var adminToken dto.Token
	if status := doJSONRequest(t, r, http.MethodPost, "/dummyLogin", "", map[string]any{"role": "admin"}, &adminToken); status != http.StatusOK {
		t.Fatalf("dummyLogin admin status: %d", status)
	}
	var userToken dto.Token
	if status := doJSONRequest(t, r, http.MethodPost, "/dummyLogin", "", map[string]any{"role": "user"}, &userToken); status != http.StatusOK {
		t.Fatalf("dummyLogin user status: %d", status)
	}

	var roomResp dto.RoomsCreateResponse
	if status := doJSONRequest(t, r, http.MethodPost, "/rooms/create", adminToken.Token, map[string]any{"name": "Room B"}, &roomResp); status != http.StatusCreated {
		t.Fatalf("rooms/create status: %d", status)
	}

	futureDate := time.Now().UTC().AddDate(0, 0, 1)
	day := int(futureDate.Weekday())
	if day == 0 {
		day = 7
	}

	schedulePath := "/rooms/" + roomResp.Room.ID + "/schedule/create"
	if status := doJSONRequest(t, r, http.MethodPost, schedulePath, adminToken.Token, map[string]any{
		"roomId":     roomResp.Room.ID,
		"daysOfWeek": []int{day},
		"startTime":  "10:00",
		"endTime":    "11:00",
	}, nil); status != http.StatusCreated {
		t.Fatalf("schedule/create status: %d", status)
	}

	var slotsResp dto.SlotsListResponse
	slotsPath := "/rooms/" + roomResp.Room.ID + "/slots/list?date=" + futureDate.Format("2006-01-02")
	if status := doJSONRequest(t, r, http.MethodGet, slotsPath, userToken.Token, nil, &slotsResp); status != http.StatusOK {
		t.Fatalf("slots/list status: %d", status)
	}

	var bookingResp dto.BookingResponse
	if status := doJSONRequest(t, r, http.MethodPost, "/bookings/create", userToken.Token, map[string]any{"slotId": slotsResp.Slots[0].ID}, &bookingResp); status != http.StatusCreated {
		t.Fatalf("bookings/create status: %d", status)
	}

	cancelPath := "/bookings/" + bookingResp.Booking.ID + "/cancel"
	var cancelResp dto.BookingResponse
	if status := doJSONRequest(t, r, http.MethodPost, cancelPath, userToken.Token, nil, &cancelResp); status != http.StatusOK {
		t.Fatalf("first cancel status: %d", status)
	}
	if cancelResp.Booking.Status != "cancelled" {
		t.Fatalf("expected cancelled status after first cancel, got %s", cancelResp.Booking.Status)
	}

	if status := doJSONRequest(t, r, http.MethodPost, cancelPath, userToken.Token, nil, &cancelResp); status != http.StatusOK {
		t.Fatalf("second cancel status: %d", status)
	}
	if cancelResp.Booking.Status != "cancelled" {
		t.Fatalf("expected cancelled status after second cancel, got %s", cancelResp.Booking.Status)
	}
}
