package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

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

func (r *BookingRepository) ListAllBookings(ctx context.Context, page, pageSize int) ([]booking.Booking, int, error) {
	const countQuery = `SELECT COUNT(*) FROM bookings;`
	var total int
	if err := r.db.QueryRowContext(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count bookings: %w", err)
	}

	offset := (page - 1) * pageSize
	const listQuery = `
SELECT id, slot_id, user_id, status, conference_link, created_at
FROM bookings
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;
`

	rows, err := r.db.QueryContext(ctx, listQuery, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list bookings: %w", err)
	}
	defer rows.Close()

	result := make([]booking.Booking, 0)
	for rows.Next() {
		item, err := scanBooking(rows)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate bookings: %w", err)
	}

	return result, total, nil
}

func (r *BookingRepository) ListUserFutureBookings(ctx context.Context, userID string, now time.Time) ([]booking.Booking, error) {
	const query = `
SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
FROM bookings b
JOIN slots s ON s.id = b.slot_id
WHERE b.user_id = $1
  AND s.start_at >= $2
ORDER BY s.start_at ASC;
`

	rows, err := r.db.QueryContext(ctx, query, userID, now.UTC())
	if err != nil {
		return nil, fmt.Errorf("list user future bookings: %w", err)
	}
	defer rows.Close()

	result := make([]booking.Booking, 0)
	for rows.Next() {
		item, err := scanBooking(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user future bookings: %w", err)
	}

	return result, nil
}

func (r *BookingRepository) CancelBooking(ctx context.Context, bookingID, userID string) (booking.Booking, error) {
	const selectQuery = `
SELECT id, slot_id, user_id, status, conference_link, created_at
FROM bookings
WHERE id = $1;
`

	var (
		current booking.Booking
		link    sql.NullString
	)
	err := r.db.QueryRowContext(ctx, selectQuery, bookingID).Scan(
		&current.ID,
		&current.SlotID,
		&current.UserID,
		&current.Status,
		&link,
		&current.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return booking.Booking{}, booking.ErrBookingNotFound
	}
	if err != nil {
		return booking.Booking{}, fmt.Errorf("get booking: %w", err)
	}
	if link.Valid {
		v := link.String
		current.ConferenceLink = &v
	}
	current.CreatedAt = current.CreatedAt.UTC()

	if current.UserID != userID {
		return booking.Booking{}, booking.ErrForbidden
	}

	if current.Status == "cancelled" {
		return current, nil
	}

	const updateQuery = `
UPDATE bookings
SET status = 'cancelled'
WHERE id = $1
RETURNING status;
`

	if err := r.db.QueryRowContext(ctx, updateQuery, bookingID).Scan(&current.Status); err != nil {
		return booking.Booking{}, fmt.Errorf("cancel booking: %w", err)
	}

	return current, nil
}

func scanBooking(scanner interface{ Scan(dest ...any) error }) (booking.Booking, error) {
	var (
		item booking.Booking
		link sql.NullString
	)

	if err := scanner.Scan(
		&item.ID,
		&item.SlotID,
		&item.UserID,
		&item.Status,
		&link,
		&item.CreatedAt,
	); err != nil {
		return booking.Booking{}, fmt.Errorf("scan booking: %w", err)
	}

	if link.Valid {
		v := link.String
		item.ConferenceLink = &v
	}
	item.CreatedAt = item.CreatedAt.UTC()
	return item, nil
}
