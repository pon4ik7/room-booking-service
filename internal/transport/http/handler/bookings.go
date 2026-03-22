package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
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

// Create godoc
// @Summary Create booking
// @Description Creates booking for slot. Available for user role only; user_id is taken from JWT.
// @Tags Bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body dto.BookingsCreateRequest true "Booking create payload"
// @Success 201 {object} dto.BookingResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 409 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/create [post]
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
		Booking: toDTOBooking(created, createdAt),
	})
}

// ListAll godoc
// @Summary List all bookings
// @Description Returns paginated list of all bookings. Available for admin role only.
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number (>=1)"
// @Param pageSize query int false "Page size (1..100)"
// @Success 200 {object} dto.BookingsListResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/list [get]
func (h *BookingsHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	page, pageSize, err := dto.ParseAndValidatePagination(r.URL.Query().Get("page"), r.URL.Query().Get("pageSize"))
	if err != nil {
		respond.Error(w, err)
		return
	}

	bookings, total, err := h.service.ListAll(r.Context(), page, pageSize)
	if err != nil {
		respond.Error(w, apierror.Internal("failed to list bookings"))
		return
	}

	items := make([]dto.Booking, 0, len(bookings))
	for _, item := range bookings {
		items = append(items, toDTOBooking(item, stringPtr(item.CreatedAt.UTC().Format(time.RFC3339))))
	}

	respond.JSON(w, http.StatusOK, dto.BookingsListResponse{
		Bookings: items,
		Pagination: dto.Pagination{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	})
}

// My godoc
// @Summary List my future bookings
// @Description Returns only future bookings for current user from JWT.
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} dto.BookingsMyResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/my [get]
func (h *BookingsHandler) My(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		respond.Error(w, apierror.Unauthorized("missing token claims"))
		return
	}

	bookings, err := h.service.ListMyFuture(r.Context(), claims.UserID)
	if err != nil {
		respond.Error(w, apierror.Internal("failed to list user bookings"))
		return
	}

	items := make([]dto.Booking, 0, len(bookings))
	for _, item := range bookings {
		items = append(items, toDTOBooking(item, stringPtr(item.CreatedAt.UTC().Format(time.RFC3339))))
	}

	respond.JSON(w, http.StatusOK, dto.BookingsMyResponse{Bookings: items})
}

// Cancel godoc
// @Summary Cancel booking
// @Description Cancels user's own booking. Operation is idempotent.
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Param bookingId path string true "Booking ID (UUID)"
// @Success 200 {object} dto.BookingResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 401 {object} dto.ErrorResponse
// @Failure 403 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /bookings/{bookingId}/cancel [post]
func (h *BookingsHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		respond.Error(w, apierror.Unauthorized("missing token claims"))
		return
	}

	bookingID := chi.URLParam(r, "bookingId")
	if _, err := uuid.Parse(bookingID); err != nil {
		respond.Error(w, apierror.InvalidRequest("bookingId must be a valid UUID"))
		return
	}

	cancelled, err := h.service.Cancel(r.Context(), bookingID, claims.UserID)
	if err != nil {
		switch {
		case errors.Is(err, booking.ErrBookingNotFound):
			respond.Error(w, apierror.New(http.StatusNotFound, apierror.CodeBookingNotFound, "booking not found"))
		case errors.Is(err, booking.ErrForbidden):
			respond.Error(w, apierror.Forbidden("cannot cancel another user's booking"))
		default:
			respond.Error(w, apierror.Internal("failed to cancel booking"))
		}
		return
	}

	respond.JSON(w, http.StatusOK, dto.BookingResponse{
		Booking: toDTOBooking(cancelled, stringPtr(cancelled.CreatedAt.UTC().Format(time.RFC3339))),
	})
}

func toDTOBooking(source booking.Booking, createdAt *string) dto.Booking {
	return dto.Booking{
		ID:             source.ID,
		SlotID:         source.SlotID,
		UserID:         source.UserID,
		Status:         source.Status,
		ConferenceLink: source.ConferenceLink,
		CreatedAt:      createdAt,
	}
}

func stringPtr(value string) *string {
	return &value
}
