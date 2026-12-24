package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestHealthz(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()

	healthzHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestRootReturnsVersionAndPod(t *testing.T) {
	os.Unsetenv("ERROR_RATE")
	os.Unsetenv("LATENCY_MS")

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	rootHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var body map[string]string
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if _, ok := body["version"]; !ok {
		t.Fatal("expected a version field")
	}
	if _, ok := body["pod"]; !ok {
		t.Fatal("expected a pod field")
	}
}

func TestErrorRateAlwaysFails(t *testing.T) {
	os.Setenv("ERROR_RATE", "1.0")
	defer os.Unsetenv("ERROR_RATE")

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()

	rootHandler(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 with ERROR_RATE=1.0, got %d", w.Code)
	}
}
