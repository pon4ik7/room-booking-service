package user

import (
	"context"
	"errors"
	"time"
)

var ErrEmailAlreadyUsed = errors.New("email already used")

type User struct {
	ID           string
	Email        string
	Role         string
	PasswordHash string
	CreatedAt    time.Time
}

type CreateInput struct {
	Email        string
	Role         string
	PasswordHash string
}

type RegisterInput struct {
	Email    string
	Password string
	Role     string
}

type Repository interface {
	Create(ctx context.Context, input CreateInput) (User, error)
}
