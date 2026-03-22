package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"test-backend-1-pon4ik7/internal/user"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, input user.CreateInput) (user.User, error) {
	created := user.User{
		ID:           uuid.NewString(),
		Email:        input.Email,
		Role:         input.Role,
		PasswordHash: input.PasswordHash,
	}

	const query = `
INSERT INTO users (id, email, role, password_hash)
VALUES ($1, $2, $3, $4)
RETURNING created_at;
`

	if err := r.db.QueryRowContext(
		ctx,
		query,
		created.ID,
		created.Email,
		created.Role,
		created.PasswordHash,
	).Scan(&created.CreatedAt); err != nil {
		if strings.Contains(err.Error(), "duplicate key value") || strings.Contains(err.Error(), "users_email_key") {
			return user.User{}, user.ErrEmailAlreadyUsed
		}
		return user.User{}, fmt.Errorf("insert user: %w", err)
	}

	created.CreatedAt = created.CreatedAt.UTC()
	return created, nil
}
