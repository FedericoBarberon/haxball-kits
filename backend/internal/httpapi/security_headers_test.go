package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecurityHeadersHandler_SetsHeadersOnAllResponses(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusNoContent, http.StatusTooManyRequests} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			handler := NewSecurityHeadersHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
			}))
			request := httptest.NewRequest(http.MethodGet, "/shirts", nil)
			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != status {
				t.Fatalf("status = %d, want %d", response.Code, status)
			}
			if got := response.Header().Get("Cache-Control"); got != "no-store" {
				t.Errorf("Cache-Control = %q, want no-store", got)
			}
			if got := response.Header().Get("X-Content-Type-Options"); got != "nosniff" {
				t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
			}
		})
	}
}
