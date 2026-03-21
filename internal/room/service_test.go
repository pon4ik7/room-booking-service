package room

import (
	"context"
	"errors"
	"testing"
)

type mockRepository struct {
	createFn func(ctx context.Context, input CreateInput) (Room, error)
	listFn   func(ctx context.Context) ([]Room, error)
}

func (m *mockRepository) Create(ctx context.Context, input CreateInput) (Room, error) {
	return m.createFn(ctx, input)
}

func (m *mockRepository) List(ctx context.Context) ([]Room, error) {
	return m.listFn(ctx)
}

func TestServiceCreateTrimsName(t *testing.T) {
	var gotName string
	repo := &mockRepository{
		createFn: func(_ context.Context, input CreateInput) (Room, error) {
			gotName = input.Name
			return Room{Name: input.Name}, nil
		},
	}
	svc := NewService(repo)

	_, err := svc.Create(context.Background(), CreateInput{Name: "  Room A  "})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	if gotName != "Room A" {
		t.Fatalf("unexpected trimmed name: got %q", gotName)
	}
}

func TestServiceListReturnsRepoError(t *testing.T) {
	repo := &mockRepository{
		listFn: func(_ context.Context) ([]Room, error) {
			return nil, errors.New("db error")
		},
	}
	svc := NewService(repo)

	_, err := svc.List(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
}
