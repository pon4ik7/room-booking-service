package user

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Register(ctx context.Context, input RegisterInput) (User, error) {
	passwordHash, err := HashPassword(input.Password)
	if err != nil {
		return User{}, err
	}

	created, err := s.repo.Create(ctx, CreateInput{
		Email:        normalizeEmail(input.Email),
		Role:         input.Role,
		PasswordHash: passwordHash,
	})
	if err != nil {
		return User{}, err
	}

	return created, nil
}

func (s *Service) Login(ctx context.Context, input LoginInput) (User, error) {
	found, err := s.repo.GetByEmail(ctx, normalizeEmail(input.Email))
	if err != nil {
		if errors.Is(err, ErrUserNotFound) {
			return User{}, ErrInvalidCredentials
		}
		return User{}, err
	}

	if found.PasswordHash == "" {
		return User{}, ErrInvalidCredentials
	}
	if err := CheckPassword(found.PasswordHash, input.Password); err != nil {
		return User{}, ErrInvalidCredentials
	}

	return found, nil
}

func HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	return string(hashed), nil
}

func CheckPassword(hash, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return fmt.Errorf("check password: %w", err)
	}
	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
