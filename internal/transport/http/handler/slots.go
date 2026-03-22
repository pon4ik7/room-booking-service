package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"test-backend-1-pon4ik7/internal/slot"
	"test-backend-1-pon4ik7/internal/transport/http/apierror"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
	"test-backend-1-pon4ik7/internal/transport/http/respond"
)

type SlotsHandler struct {
	service *slot.Service
}

func NewSlotsHandler(service *slot.Service) *SlotsHandler {
	return &SlotsHandler{service: service}
}

// List godoc
// @Summary List available slots for room and date
// @Description Returns available slots for a room on a specified UTC date.
// @Tags Slots
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "Room ID (UUID)"
// @Param date query string true "Date in format YYYY-MM-DD"
// @Success 200 {object} dto.SlotsListResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /rooms/{roomId}/slots/list [get]
func (h *SlotsHandler) List(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "roomId")
	if _, err := uuid.Parse(roomID); err != nil {
		respond.Error(w, apierror.InvalidRequest("roomId must be a valid UUID"))
		return
	}

	date, err := dto.ParseAndValidateDate(r.URL.Query().Get("date"))
	if err != nil {
		respond.Error(w, err)
		return
	}

	slots, err := h.service.ListAvailableByDate(r.Context(), roomID, date)
	if err != nil {
		switch {
		case errors.Is(err, slot.ErrRoomNotFound):
			respond.Error(w, apierror.New(http.StatusNotFound, apierror.CodeRoomNotFound, "room not found"))
		default:
			respond.Error(w, apierror.Internal("failed to list available slots"))
		}
		return
	}

	responseItems := make([]dto.Slot, 0, len(slots))
	for _, item := range slots {
		responseItems = append(responseItems, dto.Slot{
			ID:     item.ID,
			RoomID: item.RoomID,
			Start:  item.Start.UTC().Format(time.RFC3339),
			End:    item.End.UTC().Format(time.RFC3339),
		})
	}

	respond.JSON(w, http.StatusOK, dto.SlotsListResponse{Slots: responseItems})
}
