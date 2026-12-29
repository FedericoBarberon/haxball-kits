package httpapi

import (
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
