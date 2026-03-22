package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"test-backend-1-pon4ik7/internal/slot"
)

type SlotRepository struct {
	db *sql.DB
}

func NewSlotRepository(db *sql.DB) *SlotRepository {
	return &SlotRepository{db: db}
}

func (r *SlotRepository) RoomExists(ctx context.Context, roomID string) (bool, error) {
	const query = `SELECT 1 FROM rooms WHERE id = $1;`
	var one int
	err := r.db.QueryRowContext(ctx, query, roomID).Scan(&one)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	return false, fmt.Errorf("check room exists: %w", err)
}

func (r *SlotRepository) GetSchedule(ctx context.Context, roomID string) (*slot.ScheduleRule, error) {
	const query = `
SELECT days_of_week::text, to_char(start_time, 'HH24:MI'), to_char(end_time, 'HH24:MI')
FROM schedules
WHERE room_id = $1;
`

	var (
		daysRaw   string
		startTime string
		endTime   string
	)
	err := r.db.QueryRowContext(ctx, query, roomID).Scan(&daysRaw, &startTime, &endTime)
	if err == nil {
		resultDays, parseErr := parseIntArray(daysRaw)
		if parseErr != nil {
			return nil, fmt.Errorf("parse days_of_week: %w", parseErr)
		}
		return &slot.ScheduleRule{DaysOfWeek: resultDays, StartTime: startTime, EndTime: endTime}, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	return nil, fmt.Errorf("get schedule: %w", err)
}

func parseIntArray(value string) ([]int, error) {
	trimmed := strings.TrimSpace(value)
	if trimmed == "{}" {
		return []int{}, nil
	}
	if !strings.HasPrefix(trimmed, "{") || !strings.HasSuffix(trimmed, "}") {
		return nil, fmt.Errorf("unexpected array format: %s", value)
	}

	body := strings.TrimSuffix(strings.TrimPrefix(trimmed, "{"), "}")
	if strings.TrimSpace(body) == "" {
		return []int{}, nil
	}

	parts := strings.Split(body, ",")
	result := make([]int, 0, len(parts))
	for _, part := range parts {
		numberRaw := strings.TrimSpace(part)
		number, err := strconv.Atoi(numberRaw)
		if err != nil {
			return nil, fmt.Errorf("parse int %q: %w", numberRaw, err)
		}
		result = append(result, number)
	}

	return result, nil
}

func (r *SlotRepository) UpsertSlot(ctx context.Context, roomID string, startAt, endAt time.Time) (slot.Slot, error) {
	created := slot.Slot{
		ID:     uuid.NewString(),
		RoomID: roomID,
		Start:  startAt.UTC(),
		End:    endAt.UTC(),
	}

	const query = `
INSERT INTO slots (id, room_id, start_at, end_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (room_id, start_at, end_at)
DO UPDATE SET room_id = EXCLUDED.room_id
RETURNING id, room_id, start_at, end_at;
`

	if err := r.db.QueryRowContext(
		ctx,
		query,
		created.ID,
		created.RoomID,
		created.Start,
		created.End,
	).Scan(&created.ID, &created.RoomID, &created.Start, &created.End); err != nil {
		return slot.Slot{}, fmt.Errorf("upsert slot: %w", err)
	}

	created.Start = created.Start.UTC()
	created.End = created.End.UTC()
	return created, nil
}

func (r *SlotRepository) ListAvailableSlots(ctx context.Context, roomID string, dayStart, dayEnd time.Time) ([]slot.Slot, error) {
	const query = `
SELECT s.id, s.room_id, s.start_at, s.end_at
FROM slots s
LEFT JOIN bookings b
       ON b.slot_id = s.id
      AND b.status = 'active'
WHERE s.room_id = $1
  AND s.start_at >= $2
  AND s.start_at < $3
  AND b.id IS NULL
ORDER BY s.start_at ASC;
`

	rows, err := r.db.QueryContext(ctx, query, roomID, dayStart.UTC(), dayEnd.UTC())
	if err != nil {
		return nil, fmt.Errorf("list available slots: %w", err)
	}
	defer rows.Close()

	result := make([]slot.Slot, 0)
	for rows.Next() {
		var item slot.Slot
		if err := rows.Scan(&item.ID, &item.RoomID, &item.Start, &item.End); err != nil {
			return nil, fmt.Errorf("scan slot: %w", err)
		}
		item.Start = item.Start.UTC()
		item.End = item.End.UTC()
		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate slots: %w", err)
	}

	return result, nil
}
