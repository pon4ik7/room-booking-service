package postgres

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"test-backend-1-pon4ik7/internal/booking"
)

func TestBookingRepositoryGetSlotByIDNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewBookingRepository(db)
	mock.ExpectQuery(`SELECT id, start_at, end_at`).WithArgs("slot-1").WillReturnError(sql.ErrNoRows)

	_, err = repo.GetSlotByID(context.Background(), "slot-1")
	if !errors.Is(err, booking.ErrSlotNotFound) {
		t.Fatalf("expected ErrSlotNotFound, got %v", err)
	}
}

func TestBookingRepositoryCreateBookingConflict(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewBookingRepository(db)
	slot := booking.SlotInfo{ID: "slot-1", Start: time.Now().UTC(), End: time.Now().UTC().Add(30 * time.Minute)}

	mock.ExpectQuery(`INSERT INTO bookings`).
		WithArgs(sqlmock.AnyArg(), "slot-1", "user-1", booking.StatusActive, nil).
		WillReturnError(errors.New("duplicate key value violates unique constraint uq_bookings_slot_active"))

	_, err = repo.CreateBooking(context.Background(), slot, booking.CreateInput{SlotID: "slot-1", UserID: "user-1"})
	if !errors.Is(err, booking.ErrSlotAlreadyBooked) {
		t.Fatalf("expected ErrSlotAlreadyBooked, got %v", err)
	}
}
