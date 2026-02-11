package advanced

import (
	"fmt"
	"sync"
	"time"
)

type RateLimiterFW struct {
	mu        sync.Mutex
	count     int64
	limit     int64
	window    time.Duration
	resetTime time.Time
}

func NewRateLimiterFW(limit int64, window time.Duration) *RateLimiterFW {
	return &RateLimiterFW{
		limit:  limit,
		window: window,
	}
}

func (rl *RateLimiterFW) Allow() bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	if now.After(rl.resetTime) {
		rl.resetTime = now.Add(rl.window)
		rl.count = 0
	}

	if rl.count < rl.limit {
		rl.count++
		return true
	}
	return false
}

func fixedWindow() {
	rateLimiter := NewRateLimiterFW(3, time.Second)

	for range 10 {
		if rateLimiter.Allow() {
			fmt.Println("Allowed")
		} else {
			fmt.Println("Denied")
		}
		time.Sleep(200 * time.Millisecond)
	}
}
