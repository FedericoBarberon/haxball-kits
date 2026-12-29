package httpapi

import (
	"haxball-kits/internal/repository"
	"time"
)

type ShirtHandler struct {
	repo               repository.ShirtRepository
	now                func() time.Time
	newToken           func() string
	publishRateLimiter *publishRateLimiter
}

func NewShirtHandler(repo repository.ShirtRepository, now func() time.Time, newToken func() string) *ShirtHandler {
	return &ShirtHandler{
		repo:               repo,
		now:                now,
		newToken:           newToken,
		publishRateLimiter: newPublishRateLimiter(now),
	}
}
