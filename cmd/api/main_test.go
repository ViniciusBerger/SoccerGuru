package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"test/internal/config"
)

func TestBuildServer_HealthReturnsOK(t *testing.T) {
	cfg := config.Config{
		Port:        "8080",
		ModelApiKey: "fake-api-key",
		AIModel:     "fake-model",
	}

	server := buildServer(cfg)

	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, response.Code)
	}

	body := strings.TrimSpace(response.Body.String())

	if body != "OK" {
		t.Fatalf("expected body %q, got %q", "OK", body)
	}
}
