package advanced

import (
	"fmt"
	"sync"
	"time"
)

type LeakyBucket struct {
	Capacity int64
	LeakRate time.Duration
	Tokens   int64
	LastLeak time.Time
	Mu       sync.Mutex
}

func NewLeakyBucket(capacity int64, leakRate time.Duration) *LeakyBucket {
	if capacity < 0 {
		capacity = 0
	}
	if leakRate <= 0 {
		leakRate = time.Nanosecond
	}

	now := time.Now()
	return &LeakyBucket{
		Capacity: capacity,
		LeakRate: leakRate,
		Tokens:   capacity,
		LastLeak: now,
	}
}

func (lb *LeakyBucket) Allow() bool {
	lb.Mu.Lock()
	defer lb.Mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(lb.LastLeak)

	if elapsed >= lb.LeakRate {
		add := int64(elapsed / lb.LeakRate)
		lb.Tokens += add
		if lb.Tokens > lb.Capacity {
			lb.Tokens = lb.Capacity
		}

		remainder := elapsed % lb.LeakRate
		lb.LastLeak = now.Add(-remainder)
	}

	if lb.Tokens > 0 {
		lb.Tokens--
		return true
	}
	return false
}

func leakyBucket() {
	lb := NewLeakyBucket(5, 500*time.Millisecond)

	for range 10 {
		if lb.Allow() {
			fmt.Println("Allowed")
		} else {
			fmt.Println("Denied")
		}
		time.Sleep(200 * time.Millisecond)
	}
}
