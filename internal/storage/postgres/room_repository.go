package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"test-backend-1-pon4ik7/internal/room"
)

type RoomRepository struct {
	db *sql.DB
}

func NewRoomRepository(db *sql.DB) *RoomRepository {
	return &RoomRepository{db: db}
}

func (r *RoomRepository) Create(ctx context.Context, input room.CreateInput) (room.Room, error) {
	created := room.Room{
		ID:          uuid.NewString(),
		Name:        input.Name,
		Description: input.Description,
		Capacity:    input.Capacity,
	}

	const query = `
INSERT INTO rooms (id, name, description, capacity)
VALUES ($1, $2, $3, $4)
RETURNING created_at;
`

	var description any
	if created.Description != nil {
		description = *created.Description
	}

	var capacity any
	if created.Capacity != nil {
		capacity = *created.Capacity
	}

	if err := r.db.QueryRowContext(
		ctx,
		query,
		created.ID,
		created.Name,
		description,
		capacity,
	).Scan(&created.CreatedAt); err != nil {
		return room.Room{}, fmt.Errorf("insert room: %w", err)
	}

	created.CreatedAt = created.CreatedAt.UTC()
	return created, nil
}

func (r *RoomRepository) List(ctx context.Context) ([]room.Room, error) {
	const query = `
SELECT id, name, description, capacity, created_at
FROM rooms
ORDER BY created_at DESC;
`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query rooms: %w", err)
	}
	defer rows.Close()

	result := make([]room.Room, 0)
	for rows.Next() {
		item, err := scanRoom(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rooms: %w", err)
	}

	return result, nil
}

func scanRoom(scanner interface{ Scan(dest ...any) error }) (room.Room, error) {
	var (
		item        room.Room
		description sql.NullString
		capacity    sql.NullInt64
		createdAt   time.Time
	)

	if err := scanner.Scan(&item.ID, &item.Name, &description, &capacity, &createdAt); err != nil {
		return room.Room{}, fmt.Errorf("scan room: %w", err)
	}

	if description.Valid {
		d := description.String
		item.Description = &d
	}
	if capacity.Valid {
		c := int(capacity.Int64)
		item.Capacity = &c
	}

	item.CreatedAt = createdAt.UTC()
	return item, nil
}
