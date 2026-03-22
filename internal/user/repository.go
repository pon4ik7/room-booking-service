package user

import (
	"context"
	"errors"
	"time"
)

var ErrEmailAlreadyUsed = errors.New("email already used")
var ErrUserNotFound = errors.New("user not found")
var ErrInvalidCredentials = errors.New("invalid credentials")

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

type LoginInput struct {
	Email    string
	Password string
}

type Repository interface {
	Create(ctx context.Context, input CreateInput) (User, error)
	GetByEmail(ctx context.Context, email string) (User, error)
}
