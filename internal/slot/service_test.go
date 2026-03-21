package slot

import (
	"context"
	"testing"
	"time"
)

type repoStub struct {
	roomExistsFn  func(ctx context.Context, roomID string) (bool, error)
	getScheduleFn func(ctx context.Context, roomID string) (*ScheduleRule, error)
	upsertFn      func(ctx context.Context, roomID string, startAt, endAt time.Time) (Slot, error)
	listFn        func(ctx context.Context, roomID string, dayStart, dayEnd time.Time) ([]Slot, error)
}

func (r *repoStub) RoomExists(ctx context.Context, roomID string) (bool, error) {
	return r.roomExistsFn(ctx, roomID)
}
func (r *repoStub) GetSchedule(ctx context.Context, roomID string) (*ScheduleRule, error) {
	return r.getScheduleFn(ctx, roomID)
}
func (r *repoStub) UpsertSlot(ctx context.Context, roomID string, startAt, endAt time.Time) (Slot, error) {
	return r.upsertFn(ctx, roomID, startAt, endAt)
}
func (r *repoStub) ListAvailableSlots(ctx context.Context, roomID string, dayStart, dayEnd time.Time) ([]Slot, error) {
	return r.listFn(ctx, roomID, dayStart, dayEnd)
}

func TestListAvailableByDateRoomNotFound(t *testing.T) {
	svc := NewService(&repoStub{
		roomExistsFn: func(ctx context.Context, roomID string) (bool, error) { return false, nil },
		getScheduleFn: func(ctx context.Context, roomID string) (*ScheduleRule, error) {
			return nil, nil
		},
		upsertFn: func(ctx context.Context, roomID string, startAt, endAt time.Time) (Slot, error) {
			return Slot{}, nil
		},
		listFn: func(ctx context.Context, roomID string, dayStart, dayEnd time.Time) ([]Slot, error) {
			return nil, nil
		},
	})

	_, err := svc.ListAvailableByDate(context.Background(), "room", time.Now().UTC())
	if err != ErrRoomNotFound {
		t.Fatalf("expected ErrRoomNotFound, got %v", err)
	}
}

func TestListAvailableByDateNoSchedule(t *testing.T) {
	svc := NewService(&repoStub{
		roomExistsFn:  func(ctx context.Context, roomID string) (bool, error) { return true, nil },
		getScheduleFn: func(ctx context.Context, roomID string) (*ScheduleRule, error) { return nil, nil },
		upsertFn: func(ctx context.Context, roomID string, startAt, endAt time.Time) (Slot, error) {
			t.Fatal("upsert should not be called")
			return Slot{}, nil
		},
		listFn: func(ctx context.Context, roomID string, dayStart, dayEnd time.Time) ([]Slot, error) {
			t.Fatal("list should not be called")
			return nil, nil
		},
	})

	slots, err := svc.ListAvailableByDate(context.Background(), "room", time.Now().UTC())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(slots) != 0 {
		t.Fatalf("expected empty slots")
	}
}

func TestListAvailableByDateGeneratesSlots(t *testing.T) {
	upserts := 0
	svc := NewService(&repoStub{
		roomExistsFn: func(ctx context.Context, roomID string) (bool, error) { return true, nil },
		getScheduleFn: func(ctx context.Context, roomID string) (*ScheduleRule, error) {
			return &ScheduleRule{DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "10:00"}, nil
		},
		upsertFn: func(ctx context.Context, roomID string, startAt, endAt time.Time) (Slot, error) {
			upserts++
			return Slot{}, nil
		},
		listFn: func(ctx context.Context, roomID string, dayStart, dayEnd time.Time) ([]Slot, error) {
			return []Slot{{ID: "s1", RoomID: roomID, Start: dayStart.Add(9 * time.Hour), End: dayStart.Add(9*time.Hour + 30*time.Minute)}}, nil
		},
	})

	date := time.Date(2026, 3, 23, 0, 0, 0, 0, time.UTC) // Monday
	slots, err := svc.ListAvailableByDate(context.Background(), "room", date)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if upserts != 2 {
		t.Fatalf("expected 2 upserts, got %d", upserts)
	}
	if len(slots) != 1 {
		t.Fatalf("expected 1 slot, got %d", len(slots))
	}
}
