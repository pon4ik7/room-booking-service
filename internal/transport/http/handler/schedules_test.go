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

	"test-backend-1-pon4ik7/internal/schedule"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
)

type schedulesRepoStub struct {
	createFn func(ctx context.Context, input schedule.CreateInput) (schedule.Schedule, error)
}

func (s *schedulesRepoStub) Create(ctx context.Context, input schedule.CreateInput) (schedule.Schedule, error) {
	return s.createFn(ctx, input)
}

func TestSchedulesHandlerCreateSuccess(t *testing.T) {
	repo := &schedulesRepoStub{createFn: func(ctx context.Context, input schedule.CreateInput) (schedule.Schedule, error) {
		return schedule.Schedule{
			ID:         "sched-1",
			RoomID:     input.RoomID,
			DaysOfWeek: input.DaysOfWeek,
			StartTime:  input.StartTime,
			EndTime:    input.EndTime,
			CreatedAt:  time.Now().UTC(),
		}, nil
	}}
	h := NewSchedulesHandler(schedule.NewService(repo))

	r := chi.NewRouter()
	r.Post("/rooms/{roomId}/schedule/create", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/rooms/11111111-1111-1111-1111-111111111111/schedule/create", strings.NewReader(`{"roomId":"11111111-1111-1111-1111-111111111111","daysOfWeek":[1,2],"startTime":"09:00","endTime":"11:00"}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("unexpected status: %d", rr.Code)
	}

	var resp dto.ScheduleCreateResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Schedule.RoomID != "11111111-1111-1111-1111-111111111111" {
		t.Fatalf("unexpected room id: %s", resp.Schedule.RoomID)
	}
}

func TestSchedulesHandlerCreateInvalidRoomID(t *testing.T) {
	repo := &schedulesRepoStub{createFn: func(ctx context.Context, input schedule.CreateInput) (schedule.Schedule, error) {
		return schedule.Schedule{}, nil
	}}
	h := NewSchedulesHandler(schedule.NewService(repo))

	r := chi.NewRouter()
	r.Post("/rooms/{roomId}/schedule/create", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/rooms/not-uuid/schedule/create", strings.NewReader(`{"daysOfWeek":[1],"startTime":"09:00","endTime":"10:00"}`))
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestSchedulesHandlerCreateMissingRoomIDInBody(t *testing.T) {
	repo := &schedulesRepoStub{createFn: func(ctx context.Context, input schedule.CreateInput) (schedule.Schedule, error) {
		t.Fatalf("repo.Create must not be called when roomId is missing in body")
		return schedule.Schedule{}, nil
	}}
	h := NewSchedulesHandler(schedule.NewService(repo))

	r := chi.NewRouter()
	r.Post("/rooms/{roomId}/schedule/create", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/rooms/11111111-1111-1111-1111-111111111111/schedule/create", strings.NewReader(`{"daysOfWeek":[1],"startTime":"09:00","endTime":"10:00"}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestSchedulesHandlerCreateRoomNotFound(t *testing.T) {
	repo := &schedulesRepoStub{createFn: func(ctx context.Context, input schedule.CreateInput) (schedule.Schedule, error) {
		return schedule.Schedule{}, schedule.ErrRoomNotFound
	}}
	h := NewSchedulesHandler(schedule.NewService(repo))

	r := chi.NewRouter()
	r.Post("/rooms/{roomId}/schedule/create", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/rooms/11111111-1111-1111-1111-111111111111/schedule/create", strings.NewReader(`{"roomId":"11111111-1111-1111-1111-111111111111","daysOfWeek":[1],"startTime":"09:00","endTime":"10:00"}`))
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestSchedulesHandlerCreateConflict(t *testing.T) {
	repo := &schedulesRepoStub{createFn: func(ctx context.Context, input schedule.CreateInput) (schedule.Schedule, error) {
		return schedule.Schedule{}, schedule.ErrScheduleExists
	}}
	h := NewSchedulesHandler(schedule.NewService(repo))

	r := chi.NewRouter()
	r.Post("/rooms/{roomId}/schedule/create", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/rooms/11111111-1111-1111-1111-111111111111/schedule/create", strings.NewReader(`{"roomId":"11111111-1111-1111-1111-111111111111","daysOfWeek":[1],"startTime":"09:00","endTime":"10:00"}`))
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusConflict {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestSchedulesHandlerCreateInternalError(t *testing.T) {
	repo := &schedulesRepoStub{createFn: func(ctx context.Context, input schedule.CreateInput) (schedule.Schedule, error) {
		return schedule.Schedule{}, errors.New("boom")
	}}
	h := NewSchedulesHandler(schedule.NewService(repo))

	r := chi.NewRouter()
	r.Post("/rooms/{roomId}/schedule/create", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/rooms/11111111-1111-1111-1111-111111111111/schedule/create", strings.NewReader(`{"roomId":"11111111-1111-1111-1111-111111111111","daysOfWeek":[1],"startTime":"09:00","endTime":"10:00"}`))
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}
