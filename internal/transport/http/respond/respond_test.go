package respond

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"test-backend-1-pon4ik7/internal/transport/http/apierror"
	"test-backend-1-pon4ik7/internal/transport/http/dto"
)

func TestJSONWritesPayload(t *testing.T) {
	rr := httptest.NewRecorder()
	JSON(rr, http.StatusCreated, map[string]string{"ok": "yes"})

	if rr.Code != http.StatusCreated {
		t.Fatalf("unexpected status: %d", rr.Code)
	}
	if rr.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected content-type: %s", rr.Header().Get("Content-Type"))
	}
}

func TestErrorWritesAPIError(t *testing.T) {
	rr := httptest.NewRecorder()
	Error(rr, apierror.InvalidRequest("bad input"))

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("unexpected status: %d", rr.Code)
	}

	var resp dto.ErrorResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Error.Code != "INVALID_REQUEST" {
		t.Fatalf("unexpected code: %s", resp.Error.Code)
	}
}

func TestErrorWritesInternalOnUnknownError(t *testing.T) {
	rr := httptest.NewRecorder()
	Error(rr, errors.New("boom"))

	if rr.Code != http.StatusInternalServerError {
		t.Fatalf("unexpected status: %d", rr.Code)
	}

	var resp dto.ErrorResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Error.Code != "INTERNAL_ERROR" {
		t.Fatalf("unexpected code: %s", resp.Error.Code)
	}
}
