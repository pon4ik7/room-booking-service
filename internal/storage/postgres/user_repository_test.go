package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"test-backend-1-pon4ik7/internal/user"
)

func TestUserRepositoryCreateSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)
	createdAt := time.Now().UTC()
	mock.ExpectQuery(`INSERT INTO users`).
		WithArgs(sqlmock.AnyArg(), "user@example.com", "user", "hash").
		WillReturnRows(sqlmock.NewRows([]string{"created_at"}).AddRow(createdAt))

	created, err := repo.Create(context.Background(), user.CreateInput{
		Email:        "user@example.com",
		Role:         "user",
		PasswordHash: "hash",
	})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if created.Email != "user@example.com" {
		t.Fatalf("unexpected email: %s", created.Email)
	}
	if created.Role != "user" {
		t.Fatalf("unexpected role: %s", created.Role)
	}
}

func TestUserRepositoryCreateDuplicateEmail(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)
	mock.ExpectQuery(`INSERT INTO users`).
		WithArgs(sqlmock.AnyArg(), "user@example.com", "user", "hash").
		WillReturnError(errors.New(`ERROR: duplicate key value violates unique constraint "users_email_key"`))

	_, err = repo.Create(context.Background(), user.CreateInput{
		Email:        "user@example.com",
		Role:         "user",
		PasswordHash: "hash",
	})
	if !errors.Is(err, user.ErrEmailAlreadyUsed) {
		t.Fatalf("expected duplicate-email error, got: %v", err)
	}
}

func TestUserRepositoryCreateQueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)
	mock.ExpectQuery(`INSERT INTO users`).
		WithArgs(sqlmock.AnyArg(), "user@example.com", "user", "hash").
		WillReturnError(errors.New("insert failed"))

	_, err = repo.Create(context.Background(), user.CreateInput{
		Email:        "user@example.com",
		Role:         "user",
		PasswordHash: "hash",
	})
	if err == nil {
		t.Fatal("expected create error")
	}
}
