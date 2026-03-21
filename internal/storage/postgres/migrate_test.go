package postgres

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/pressly/goose/v3"
)

func TestMigrateSuccess(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	originalSetDialect := gooseSetDialect
	originalUpContext := gooseUpContext
	t.Cleanup(func() {
		gooseSetDialect = originalSetDialect
		gooseUpContext = originalUpContext
	})

	setDialectCalled := false
	upCalled := false
	gooseSetDialect = func(dialect string) error {
		if dialect != "postgres" {
			t.Fatalf("unexpected dialect: %s", dialect)
		}
		setDialectCalled = true
		return nil
	}
	gooseUpContext = func(ctx context.Context, db *sql.DB, dir string, _ ...goose.OptionsFunc) error {
		if ctx == nil {
			t.Fatal("expected non-nil context")
		}
		if db == nil {
			t.Fatal("expected non-nil db")
		}
		if dir != migrationsDir {
			t.Fatalf("unexpected migrations dir: %s", dir)
		}
		upCalled = true
		return nil
	}

	if err := Migrate(context.Background(), db); err != nil {
		t.Fatalf("Migrate returned error: %v", err)
	}
	if !setDialectCalled {
		t.Fatal("expected gooseSetDialect to be called")
	}
	if !upCalled {
		t.Fatal("expected gooseUpContext to be called")
	}
}

func TestMigrateSetDialectError(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	originalSetDialect := gooseSetDialect
	originalUpContext := gooseUpContext
	t.Cleanup(func() {
		gooseSetDialect = originalSetDialect
		gooseUpContext = originalUpContext
	})
	gooseSetDialect = func(string) error {
		return errors.New("dialect failed")
	}
	gooseUpContext = func(context.Context, *sql.DB, string, ...goose.OptionsFunc) error {
		t.Fatal("gooseUpContext should not be called when SetDialect fails")
		return nil
	}

	if err := Migrate(context.Background(), db); err == nil {
		t.Fatal("expected migrate error")
	}
}

func TestMigrateUpError(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("create sqlmock: %v", err)
	}
	defer db.Close()

	originalSetDialect := gooseSetDialect
	originalUpContext := gooseUpContext
	t.Cleanup(func() {
		gooseSetDialect = originalSetDialect
		gooseUpContext = originalUpContext
	})
	gooseSetDialect = func(string) error { return nil }
	gooseUpContext = func(context.Context, *sql.DB, string, ...goose.OptionsFunc) error {
		return errors.New("migration failed")
	}

	if err := Migrate(context.Background(), db); err == nil {
		t.Fatal("expected migrate error")
	}
}
