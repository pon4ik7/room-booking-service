package postgres

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestSlotRepositoryRoomExists(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewSlotRepository(db)
	roomID := "11111111-1111-1111-1111-111111111111"
	mock.ExpectQuery(`SELECT 1 FROM rooms`).WithArgs(roomID).WillReturnRows(sqlmock.NewRows([]string{"one"}).AddRow(1))

	exists, err := repo.RoomExists(context.Background(), roomID)
	if err != nil {
		t.Fatalf("room exists: %v", err)
	}
	if !exists {
		t.Fatal("expected exists=true")
	}
}

func TestSlotRepositoryGetScheduleNoRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewSlotRepository(db)
	roomID := "11111111-1111-1111-1111-111111111111"
	mock.ExpectQuery(`SELECT days_of_week`).WithArgs(roomID).WillReturnError(sql.ErrNoRows)

	rule, err := repo.GetSchedule(context.Background(), roomID)
	if err != nil {
		t.Fatalf("get schedule: %v", err)
	}
	if rule != nil {
		t.Fatal("expected nil schedule")
	}
}

func TestSlotRepositoryGetScheduleSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewSlotRepository(db)
	roomID := "11111111-1111-1111-1111-111111111111"
	mock.ExpectQuery(`SELECT days_of_week::text`).
		WithArgs(roomID).
		WillReturnRows(sqlmock.NewRows([]string{"days_of_week", "start_time", "end_time"}).AddRow("{1,2,5}", "09:00", "18:00"))

	rule, err := repo.GetSchedule(context.Background(), roomID)
	if err != nil {
		t.Fatalf("get schedule: %v", err)
	}
	if rule == nil {
		t.Fatal("expected non-nil schedule")
	}
	if len(rule.DaysOfWeek) != 3 || rule.DaysOfWeek[0] != 1 || rule.DaysOfWeek[1] != 2 || rule.DaysOfWeek[2] != 5 {
		t.Fatalf("unexpected days: %+v", rule.DaysOfWeek)
	}
	if rule.StartTime != "09:00" || rule.EndTime != "18:00" {
		t.Fatalf("unexpected time range: %s-%s", rule.StartTime, rule.EndTime)
	}
}

func TestSlotRepositoryUpsertAndList(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewSlotRepository(db)
	roomID := "11111111-1111-1111-1111-111111111111"
	start := time.Date(2026, 3, 23, 9, 0, 0, 0, time.UTC)
	end := start.Add(30 * time.Minute)

	mock.ExpectQuery(`INSERT INTO slots`).
		WithArgs(sqlmock.AnyArg(), roomID, start, end).
		WillReturnRows(sqlmock.NewRows([]string{"id", "room_id", "start_at", "end_at"}).AddRow("slot-1", roomID, start, end))

	created, err := repo.UpsertSlot(context.Background(), roomID, start, end)
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if created.ID != "slot-1" {
		t.Fatalf("unexpected id: %s", created.ID)
	}

	mock.ExpectQuery(`SELECT s.id, s.room_id, s.start_at, s.end_at`).
		WithArgs(roomID, start.Truncate(24*time.Hour), start.Truncate(24*time.Hour).Add(24*time.Hour)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "room_id", "start_at", "end_at"}).AddRow("slot-1", roomID, start, end))

	list, err := repo.ListAvailableSlots(context.Background(), roomID, start.Truncate(24*time.Hour), start.Truncate(24*time.Hour).Add(24*time.Hour))
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("unexpected list length: %d", len(list))
	}
}
