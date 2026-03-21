package slot

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrRoomNotFound = errors.New("room not found")

type Slot struct {
	ID     string
	RoomID string
	Start  time.Time
	End    time.Time
}

type ScheduleRule struct {
	DaysOfWeek []int
	StartTime  string
	EndTime    string
}

type Repository interface {
	RoomExists(ctx context.Context, roomID string) (bool, error)
	GetSchedule(ctx context.Context, roomID string) (*ScheduleRule, error)
	UpsertSlot(ctx context.Context, roomID string, startAt, endAt time.Time) (Slot, error)
	ListAvailableSlots(ctx context.Context, roomID string, dayStart, dayEnd time.Time) ([]Slot, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) ListAvailableByDate(ctx context.Context, roomID string, date time.Time) ([]Slot, error) {
	exists, err := s.repo.RoomExists(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, ErrRoomNotFound
	}

	schedule, err := s.repo.GetSchedule(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if schedule == nil {
		return []Slot{}, nil
	}

	dayStart := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	if !containsDay(schedule.DaysOfWeek, isoWeekday(dayStart.Weekday())) {
		return []Slot{}, nil
	}

	rangeStart, rangeEnd, err := buildRange(dayStart, schedule.StartTime, schedule.EndTime)
	if err != nil {
		return nil, err
	}

	for current := rangeStart; current.Before(rangeEnd); current = current.Add(30 * time.Minute) {
		next := current.Add(30 * time.Minute)
		if next.After(rangeEnd) {
			break
		}
		if _, err := s.repo.UpsertSlot(ctx, roomID, current, next); err != nil {
			return nil, err
		}
	}

	return s.repo.ListAvailableSlots(ctx, roomID, dayStart, dayStart.Add(24*time.Hour))
}

func containsDay(days []int, day int) bool {
	for _, d := range days {
		if d == day {
			return true
		}
	}
	return false
}

func isoWeekday(day time.Weekday) int {
	if day == time.Sunday {
		return 7
	}
	return int(day)
}

func buildRange(dayStart time.Time, startHM, endHM string) (time.Time, time.Time, error) {
	start, err := parseClock(startHM)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	end, err := parseClock(endHM)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	rangeStart := time.Date(dayStart.Year(), dayStart.Month(), dayStart.Day(), start.Hour(), start.Minute(), 0, 0, time.UTC)
	rangeEnd := time.Date(dayStart.Year(), dayStart.Month(), dayStart.Day(), end.Hour(), end.Minute(), 0, 0, time.UTC)
	if !rangeStart.Before(rangeEnd) {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid time range")
	}

	return rangeStart, rangeEnd, nil
}

func parseClock(hm string) (time.Time, error) {
	parsed, err := time.Parse("15:04", hm)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse clock: %w", err)
	}
	return parsed, nil
}
