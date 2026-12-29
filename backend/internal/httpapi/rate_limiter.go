package httpapi

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	publishRequestLimit  = 20
	publishRequestWindow = time.Hour
	// maxTrackedPublishClients bounds limiter memory and fails closed for new IPs when full.
	maxTrackedPublishClients = 4096
)

type publishWindow struct {
	count   int
	resetAt time.Time
}

type publishRateLimiter struct {
	mu      sync.Mutex
	now     func() time.Time
	windows map[string]publishWindow
}

func newPublishRateLimiter(now func() time.Time) *publishRateLimiter {
	return &publishRateLimiter{
		now:     now,
		windows: make(map[string]publishWindow),
	}
}

func (l *publishRateLimiter) allow(clientIP string) (bool, time.Duration) {
	now := l.now()
	l.mu.Lock()
	defer l.mu.Unlock()

	for ip, window := range l.windows {
		if !now.Before(window.resetAt) {
			delete(l.windows, ip)
		}
	}

	if window, ok := l.windows[clientIP]; ok {
		if window.count >= publishRequestLimit {
			return false, window.resetAt.Sub(now)
		}
		window.count++
		l.windows[clientIP] = window
		return true, 0
	}

	if len(l.windows) >= maxTrackedPublishClients {
		return false, publishRequestWindow
	}
	l.windows[clientIP] = publishWindow{
		count:   1,
		resetAt: now.Add(publishRequestWindow),
	}
	return true, 0
}

func clientIPFromRequest(r *http.Request, trustedProxyHops int) string {
	if trustedProxyHops > 0 {
		return clientIPFromForwardedFor(r.Header.Values("X-Forwarded-For"), trustedProxyHops)
	}
	return parseClientIP(r.RemoteAddr)
}

func clientIPFromForwardedFor(headerValues []string, trustedProxyHops int) string {
	var forwarded []string
	for _, value := range headerValues {
		for _, part := range strings.Split(value, ",") {
			forwarded = append(forwarded, strings.TrimSpace(part))
		}
	}
	if len(forwarded) < trustedProxyHops {
		return "unknown"
	}
	clientIndex := len(forwarded) - trustedProxyHops
	if clientIndex < 0 || clientIndex >= len(forwarded) {
		return "unknown"
	}
	ip := parseClientIP(forwarded[clientIndex])
	if ip == "unknown" {
		return "unknown"
	}
	return ip
}

func parseClientIP(value string) string {
	value = strings.TrimSpace(value)
	host := value
	if parsedHost, _, err := net.SplitHostPort(value); err == nil {
		host = parsedHost
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.String()
	}
	return "unknown"
}
