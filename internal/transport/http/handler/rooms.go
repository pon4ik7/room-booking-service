package handler

import (
	"net/http"
	"strings"
	"time"

	"test-backend-1-pon4ik7/internal/room"
	"test-backend-1-pon4ik7/internal/transport/http/apierror"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
	"test-backend-1-pon4ik7/internal/transport/http/respond"
)

type RoomsHandler struct {
	service *room.Service
}

func NewRoomsHandler(service *room.Service) *RoomsHandler {
	return &RoomsHandler{service: service}
}

// Create godoc
// @Summary Create room
// @Description Creates a room. Available for admin role only.
// @Tags Rooms
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.RoomsCreateRequest true "Room create payload"
// @Success 201 {object} dto.RoomsCreateResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /rooms/create [post]
func (h *RoomsHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.RoomsCreateRequest
	if err := respond.DecodeJSON(r, &req); err != nil {
		respond.Error(w, err)
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		respond.Error(w, apierror.InvalidRequest("name is required"))
		return
	}
	if req.Capacity != nil && *req.Capacity < 1 {
		respond.Error(w, apierror.InvalidRequest("capacity must be >= 1"))
		return
	}

	created, err := h.service.Create(r.Context(), room.CreateInput{
		Name:        req.Name,
		Description: req.Description,
		Capacity:    req.Capacity,
	})
	if err != nil {
		respond.Error(w, apierror.Internal("failed to create room"))
		return
	}

	respond.JSON(w, http.StatusCreated, dto.RoomsCreateResponse{
		Room: mapRoomToDTO(created),
	})
}

// List godoc
// @Summary List rooms
// @Description Returns all rooms available in the system.
// @Tags Rooms
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.RoomsListResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /rooms/list [get]
func (h *RoomsHandler) List(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.service.List(r.Context())
	if err != nil {
		respond.Error(w, apierror.Internal("failed to list rooms"))
		return
	}
	result := make([]dto.Room, 0, len(rooms))
	for _, r := range rooms {
		result = append(result, mapRoomToDTO(r))
	}

	respond.JSON(w, http.StatusOK, dto.RoomsListResponse{Rooms: result})
}

func mapRoomToDTO(r room.Room) dto.Room {
	createdAt := r.CreatedAt.UTC().Format(time.RFC3339)
	return dto.Room{
		ID:          r.ID,
		Name:        r.Name,
		Description: r.Description,
		Capacity:    r.Capacity,
		CreatedAt:   &createdAt,
	}
}
