package schedule

import (
	"context"
	"errors"
	"testing"
)

type repoStub struct {
	createFn func(ctx context.Context, input CreateInput) (Schedule, error)
}

func (r *repoStub) Create(ctx context.Context, input CreateInput) (Schedule, error) {
	return r.createFn(ctx, input)
}

func TestServiceCreatePassThrough(t *testing.T) {
	repo := &repoStub{createFn: func(ctx context.Context, input CreateInput) (Schedule, error) {
		return Schedule{ID: "s1", RoomID: input.RoomID}, nil
	}}
	svc := NewService(repo)

	got, err := svc.Create(context.Background(), CreateInput{RoomID: "room-1"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if got.ID != "s1" {
		t.Fatalf("unexpected schedule id: %s", got.ID)
	}
}

func TestServiceCreateError(t *testing.T) {
	repo := &repoStub{createFn: func(ctx context.Context, input CreateInput) (Schedule, error) {
		return Schedule{}, errors.New("db error")
	}}
	svc := NewService(repo)

	if _, err := svc.Create(context.Background(), CreateInput{RoomID: "room-1"}); err == nil {
		t.Fatal("expected error")
	}
}
