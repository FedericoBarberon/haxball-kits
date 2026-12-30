package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSHandler_AllowsConfiguredOrigin(t *testing.T) {
	nextCalled := false
	handler := NewCORSHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	}), []string{"http://localhost:5173"})
	request := httptest.NewRequest(http.MethodGet, "/shirts", nil)
	request.Header.Set("Origin", "http://localhost:5173")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK || !nextCalled {
		t.Fatalf("response = (%d, nextCalled=%t), want (200, true)", response.Code, nextCalled)
	}
	if got := response.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Errorf("Access-Control-Allow-Origin = %q", got)
	}
	if got := response.Header().Get("Vary"); got != "Origin" {
		t.Errorf("Vary = %q, want Origin", got)
	}
}

func TestCORSHandler_PreflightReturnsAllowedMethodsAndHeaders(t *testing.T) {
	nextCalled := false
	handler := NewCORSHandler(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		nextCalled = true
	}), []string{"http://localhost:5173"})
	request := httptest.NewRequest(http.MethodOptions, "/shirts/550e8400-e29b-41d4-a716-446655440000", nil)
	request.Header.Set("Origin", "http://localhost:5173")
	request.Header.Set("Access-Control-Request-Method", http.MethodDelete)
	request.Header.Set("Access-Control-Request-Headers", "X-Owner-Token")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent || nextCalled {
		t.Fatalf("response = (%d, nextCalled=%t), want (204, false)", response.Code, nextCalled)
	}
	if got := response.Header().Get("Access-Control-Allow-Methods"); got != allowedMethods {
		t.Errorf("Access-Control-Allow-Methods = %q, want %q", got, allowedMethods)
	}
	if got := response.Header().Get("Access-Control-Allow-Headers"); got != allowedHeaders {
		t.Errorf("Access-Control-Allow-Headers = %q, want %q", got, allowedHeaders)
	}
}

func TestCORSHandler_AllowsConfiguredChromeExtensionOrigin(t *testing.T) {
	const origin = "chrome-extension://abcdefghijklmnopabcdefghijklmnop"
	handler := NewCORSHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), []string{origin})
	request := httptest.NewRequest(http.MethodPost, "/shirts", nil)
	request.Header.Set("Origin", origin)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Access-Control-Allow-Origin"); got != origin {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, origin)
	}
}

func TestCORSHandler_AllowsConfiguredMozExtensionOrigin(t *testing.T) {
	const origin = "moz-extension://6f1b0c1e-4a3d-4fd8-9b2c-8d7e6f5a4b3c"
	handler := NewCORSHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), []string{origin})
	request := httptest.NewRequest(http.MethodGet, "/shirts", nil)
	request.Header.Set("Origin", origin)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Access-Control-Allow-Origin"); got != origin {
		t.Errorf("Access-Control-Allow-Origin = %q, want %q", got, origin)
	}
}

func TestCORSHandler_DoesNotAllowUnconfiguredOrigin(t *testing.T) {
	handler := NewCORSHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), []string{"http://localhost:5173"})
	request := httptest.NewRequest(http.MethodOptions, "/shirts", nil)
	request.Header.Set("Origin", "https://unexpected.example")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Errorf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if got := response.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("Access-Control-Allow-Origin = %q, want empty", got)
	}
	if got := response.Header().Get("Access-Control-Allow-Methods"); got != "" {
		t.Errorf("Access-Control-Allow-Methods = %q, want empty", got)
	}
	if got := response.Header().Get("Vary"); got != "Origin" {
		t.Errorf("Vary = %q, want Origin", got)
	}
}
