package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"test-backend-1-pon4ik7/internal/booking"
)

type BookingRepository struct {
	db *sql.DB
}

func NewBookingRepository(db *sql.DB) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) GetSlotByID(ctx context.Context, slotID string) (booking.SlotInfo, error) {
	const query = `
SELECT id, start_at, end_at
FROM slots
WHERE id = $1;
`

	var slot booking.SlotInfo
	err := r.db.QueryRowContext(ctx, query, slotID).Scan(&slot.ID, &slot.Start, &slot.End)
	if err == nil {
		slot.Start = slot.Start.UTC()
		slot.End = slot.End.UTC()
		return slot, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return booking.SlotInfo{}, booking.ErrSlotNotFound
	}

	return booking.SlotInfo{}, fmt.Errorf("get slot by id: %w", err)
}

func (r *BookingRepository) CreateBooking(ctx context.Context, slot booking.SlotInfo, input booking.CreateInput) (booking.Booking, error) {
	created := booking.Booking{
		ID:     uuid.NewString(),
		SlotID: slot.ID,
		UserID: input.UserID,
		Status: booking.StatusActive,
	}
	if input.CreateConferenceLink {
		link := fmt.Sprintf("https://conference.local/%s", created.ID)
		created.ConferenceLink = &link
	}

	const query = `
INSERT INTO bookings (id, slot_id, user_id, status, conference_link)
VALUES ($1, $2, $3, $4, $5)
RETURNING created_at;
`

	var conference any
	if created.ConferenceLink != nil {
		conference = *created.ConferenceLink
	}

	err := r.db.QueryRowContext(
		ctx,
		query,
		created.ID,
		created.SlotID,
		created.UserID,
		created.Status,
		conference,
	).Scan(&created.CreatedAt)
	if err == nil {
		created.CreatedAt = created.CreatedAt.UTC()
		return created, nil
	}

	if strings.Contains(err.Error(), "uq_bookings_slot_active") || strings.Contains(err.Error(), "duplicate key value") {
		return booking.Booking{}, booking.ErrSlotAlreadyBooked
	}

	return booking.Booking{}, fmt.Errorf("insert booking: %w", err)
}
