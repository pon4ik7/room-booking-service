package dto

import "testing"

func TestValidateRole(t *testing.T) {
	if err := ValidateRole("admin"); err != nil {
		t.Fatalf("admin should be valid: %v", err)
	}
	if err := ValidateRole("user"); err != nil {
		t.Fatalf("user should be valid: %v", err)
	}
	if err := ValidateRole("guest"); err == nil {
		t.Fatal("expected error for invalid role")
	}
}

func TestValidateEmail(t *testing.T) {
	if err := ValidateEmail("user@example.com"); err != nil {
		t.Fatalf("expected valid email: %v", err)
	}
	if err := ValidateEmail(" user@example.com "); err != nil {
		t.Fatalf("expected valid email with spaces: %v", err)
	}
	if err := ValidateEmail(""); err == nil {
		t.Fatal("expected error for empty email")
	}
	if err := ValidateEmail("invalid-email"); err == nil {
		t.Fatal("expected error for invalid email")
	}
}

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword("password"); err != nil {
		t.Fatalf("expected valid password: %v", err)
	}
	if err := ValidatePassword("   "); err == nil {
		t.Fatal("expected error for empty password")
	}
}

func TestValidateDaysOfWeek(t *testing.T) {
	if err := ValidateDaysOfWeek([]int{1, 3, 7}); err != nil {
		t.Fatalf("expected valid days: %v", err)
	}
	if err := ValidateDaysOfWeek([]int{}); err == nil {
		t.Fatal("expected error for empty days")
	}
	if err := ValidateDaysOfWeek([]int{0}); err == nil {
		t.Fatal("expected error for out of range")
	}
	if err := ValidateDaysOfWeek([]int{2, 2}); err == nil {
		t.Fatal("expected error for duplicates")
	}
}

func TestValidateTimeRange(t *testing.T) {
	if err := ValidateTimeRange("09:00", "10:00"); err != nil {
		t.Fatalf("expected valid time range: %v", err)
	}
	if err := ValidateTimeRange("10:00", "09:00"); err == nil {
		t.Fatal("expected error for reversed range")
	}
	if err := ValidateTimeRange("09:00", "09:15"); err == nil {
		t.Fatal("expected error for short range")
	}
	if err := ValidateTimeRange("invalid", "10:00"); err == nil {
		t.Fatal("expected error for invalid format")
	}
}

func TestParseAndValidateDate(t *testing.T) {
	if _, err := ParseAndValidateDate("2026-03-21"); err != nil {
		t.Fatalf("expected valid date: %v", err)
	}
	if _, err := ParseAndValidateDate(""); err == nil {
		t.Fatal("expected error for empty date")
	}
	if _, err := ParseAndValidateDate("21-03-2026"); err == nil {
		t.Fatal("expected error for invalid date format")
	}
}

func TestParseAndValidatePagination(t *testing.T) {
	page, size, err := ParseAndValidatePagination("", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page != 1 || size != 20 {
		t.Fatalf("unexpected defaults: got page=%d pageSize=%d", page, size)
	}

	page, size, err = ParseAndValidatePagination("2", "100")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if page != 2 || size != 100 {
		t.Fatalf("unexpected values: got page=%d pageSize=%d", page, size)
	}

	if _, _, err := ParseAndValidatePagination("0", "10"); err == nil {
		t.Fatal("expected error for page=0")
	}
	if _, _, err := ParseAndValidatePagination("1", "101"); err == nil {
		t.Fatal("expected error for pageSize>100")
	}
}
