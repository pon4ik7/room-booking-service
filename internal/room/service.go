package room

import (
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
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
	mu    sync.RWMutex
	rooms []Room
}

func NewService() *Service {
	return &Service{rooms: make([]Room, 0)}
}

func (s *Service) Create(input CreateInput) Room {
	now := time.Now().UTC()
	room := Room{
		ID:          uuid.NewString(),
		Name:        strings.TrimSpace(input.Name),
		Description: input.Description,
		Capacity:    input.Capacity,
		CreatedAt:   now,
	}

	s.mu.Lock()
	s.rooms = append(s.rooms, room)
	s.mu.Unlock()

	return room
}

func (s *Service) List() []Room {
	s.mu.RLock()
	defer s.mu.RUnlock()

	copied := make([]Room, len(s.rooms))
	copy(copied, s.rooms)
	return copied
}
