package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"test-backend-1-pon4ik7/internal/schedule"
)

type ScheduleRepository struct {
	db *sql.DB
}

func NewScheduleRepository(db *sql.DB) *ScheduleRepository {
	return &ScheduleRepository{db: db}
}

func (r *ScheduleRepository) Create(ctx context.Context, input schedule.CreateInput) (schedule.Schedule, error) {
	roomExists, err := r.roomExists(ctx, input.RoomID)
	if err != nil {
		return schedule.Schedule{}, err
	}
	if !roomExists {
		return schedule.Schedule{}, schedule.ErrRoomNotFound
	}

	exists, err := r.scheduleExists(ctx, input.RoomID)
	if err != nil {
		return schedule.Schedule{}, err
	}
	if exists {
		return schedule.Schedule{}, schedule.ErrScheduleExists
	}

	created := schedule.Schedule{
		ID:         uuid.NewString(),
		RoomID:     input.RoomID,
		DaysOfWeek: append([]int(nil), input.DaysOfWeek...),
		StartTime:  input.StartTime,
		EndTime:    input.EndTime,
	}
	daysArray := toPGSmallIntArray(created.DaysOfWeek)

	const query = `
INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time)
VALUES ($1, $2, $3::smallint[], $4, $5)
RETURNING created_at;
`
	if err := r.db.QueryRowContext(
		ctx,
		query,
		created.ID,
		created.RoomID,
		daysArray,
		created.StartTime,
		created.EndTime,
	).Scan(&created.CreatedAt); err != nil {
		if isUniqueViolation(err) {
			return schedule.Schedule{}, schedule.ErrScheduleExists
		}
		if isForeignKeyViolation(err) {
			return schedule.Schedule{}, schedule.ErrRoomNotFound
		}
		return schedule.Schedule{}, fmt.Errorf("insert schedule: %w", err)
	}

	created.CreatedAt = created.CreatedAt.UTC()
	return created, nil
}

func (r *ScheduleRepository) roomExists(ctx context.Context, roomID string) (bool, error) {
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

func (r *ScheduleRepository) scheduleExists(ctx context.Context, roomID string) (bool, error) {
	const query = `SELECT 1 FROM schedules WHERE room_id = $1;`
	var one int
	err := r.db.QueryRowContext(ctx, query, roomID).Scan(&one)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	return false, fmt.Errorf("check schedule exists: %w", err)
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "duplicate key value")
}

func isForeignKeyViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "violates foreign key constraint")
}

func toPGSmallIntArray(days []int) string {
	if len(days) == 0 {
		return "{}"
	}

	parts := make([]string, 0, len(days))
	for _, day := range days {
		parts = append(parts, strconv.Itoa(day))
	}

	return "{" + strings.Join(parts, ",") + "}"
}
