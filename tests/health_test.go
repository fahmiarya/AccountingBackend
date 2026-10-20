package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"accounting-go/internal/dto"
	"accounting-go/internal/routes"
)

func TestHealthCheckEndpoint(t *testing.T) {
	// Setup router without active DB connection to test health endpoint
	router := routes.SetupRouter(nil)

	req, err := http.NewRequest(http.MethodGet, "/api/v1/health", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Expected status code 200, got %d", w.Code)
	}

	var resp dto.Response
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("Failed to decode JSON response: %v", err)
	}

	if !resp.Success {
		t.Fatalf("Expected success to be true, got %v", resp.Success)
	}
}

func TestNotFoundEndpoint(t *testing.T) {
	router := routes.SetupRouter(nil)

	req, err := http.NewRequest(http.MethodGet, "/api/v1/non-existent-route", nil)
	if err != nil {
		t.Fatalf("Failed to create request: %v", err)
	}

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("Expected status code 404, got %d", w.Code)
	}
}
