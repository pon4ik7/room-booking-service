package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"test-backend-1-pon4ik7/internal/slot"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
)

type slotsRepoStub struct {
	roomExists bool
	schedule   *slot.ScheduleRule
	slots      []slot.Slot
}

func (s *slotsRepoStub) RoomExists(ctx context.Context, roomID string) (bool, error) {
	return s.roomExists, nil
}
func (s *slotsRepoStub) GetSchedule(ctx context.Context, roomID string) (*slot.ScheduleRule, error) {
	return s.schedule, nil
}
func (s *slotsRepoStub) UpsertSlot(ctx context.Context, roomID string, startAt, endAt time.Time) (slot.Slot, error) {
	return slot.Slot{ID: "generated", RoomID: roomID, Start: startAt, End: endAt}, nil
}
func (s *slotsRepoStub) ListAvailableSlots(ctx context.Context, roomID string, dayStart, dayEnd time.Time) ([]slot.Slot, error) {
	return s.slots, nil
}

func TestSlotsHandlerListSuccess(t *testing.T) {
	repo := &slotsRepoStub{
		roomExists: true,
		schedule:   &slot.ScheduleRule{DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "10:00"},
		slots: []slot.Slot{{
			ID:     "slot-1",
			RoomID: "11111111-1111-1111-1111-111111111111",
			Start:  time.Date(2026, 3, 23, 9, 0, 0, 0, time.UTC),
			End:    time.Date(2026, 3, 23, 9, 30, 0, 0, time.UTC),
		}},
	}
	h := NewSlotsHandler(slot.NewService(repo))

	r := chi.NewRouter()
	r.Get("/rooms/{roomId}/slots/list", h.List)

	req := httptest.NewRequest(http.MethodGet, "/rooms/11111111-1111-1111-1111-111111111111/slots/list?date=2026-03-23", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}

	var resp dto.SlotsListResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp.Slots) != 1 {
		t.Fatalf("expected 1 slot, got %d", len(resp.Slots))
	}
}

func TestSlotsHandlerListMissingDate(t *testing.T) {
	repo := &slotsRepoStub{roomExists: true}
	h := NewSlotsHandler(slot.NewService(repo))

	r := chi.NewRouter()
	r.Get("/rooms/{roomId}/slots/list", h.List)

	req := httptest.NewRequest(http.MethodGet, "/rooms/11111111-1111-1111-1111-111111111111/slots/list", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestSlotsHandlerListRoomNotFound(t *testing.T) {
	repo := &slotsRepoStub{roomExists: false}
	h := NewSlotsHandler(slot.NewService(repo))

	r := chi.NewRouter()
	r.Get("/rooms/{roomId}/slots/list", h.List)

	req := httptest.NewRequest(http.MethodGet, "/rooms/11111111-1111-1111-1111-111111111111/slots/list?date=2026-03-23", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestSlotsHandlerListInvalidRoomID(t *testing.T) {
	repo := &slotsRepoStub{roomExists: true}
	h := NewSlotsHandler(slot.NewService(repo))

	r := chi.NewRouter()
	r.Get("/rooms/{roomId}/slots/list", h.List)

	req := httptest.NewRequest(http.MethodGet, "/rooms/invalid/slots/list?date=2026-03-23", strings.NewReader(""))
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}
