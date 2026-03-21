package room

import (
	"context"
	"strings"
	"time"
)

type Room struct {
	ID          string
	Name        string
	Description *string
	Capacity    *int
	CreatedAt   time.Time
}

type CreateInput struct {
	Name        string
	Description *string
	Capacity    *int
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (Room, error) {
	input.Name = strings.TrimSpace(input.Name)
	return s.repo.Create(ctx, input)
}

func (s *Service) List(ctx context.Context) ([]Room, error) {
	return s.repo.List(ctx)
}
