package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/pressly/goose/v3"
)

const migrationsDir = "migrations"

var gooseSetDialect = goose.SetDialect
var gooseUpContext = goose.UpContext

func Migrate(ctx context.Context, db *sql.DB) error {
	if err := gooseSetDialect("postgres"); err != nil {
		return fmt.Errorf("set goose dialect: %w", err)
	}
	if err := gooseUpContext(ctx, db, migrationsDir); err != nil {
		return fmt.Errorf("apply goose migrations: %w", err)
	}

	return nil
}
