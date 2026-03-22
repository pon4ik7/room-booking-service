package user

import (
	"context"
	"errors"
	"testing"
)

type repoStub struct {
	createFn func(ctx context.Context, input CreateInput) (User, error)
}

func (r *repoStub) Create(ctx context.Context, input CreateInput) (User, error) {
	return r.createFn(ctx, input)
}

func TestServiceRegisterSuccess(t *testing.T) {
	repo := &repoStub{
		createFn: func(_ context.Context, input CreateInput) (User, error) {
			if input.Email != "test@example.com" {
				t.Fatalf("unexpected normalized email: %s", input.Email)
			}
			if input.Role != "user" {
				t.Fatalf("unexpected role: %s", input.Role)
			}
			if input.PasswordHash == "" {
				t.Fatal("expected password hash to be set")
			}
			if input.PasswordHash == "plain-password" {
				t.Fatal("password must be hashed")
			}

			return User{
				ID:           "u-1",
				Email:        input.Email,
				Role:         input.Role,
				PasswordHash: input.PasswordHash,
			}, nil
		},
	}

	service := NewService(repo)
	created, err := service.Register(context.Background(), RegisterInput{
		Email:    "  Test@Example.com ",
		Password: "plain-password",
		Role:     "user",
	})
	if err != nil {
		t.Fatalf("register user: %v", err)
	}
	if created.Email != "test@example.com" {
		t.Fatalf("unexpected email: %s", created.Email)
	}
}

func TestServiceRegisterRepositoryError(t *testing.T) {
	expectedErr := errors.New("db failed")
	repo := &repoStub{
		createFn: func(_ context.Context, _ CreateInput) (User, error) {
			return User{}, expectedErr
		},
	}

	service := NewService(repo)
	_, err := service.Register(context.Background(), RegisterInput{
		Email:    "test@example.com",
		Password: "plain-password",
		Role:     "user",
	})
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got: %v", err)
	}
}
