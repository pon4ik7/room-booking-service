package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"test-backend-1-pon4ik7/internal/auth"
	"test-backend-1-pon4ik7/internal/booking"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
	httpmiddleware "test-backend-1-pon4ik7/internal/transport/http/middleware"
)

type bookingRepoStub struct {
	getSlotFn func(ctx context.Context, slotID string) (booking.SlotInfo, error)
	createFn  func(ctx context.Context, slot booking.SlotInfo, input booking.CreateInput) (booking.Booking, error)
	listAllFn func(ctx context.Context, page, pageSize int) ([]booking.Booking, int, error)
	listMyFn  func(ctx context.Context, userID string, now time.Time) ([]booking.Booking, error)
	cancelFn  func(ctx context.Context, bookingID, userID string) (booking.Booking, error)
}

func (r *bookingRepoStub) GetSlotByID(ctx context.Context, slotID string) (booking.SlotInfo, error) {
	return r.getSlotFn(ctx, slotID)
}

func (r *bookingRepoStub) CreateBooking(ctx context.Context, slot booking.SlotInfo, input booking.CreateInput) (booking.Booking, error) {
	return r.createFn(ctx, slot, input)
}

func (r *bookingRepoStub) ListAllBookings(ctx context.Context, page, pageSize int) ([]booking.Booking, int, error) {
	if r.listAllFn == nil {
		return nil, 0, nil
	}
	return r.listAllFn(ctx, page, pageSize)
}

func (r *bookingRepoStub) ListUserFutureBookings(ctx context.Context, userID string, now time.Time) ([]booking.Booking, error) {
	if r.listMyFn == nil {
		return nil, nil
	}
	return r.listMyFn(ctx, userID, now)
}

func (r *bookingRepoStub) CancelBooking(ctx context.Context, bookingID, userID string) (booking.Booking, error) {
	if r.cancelFn == nil {
		return booking.Booking{}, nil
	}
	return r.cancelFn(ctx, bookingID, userID)
}

