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

	"test-backend-1-pon4ik7/internal/room"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
)

type roomsRepoStub struct {
	createFn func(ctx context.Context, input room.CreateInput) (room.Room, error)
	listFn   func(ctx context.Context) ([]room.Room, error)
}

func (s *roomsRepoStub) Create(ctx context.Context, input room.CreateInput) (room.Room, error) {
	return s.createFn(ctx, input)
}

func (s *roomsRepoStub) List(ctx context.Context) ([]room.Room, error) {
	return s.listFn(ctx)
}

func TestRoomsHandlerCreateSuccess(t *testing.T) {
	repo := &roomsRepoStub{
		createFn: func(ctx context.Context, input room.CreateInput) (room.Room, error) {
			return room.Room{ID: "id-1", Name: input.Name, CreatedAt: time.Now().UTC()}, nil
		},
		listFn: func(ctx context.Context) ([]room.Room, error) { return nil, nil },
	}
	h := NewRoomsHandler(room.NewService(repo))

	req := httptest.NewRequest(http.MethodPost, "/rooms/create", strings.NewReader(`{"name":"Room A"}`))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()

	h.Create(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("unexpected status: %d", rr.Code)
	}

	var resp dto.RoomsCreateResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Room.Name != "Room A" {
		t.Fatalf("unexpected room name: %s", resp.Room.Name)
	}
}

func TestRoomsHandlerCreateValidationError(t *testing.T) {
	repo := &roomsRepoStub{
		createFn: func(ctx context.Context, input room.CreateInput) (room.Room, error) {
			return room.Room{}, nil
		},
		listFn: func(ctx context.Context) ([]room.Room, error) { return nil, nil },
	}
	h := NewRoomsHandler(room.NewService(repo))

	req := httptest.NewRequest(http.MethodPost, "/rooms/create", strings.NewReader(`{"name":"   "}`))
	rr := httptest.NewRecorder()
	h.Create(rr, req)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestRoomsHandlerCreateRepoError(t *testing.T) {
	repo := &roomsRepoStub{
		createFn: func(ctx context.Context, input room.CreateInput) (room.Room, error) {
			return room.Room{}, errors.New("db error")
		},
		listFn: func(ctx context.Context) ([]room.Room, error) { return nil, nil },
	}
	h := NewRoomsHandler(room.NewService(repo))

	req := httptest.NewRequest(http.MethodPost, "/rooms/create", strings.NewReader(`{"name":"Room A"}`))
	rr := httptest.NewRecorder()
	h.Create(rr, req)
	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}

func TestRoomsHandlerListSuccess(t *testing.T) {
	repo := &roomsRepoStub{
		createFn: func(ctx context.Context, input room.CreateInput) (room.Room, error) {
			return room.Room{}, nil
		},
		listFn: func(ctx context.Context) ([]room.Room, error) {
			return []room.Room{{ID: "id-1", Name: "Room A", CreatedAt: time.Now().UTC()}}, nil
		},
	}
	h := NewRoomsHandler(room.NewService(repo))

	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	rr := httptest.NewRecorder()
	h.List(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", rr.Code)
	}

	var resp dto.RoomsListResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp.Rooms) != 1 {
		t.Fatalf("unexpected rooms length: %d", len(resp.Rooms))
	}
}

func TestRoomsHandlerListRepoError(t *testing.T) {
	repo := &roomsRepoStub{
		createFn: func(ctx context.Context, input room.CreateInput) (room.Room, error) {
			return room.Room{}, nil
		},
		listFn: func(ctx context.Context) ([]room.Room, error) {
			return nil, errors.New("db error")
		},
	}
	h := NewRoomsHandler(room.NewService(repo))

	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	rr := httptest.NewRecorder()
	h.List(rr, req)

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
}
