package handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"test-backend-1-pon4ik7/internal/schedule"
	"test-backend-1-pon4ik7/internal/transport/http/apierror"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
	"test-backend-1-pon4ik7/internal/transport/http/respond"
)

type SchedulesHandler struct {
	service *schedule.Service
}

func NewSchedulesHandler(service *schedule.Service) *SchedulesHandler {
	return &SchedulesHandler{service: service}
}

// Create godoc
// @Summary Create room schedule
// @Description Creates room availability schedule once. Available for admin role only.
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "Room ID (UUID)"
// @Param request body dto.Schedule true "Schedule payload"
// @Success 201 {object} dto.ScheduleCreateResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /rooms/{roomId}/schedule/create [post]
func (h *SchedulesHandler) Create(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "roomId")
	if _, err := uuid.Parse(roomID); err != nil {
		respond.Error(w, apierror.InvalidRequest("roomId must be a valid UUID"))
		return
	}

	var req dto.Schedule
	if err := respond.DecodeJSON(r, &req); err != nil {
		respond.Error(w, err)
		return
	}

	if req.RoomID == "" {
		respond.Error(w, apierror.InvalidRequest("roomId is required in request body"))
		return
	}
	if req.RoomID != roomID {
		respond.Error(w, apierror.InvalidRequest("roomId in body must match path roomId"))
		return
	}
	if err := dto.ValidateDaysOfWeek(req.DaysOfWeek); err != nil {
		respond.Error(w, err)
		return
	}
	if err := dto.ValidateTimeRange(req.StartTime, req.EndTime); err != nil {
		respond.Error(w, err)
		return
	}

	created, err := h.service.Create(r.Context(), schedule.CreateInput{
		RoomID:     roomID,
		DaysOfWeek: req.DaysOfWeek,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
	})
	if err != nil {
		switch {
		case errors.Is(err, schedule.ErrRoomNotFound):
			respond.Error(w, apierror.New(http.StatusNotFound, apierror.CodeRoomNotFound, "room not found"))
		case errors.Is(err, schedule.ErrScheduleExists):
			respond.Error(w, apierror.New(http.StatusConflict, apierror.CodeScheduleExists, "schedule for this room already exists and cannot be changed"))
		default:
			respond.Error(w, apierror.Internal("failed to create schedule"))
		}
		return
	}

	respond.JSON(w, http.StatusCreated, dto.ScheduleCreateResponse{
		Schedule: dto.Schedule{
			ID:         created.ID,
			RoomID:     created.RoomID,
			DaysOfWeek: created.DaysOfWeek,
			StartTime:  created.StartTime,
			EndTime:    created.EndTime,
		},
	})
}
