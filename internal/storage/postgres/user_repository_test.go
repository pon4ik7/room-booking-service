package postgres

import (
	"context"
	"database/sql"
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

func TestUserRepositoryGetByEmailSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)
	createdAt := time.Now().UTC()
	mock.ExpectQuery(`SELECT id, email, role, password_hash, created_at`).
		WithArgs("user@example.com").
		WillReturnRows(sqlmock.NewRows([]string{"id", "email", "role", "password_hash", "created_at"}).
			AddRow("u-1", "user@example.com", "user", "hash", createdAt))

	found, err := repo.GetByEmail(context.Background(), "user@example.com")
	if err != nil {
		t.Fatalf("get user by email: %v", err)
	}
	if found.ID != "u-1" {
		t.Fatalf("unexpected id: %s", found.ID)
	}
	if found.PasswordHash != "hash" {
		t.Fatalf("unexpected password hash: %s", found.PasswordHash)
	}
}

func TestUserRepositoryGetByEmailNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)
	mock.ExpectQuery(`SELECT id, email, role, password_hash, created_at`).
		WithArgs("missing@example.com").
		WillReturnError(sql.ErrNoRows)

	_, err = repo.GetByEmail(context.Background(), "missing@example.com")
	if !errors.Is(err, user.ErrUserNotFound) {
		t.Fatalf("expected user not found, got: %v", err)
	}
}

func TestUserRepositoryGetByEmailQueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewUserRepository(db)
	mock.ExpectQuery(`SELECT id, email, role, password_hash, created_at`).
		WithArgs("user@example.com").
		WillReturnError(errors.New("query failed"))

	_, err = repo.GetByEmail(context.Background(), "user@example.com")
	if err == nil {
		t.Fatal("expected query error")
	}
}
