package respond

import (
	"net/http/httptest"
	"strings"
	"testing"
)

type samplePayload struct {
	Name string `json:"name"`
}

func TestDecodeJSONSuccess(t *testing.T) {
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"name":"room"}`))
	var payload samplePayload

	if err := DecodeJSON(req, &payload); err != nil {
		t.Fatalf("decode json: %v", err)
	}
	if payload.Name != "room" {
		t.Fatalf("unexpected payload: %+v", payload)
	}
}

func TestDecodeJSONRejectsUnknownField(t *testing.T) {
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"name":"room","extra":1}`))
	var payload samplePayload

	if err := DecodeJSON(req, &payload); err == nil {
		t.Fatal("expected decode error for unknown field")
	}
}

func TestDecodeJSONRejectsMultipleObjects(t *testing.T) {
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{"name":"a"}{"name":"b"}`))
	var payload samplePayload

	if err := DecodeJSON(req, &payload); err == nil {
		t.Fatal("expected decode error for multiple JSON objects")
	}
}

func TestDecodeJSONRejectsEmptyBody(t *testing.T) {
	req := httptest.NewRequest("POST", "/", strings.NewReader(""))
	var payload samplePayload

	if err := DecodeJSON(req, &payload); err == nil {
		t.Fatal("expected decode error for empty body")
	}
}
