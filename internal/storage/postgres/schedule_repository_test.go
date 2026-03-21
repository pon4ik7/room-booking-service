package postgres

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"test-backend-1-pon4ik7/internal/schedule"
)

func TestScheduleRepositoryCreateSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewScheduleRepository(db)
	roomID := "11111111-1111-1111-1111-111111111111"
	mock.ExpectQuery(`SELECT 1 FROM rooms`).WithArgs(roomID).WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))
	mock.ExpectQuery(`SELECT 1 FROM schedules`).WithArgs(roomID).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`INSERT INTO schedules`).
		WithArgs(sqlmock.AnyArg(), roomID, "{1,2}", "09:00", "11:00").
		WillReturnRows(sqlmock.NewRows([]string{"created_at"}).AddRow(time.Now().UTC()))

	_, err = repo.Create(context.Background(), schedule.CreateInput{RoomID: roomID, DaysOfWeek: []int{1, 2}, StartTime: "09:00", EndTime: "11:00"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
}

func TestScheduleRepositoryCreateRoomNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewScheduleRepository(db)
	roomID := "11111111-1111-1111-1111-111111111111"
	mock.ExpectQuery(`SELECT 1 FROM rooms`).WithArgs(roomID).WillReturnError(sql.ErrNoRows)

	_, err = repo.Create(context.Background(), schedule.CreateInput{RoomID: roomID, DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "10:00"})
	if !errors.Is(err, schedule.ErrRoomNotFound) {
		t.Fatalf("expected ErrRoomNotFound, got %v", err)
	}
}

func TestScheduleRepositoryCreateScheduleExists(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewScheduleRepository(db)
	roomID := "11111111-1111-1111-1111-111111111111"
	mock.ExpectQuery(`SELECT 1 FROM rooms`).WithArgs(roomID).WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))
	mock.ExpectQuery(`SELECT 1 FROM schedules`).WithArgs(roomID).WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))

	_, err = repo.Create(context.Background(), schedule.CreateInput{RoomID: roomID, DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "10:00"})
	if !errors.Is(err, schedule.ErrScheduleExists) {
		t.Fatalf("expected ErrScheduleExists, got %v", err)
	}
}
