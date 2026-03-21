package postgres

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"

	"test-backend-1-pon4ik7/internal/room"
)

func TestRoomRepositoryCreateSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRoomRepository(db)
	createdAt := time.Now().UTC()
	query := regexp.MustCompile(`INSERT INTO rooms`)
	mock.ExpectQuery(query.String()).
		WithArgs(sqlmock.AnyArg(), "Room A", "desc", 10).
		WillReturnRows(sqlmock.NewRows([]string{"created_at"}).AddRow(createdAt))

	desc := "desc"
	capacity := 10
	created, err := repo.Create(context.Background(), room.CreateInput{
		Name:        "Room A",
		Description: &desc,
		Capacity:    &capacity,
	})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	if created.Name != "Room A" {
		t.Fatalf("unexpected name: %s", created.Name)
	}
	if created.Description == nil || *created.Description != "desc" {
		t.Fatalf("unexpected description: %+v", created.Description)
	}
	if created.Capacity == nil || *created.Capacity != 10 {
		t.Fatalf("unexpected capacity: %+v", created.Capacity)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestRoomRepositoryCreateNullOptionalFields(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRoomRepository(db)
	mock.ExpectQuery(`INSERT INTO rooms`).
		WithArgs(sqlmock.AnyArg(), "Room B", nil, nil).
		WillReturnRows(sqlmock.NewRows([]string{"created_at"}).AddRow(time.Now().UTC()))

	created, err := repo.Create(context.Background(), room.CreateInput{Name: "Room B"})
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	if created.Description != nil || created.Capacity != nil {
		t.Fatalf("expected nil optional fields, got desc=%v cap=%v", created.Description, created.Capacity)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet sql expectations: %v", err)
	}
}

func TestRoomRepositoryCreateQueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRoomRepository(db)
	mock.ExpectQuery(`INSERT INTO rooms`).
		WithArgs(sqlmock.AnyArg(), "Room C", nil, nil).
		WillReturnError(errors.New("insert failed"))

	_, err = repo.Create(context.Background(), room.CreateInput{Name: "Room C"})
	if err == nil {
		t.Fatal("expected create error")
	}
}

func TestRoomRepositoryListSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRoomRepository(db)
	now := time.Now().UTC()
	rows := sqlmock.NewRows([]string{"id", "name", "description", "capacity", "created_at"}).
		AddRow("id-1", "Room A", "desc", 6, now).
		AddRow("id-2", "Room B", nil, nil, now)

	mock.ExpectQuery(`SELECT id, name, description, capacity, created_at`).WillReturnRows(rows)

	items, err := repo.List(context.Background())
	if err != nil {
		t.Fatalf("list rooms: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("unexpected list size: %d", len(items))
	}
	if items[0].Description == nil || *items[0].Description != "desc" {
		t.Fatalf("unexpected first description: %+v", items[0].Description)
	}
	if items[1].Description != nil || items[1].Capacity != nil {
		t.Fatalf("unexpected nullable fields in second row")
	}
}

func TestRoomRepositoryListQueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRoomRepository(db)
	mock.ExpectQuery(`SELECT id, name, description, capacity, created_at`).WillReturnError(errors.New("query failed"))

	_, err = repo.List(context.Background())
	if err == nil {
		t.Fatal("expected list error")
	}
}

func TestRoomRepositoryListScanError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	repo := NewRoomRepository(db)
	rows := sqlmock.NewRows([]string{"id", "name", "description", "capacity", "created_at"}).
		AddRow("id-1", "Room A", "desc", 6, "not-a-time")
	mock.ExpectQuery(`SELECT id, name, description, capacity, created_at`).WillReturnRows(rows)

	_, err = repo.List(context.Background())
	if err == nil {
		t.Fatal("expected scan error")
	}
}
