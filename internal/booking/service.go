package booking

import (
	"context"
	"errors"
	"time"
)

const (
	StatusActive = "active"
)

var (
	ErrSlotNotFound      = errors.New("slot not found")
	ErrSlotAlreadyBooked = errors.New("slot already booked")
	ErrSlotInPast        = errors.New("slot is in the past")
)

type SlotInfo struct {
	ID    string
	Start time.Time
	End   time.Time
}

type Booking struct {
	ID             string
	SlotID         string
	UserID         string
	Status         string
	ConferenceLink *string
	CreatedAt      time.Time
}

type CreateInput struct {
	SlotID               string
	UserID               string
	CreateConferenceLink bool
}

type Repository interface {
	GetSlotByID(ctx context.Context, slotID string) (SlotInfo, error)
	CreateBooking(ctx context.Context, slot SlotInfo, input CreateInput) (Booking, error)
}

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (Booking, error) {
	slot, err := s.repo.GetSlotByID(ctx, input.SlotID)
	if err != nil {
		return Booking{}, err
	}

	if slot.Start.Before(s.now()) {
		return Booking{}, ErrSlotInPast
	}

	return s.repo.CreateBooking(ctx, slot, input)
}
