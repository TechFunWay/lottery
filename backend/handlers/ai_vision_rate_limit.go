package handlers

import (
	"sync"
	"time"
)

type aiVisionRateLimiter struct {
	mu     sync.Mutex
	events map[uint][]time.Time
	limit  int
	window time.Duration
}

func newAIVisionRateLimiter(limit int, window time.Duration) *aiVisionRateLimiter {
	return &aiVisionRateLimiter{
		events: make(map[uint][]time.Time),
		limit:  limit,
		window: window,
	}
}

func (l *aiVisionRateLimiter) Allow(userID uint) bool {
	now := time.Now()
	cutoff := now.Add(-l.window)
	l.mu.Lock()
	defer l.mu.Unlock()

	list := l.events[userID]
	kept := list[:0]
	for _, t := range list {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.limit {
		l.events[userID] = kept
		return false
	}
	l.events[userID] = append(kept, now)
	return true
}

var aiVisionRecognizeLimiter = newAIVisionRateLimiter(30, time.Minute)