func TestBookingsHandlerCreateSuccess(t *testing.T) {
	now := time.Now().UTC()
	repo := &bookingRepoStub{
		getSlotFn: func(ctx context.Context, slotID string) (booking.SlotInfo, error) {
			return booking.SlotInfo{ID: slotID, Start: now.Add(time.Hour), End: now.Add(2 * time.Hour)}, nil
		},
		createFn: func(ctx context.Context, slot booking.SlotInfo, input booking.CreateInput) (booking.Booking, error) {
			return booking.Booking{ID: "b1", SlotID: input.SlotID, UserID: input.UserID, Status: booking.StatusActive, CreatedAt: now}, nil
		},
	}
	h := NewBookingsHandler(booking.NewService(repo))

	manager, _ := auth.NewTokenManager("secret", time.Hour)
	token, _ := manager.Generate("22222222-2222-2222-2222-222222222222", auth.UserRole)

	r := chi.NewRouter()
	r.Use(httpmiddleware.AuthRequired(manager))
	r.With(httpmiddleware.RequireRole(auth.UserRole)).Post("/bookings/create", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(`{"slotId":"11111111-1111-1111-1111-111111111111"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("unexpected status: %d", rr.Code)
	}

	var resp dto.BookingResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Booking.UserID != "22222222-2222-2222-2222-222222222222" {
		t.Fatalf("unexpected user id: %s", resp.Booking.UserID)
	}
}

func TestBookingsHandlerCreateConflict(t *testing.T) {
	now := time.Now().UTC()
	repo := &bookingRepoStub{
		getSlotFn: func(ctx context.Context, slotID string) (booking.SlotInfo, error) {
			return booking.SlotInfo{ID: slotID, Start: now.Add(time.Hour), End: now.Add(2 * time.Hour)}, nil
		},
		createFn: func(ctx context.Context, slot booking.SlotInfo, input booking.CreateInput) (booking.Booking, error) {
			return booking.Booking{}, booking.ErrSlotAlreadyBooked
		},
	}
	h := NewBookingsHandler(booking.NewService(repo))

	manager, _ := auth.NewTokenManager("secret", time.Hour)
	token, _ := manager.Generate("22222222-2222-2222-2222-222222222222", auth.UserRole)

	r := chi.NewRouter()
	r.Use(httpmiddleware.AuthRequired(manager))
	r.With(httpmiddleware.RequireRole(auth.UserRole)).Post("/bookings/create", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(`{"slotId":"11111111-1111-1111-1111-111111111111"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusConflict {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestBookingsHandlerCreateInvalidSlotID(t *testing.T) {
	repo := &bookingRepoStub{
		getSlotFn: func(ctx context.Context, slotID string) (booking.SlotInfo, error) { return booking.SlotInfo{}, nil },
		createFn: func(ctx context.Context, slot booking.SlotInfo, input booking.CreateInput) (booking.Booking, error) {
			return booking.Booking{}, nil
		},
	}
	h := NewBookingsHandler(booking.NewService(repo))

	manager, _ := auth.NewTokenManager("secret", time.Hour)
	token, _ := manager.Generate("22222222-2222-2222-2222-222222222222", auth.UserRole)

	r := chi.NewRouter()
	r.Use(httpmiddleware.AuthRequired(manager))
	r.With(httpmiddleware.RequireRole(auth.UserRole)).Post("/bookings/create", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(`{"slotId":"bad"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestBookingsHandlerCreateSlotNotFound(t *testing.T) {
	repo := &bookingRepoStub{
		getSlotFn: func(ctx context.Context, slotID string) (booking.SlotInfo, error) {
			return booking.SlotInfo{}, booking.ErrSlotNotFound
		},
		createFn: func(ctx context.Context, slot booking.SlotInfo, input booking.CreateInput) (booking.Booking, error) {
			return booking.Booking{}, errors.New("should not call")
		},
	}
	h := NewBookingsHandler(booking.NewService(repo))

	manager, _ := auth.NewTokenManager("secret", time.Hour)
	token, _ := manager.Generate("22222222-2222-2222-2222-222222222222", auth.UserRole)

	r := chi.NewRouter()
	r.Use(httpmiddleware.AuthRequired(manager))
	r.With(httpmiddleware.RequireRole(auth.UserRole)).Post("/bookings/create", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(`{"slotId":"11111111-1111-1111-1111-111111111111"}`))
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestBookingsHandlerListAllSuccess(t *testing.T) {
	repo := &bookingRepoStub{
		listAllFn: func(ctx context.Context, page, pageSize int) ([]booking.Booking, int, error) {
			return []booking.Booking{{ID: "b1", SlotID: "s1", UserID: "u1", Status: "active", CreatedAt: time.Now().UTC()}}, 1, nil
		},
	}
	h := NewBookingsHandler(booking.NewService(repo))

	manager, _ := auth.NewTokenManager("secret", time.Hour)
	token, _ := manager.Generate("11111111-1111-1111-1111-111111111111", auth.AdminRole)

	r := chi.NewRouter()
	r.Use(httpmiddleware.AuthRequired(manager))
	r.With(httpmiddleware.RequireRole(auth.AdminRole)).Get("/bookings/list", h.ListAll)

	req := httptest.NewRequest(http.MethodGet, "/bookings/list?page=1&pageSize=20", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestBookingsHandlerMySuccess(t *testing.T) {
	repo := &bookingRepoStub{
		listMyFn: func(ctx context.Context, userID string, now time.Time) ([]booking.Booking, error) {
			return []booking.Booking{{ID: "b1", SlotID: "s1", UserID: userID, Status: "active", CreatedAt: time.Now().UTC()}}, nil
		},
	}
	h := NewBookingsHandler(booking.NewService(repo))

	manager, _ := auth.NewTokenManager("secret", time.Hour)
	token, _ := manager.Generate("33333333-3333-3333-3333-333333333333", auth.UserRole)

	r := chi.NewRouter()
	r.Use(httpmiddleware.AuthRequired(manager))
	r.With(httpmiddleware.RequireRole(auth.UserRole)).Get("/bookings/my", h.My)

	req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestBookingsHandlerCancelIdempotent(t *testing.T) {
	repo := &bookingRepoStub{
		cancelFn: func(ctx context.Context, bookingID, userID string) (booking.Booking, error) {
			return booking.Booking{ID: bookingID, SlotID: "s1", UserID: userID, Status: "cancelled", CreatedAt: time.Now().UTC()}, nil
		},
	}
	h := NewBookingsHandler(booking.NewService(repo))

	manager, _ := auth.NewTokenManager("secret", time.Hour)
	token, _ := manager.Generate("33333333-3333-3333-3333-333333333333", auth.UserRole)

	r := chi.NewRouter()
	r.Use(httpmiddleware.AuthRequired(manager))
	r.With(httpmiddleware.RequireRole(auth.UserRole)).Post("/bookings/{bookingId}/cancel", h.Cancel)

	req := httptest.NewRequest(http.MethodPost, "/bookings/11111111-1111-1111-1111-111111111111/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}
