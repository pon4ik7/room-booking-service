package booking

import (
	"context"
	"errors"
	"testing"
	"time"
)

type repoStub struct {
	getSlotFn func(ctx context.Context, slotID string) (SlotInfo, error)
	createFn  func(ctx context.Context, slot SlotInfo, input CreateInput) (Booking, error)
	listAllFn func(ctx context.Context, page, pageSize int) ([]Booking, int, error)
	listMyFn  func(ctx context.Context, userID string, now time.Time) ([]Booking, error)
	cancelFn  func(ctx context.Context, bookingID, userID string) (Booking, error)
}

func (r *repoStub) GetSlotByID(ctx context.Context, slotID string) (SlotInfo, error) {
	return r.getSlotFn(ctx, slotID)
}

func (r *repoStub) CreateBooking(ctx context.Context, slot SlotInfo, input CreateInput) (Booking, error) {
	return r.createFn(ctx, slot, input)
}

func (r *repoStub) ListAllBookings(ctx context.Context, page, pageSize int) ([]Booking, int, error) {
	if r.listAllFn == nil {
		return nil, 0, nil
	}
	return r.listAllFn(ctx, page, pageSize)
}

func (r *repoStub) ListUserFutureBookings(ctx context.Context, userID string, now time.Time) ([]Booking, error) {
	if r.listMyFn == nil {
		return nil, nil
	}
	return r.listMyFn(ctx, userID, now)
}

func (r *repoStub) CancelBooking(ctx context.Context, bookingID, userID string) (Booking, error) {
	if r.cancelFn == nil {
		return Booking{}, nil
	}
	return r.cancelFn(ctx, bookingID, userID)
}

func TestServiceCreateSuccess(t *testing.T) {
	now := time.Date(2026, 3, 21, 12, 0, 0, 0, time.UTC)
	svc := NewService(&repoStub{
		getSlotFn: func(ctx context.Context, slotID string) (SlotInfo, error) {
			return SlotInfo{ID: slotID, Start: now.Add(time.Hour), End: now.Add(90 * time.Minute)}, nil
		},
		createFn: func(ctx context.Context, slot SlotInfo, input CreateInput) (Booking, error) {
			return Booking{ID: "b1", SlotID: input.SlotID, UserID: input.UserID, Status: StatusActive}, nil
		},
	})
	svc.now = func() time.Time { return now }

	got, err := svc.Create(context.Background(), CreateInput{SlotID: "slot-1", UserID: "user-1"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if got.ID != "b1" {
		t.Fatalf("unexpected id: %s", got.ID)
	}
}

func TestServiceCreatePastSlot(t *testing.T) {
	now := time.Date(2026, 3, 21, 12, 0, 0, 0, time.UTC)
	svc := NewService(&repoStub{
		getSlotFn: func(ctx context.Context, slotID string) (SlotInfo, error) {
			return SlotInfo{ID: slotID, Start: now.Add(-time.Minute), End: now.Add(29 * time.Minute)}, nil
		},
		createFn: func(ctx context.Context, slot SlotInfo, input CreateInput) (Booking, error) {
			return Booking{}, nil
		},
	})
	svc.now = func() time.Time { return now }

	_, err := svc.Create(context.Background(), CreateInput{SlotID: "slot-1", UserID: "user-1"})
	if !errors.Is(err, ErrSlotInPast) {
		t.Fatalf("expected ErrSlotInPast, got %v", err)
	}
}
