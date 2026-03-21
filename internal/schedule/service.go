package schedule

import (
	"context"
	"time"
)

type Schedule struct {
	ID         string
	RoomID     string
	DaysOfWeek []int
	StartTime  string
	EndTime    string
	CreatedAt  time.Time
}

type CreateInput struct {
	RoomID     string
	DaysOfWeek []int
	StartTime  string
	EndTime    string
}

type Repository interface {
	Create(ctx context.Context, input CreateInput) (Schedule, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (Schedule, error) {
	return s.repo.Create(ctx, input)
}
