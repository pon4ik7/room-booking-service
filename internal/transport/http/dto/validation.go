package dto

import (
	"fmt"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"

	"test-backend-1-pon4ik7/internal/transport/http/apierror"
)

const (
	defaultPage     = 1
	defaultPageSize = 20
	maxPageSize     = 100
)

var timePattern = regexp.MustCompile(`^([01]?[0-9]|2[0-3]):[0-5][0-9]$`)

func ValidateRole(role string) error {
	if role != "admin" && role != "user" {
		return apierror.InvalidRequest("role must be one of: admin, user")
	}

	return nil
}

func ValidateEmail(email string) error {
	normalized := strings.TrimSpace(email)
	if normalized == "" {
		return apierror.InvalidRequest("email is required")
	}

	addr, err := mail.ParseAddress(normalized)
	if err != nil || addr.Address != normalized {
		return apierror.InvalidRequest("email must be valid")
	}

	return nil
}

func ValidatePassword(password string) error {
	if strings.TrimSpace(password) == "" {
		return apierror.InvalidRequest("password is required")
	}

	return nil
}

func ValidateDaysOfWeek(days []int) error {
	if len(days) == 0 {
		return apierror.InvalidRequest("daysOfWeek must contain at least one day")
	}

	seen := make(map[int]struct{}, len(days))
	for _, day := range days {
		if day < 1 || day > 7 {
			return apierror.InvalidRequest("daysOfWeek values must be in range 1..7")
		}
		if _, exists := seen[day]; exists {
			return apierror.InvalidRequest("daysOfWeek must not contain duplicates")
		}
		seen[day] = struct{}{}
	}

	return nil
}

func ValidateTimeRange(startTime, endTime string) error {
	if !timePattern.MatchString(startTime) || !timePattern.MatchString(endTime) {
		return apierror.InvalidRequest("time must be in HH:MM format")
	}

	start, err := parseHHMM(startTime)
	if err != nil {
		return apierror.InvalidRequest("invalid startTime")
	}

	end, err := parseHHMM(endTime)
	if err != nil {
		return apierror.InvalidRequest("invalid endTime")
	}

	if !start.Before(end) {
		return apierror.InvalidRequest("startTime must be before endTime")
	}

	if end.Sub(start) < 30*time.Minute {
		return apierror.InvalidRequest("time range must allow at least one 30-minute slot")
	}

	return nil
}

func ParseAndValidateDate(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, apierror.InvalidRequest("query parameter 'date' is required")
	}

	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, apierror.InvalidRequest("date must be in format YYYY-MM-DD")
	}

	return parsed.UTC(), nil
}

func ParseAndValidatePagination(pageRaw, pageSizeRaw string) (int, int, error) {
	page := defaultPage
	pageSize := defaultPageSize

	if pageRaw != "" {
		parsedPage, err := strconv.Atoi(pageRaw)
		if err != nil || parsedPage < 1 {
			return 0, 0, apierror.InvalidRequest("page must be an integer >= 1")
		}
		page = parsedPage
	}

	if pageSizeRaw != "" {
		parsedSize, err := strconv.Atoi(pageSizeRaw)
		if err != nil || parsedSize < 1 || parsedSize > maxPageSize {
			return 0, 0, apierror.InvalidRequest("pageSize must be an integer between 1 and 100")
		}
		pageSize = parsedSize
	}

	return page, pageSize, nil
}

func parseHHMM(value string) (time.Time, error) {
	parsed, err := time.Parse("15:04", value)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse HH:MM: %w", err)
	}

	return parsed, nil
}
