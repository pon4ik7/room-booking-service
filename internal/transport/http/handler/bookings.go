package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"test-backend-1-pon4ik7/internal/booking"
	"test-backend-1-pon4ik7/internal/transport/http/apierror"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
	"test-backend-1-pon4ik7/internal/transport/http/middleware"
	"test-backend-1-pon4ik7/internal/transport/http/respond"
)

type BookingsHandler struct {
	service *booking.Service
}

func NewBookingsHandler(service *booking.Service) *BookingsHandler {
	return &BookingsHandler{service: service}
}

func (h *BookingsHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		respond.Error(w, apierror.Unauthorized("missing token claims"))
		return
	}

	var req dto.BookingsCreateRequest
	if err := respond.DecodeJSON(r, &req); err != nil {
		respond.Error(w, err)
		return
	}

	if _, err := uuid.Parse(req.SlotID); err != nil {
		respond.Error(w, apierror.InvalidRequest("slotId must be a valid UUID"))
		return
	}

	created, err := h.service.Create(r.Context(), booking.CreateInput{
		SlotID:               req.SlotID,
		UserID:               claims.UserID,
		CreateConferenceLink: req.CreateConferenceLink,
	})
	if err != nil {
		switch {
		case errors.Is(err, booking.ErrSlotNotFound):
			respond.Error(w, apierror.New(http.StatusNotFound, apierror.CodeSlotNotFound, "slot not found"))
		case errors.Is(err, booking.ErrSlotAlreadyBooked):
			respond.Error(w, apierror.New(http.StatusConflict, apierror.CodeSlotAlreadyBooked, "slot is already booked"))
		case errors.Is(err, booking.ErrSlotInPast):
			respond.Error(w, apierror.InvalidRequest("cannot create booking for a slot in the past"))
		default:
			respond.Error(w, apierror.Internal("failed to create booking"))
		}
		return
	}

	var createdAt *string
	if !created.CreatedAt.IsZero() {
		value := created.CreatedAt.UTC().Format(time.RFC3339)
		createdAt = &value
	}

	respond.JSON(w, http.StatusCreated, dto.BookingResponse{
		Booking: dto.Booking{
			ID:             created.ID,
			SlotID:         created.SlotID,
			UserID:         created.UserID,
			Status:         created.Status,
			ConferenceLink: created.ConferenceLink,
			CreatedAt:      createdAt,
		},
	})
}
