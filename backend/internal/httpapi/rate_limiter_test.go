package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPublishRateLimiter_ResetsAfterOneHour(t *testing.T) {
	now := time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	limiter := newPublishRateLimiter(func() time.Time { return now })

	for attempt := 0; attempt < publishRequestLimit; attempt++ {
		if allowed, _ := limiter.allow("192.0.2.1"); !allowed {
			t.Fatalf("attempt %d was unexpectedly rejected", attempt+1)
		}
	}
	if allowed, retryAfter := limiter.allow("192.0.2.1"); allowed || retryAfter != time.Hour {
		t.Fatalf("over-limit result = (%t, %s), want (false, 1h)", allowed, retryAfter)
	}

	now = now.Add(time.Hour)
	if allowed, retryAfter := limiter.allow("192.0.2.1"); !allowed || retryAfter != 0 {
		t.Fatalf("attempt after reset = (%t, %s), want (true, 0)", allowed, retryAfter)
	}
}

func TestClientIPFromRequest(t *testing.T) {
	tests := []struct {
		name             string
		remoteAddr       string
		forwardedFor     []string
		trustedProxyHops int
		want             string
	}{
		{
			name:         "direct connection ignores forwarded header",
			remoteAddr:   "192.0.2.10:1234",
			forwardedFor: []string{"203.0.113.10"},
			want:         "192.0.2.10",
		},
		{
			name:             "one trusted proxy uses rightmost forwarded address",
			remoteAddr:       "10.0.0.1:1234",
			forwardedFor:     []string{"198.51.100.1, 203.0.113.10"},
			trustedProxyHops: 1,
			want:             "203.0.113.10",
		},
		{
			name:             "two trusted proxies ignore spoofed left entries",
			remoteAddr:       "10.0.0.1:1234",
			forwardedFor:     []string{"198.51.100.1, 203.0.113.10, 192.0.2.20"},
			trustedProxyHops: 2,
			want:             "203.0.113.10",
		},
		{
			name:             "multiple forwarded header lines are combined in order",
			remoteAddr:       "10.0.0.1:1234",
			forwardedFor:     []string{"198.51.100.1", "203.0.113.10"},
			trustedProxyHops: 1,
			want:             "203.0.113.10",
		},
		{
			name:             "missing forwarded header fails closed",
			remoteAddr:       "10.0.0.1:1234",
			trustedProxyHops: 1,
			want:             "unknown",
		},
		{
			name:             "too few forwarded entries fails closed",
			remoteAddr:       "10.0.0.1:1234",
			forwardedFor:     []string{"203.0.113.10"},
			trustedProxyHops: 2,
			want:             "unknown",
		},
		{
			name:             "invalid selected forwarded entry fails closed",
			remoteAddr:       "10.0.0.1:1234",
			forwardedFor:     []string{"203.0.113.10, not-an-ip"},
			trustedProxyHops: 1,
			want:             "unknown",
		},
		{
			name:             "forwarded address with port is normalized",
			remoteAddr:       "10.0.0.1:1234",
			forwardedFor:     []string{"203.0.113.10:4321"},
			trustedProxyHops: 1,
			want:             "203.0.113.10",
		},
		{
			name:       "IPv6 remote address is normalized",
			remoteAddr: "[2001:db8::1]:1234",
			want:       "2001:db8::1",
		},
		{
			name:       "invalid remote address falls back to unknown",
			remoteAddr: "not-an-ip",
			want:       "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/shirts", nil)
			request.RemoteAddr = tt.remoteAddr
			for _, headerValue := range tt.forwardedFor {
				request.Header.Add("X-Forwarded-For", headerValue)
			}

			if got := clientIPFromRequest(request, tt.trustedProxyHops); got != tt.want {
				t.Errorf("clientIPFromRequest() = %q, want %q", got, tt.want)
			}
		})
	}
}
