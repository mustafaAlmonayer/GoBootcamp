package advanced

import "time"

type RateLimiterTB struct {
	Tokens     chan struct{}
	RefillTime time.Duration
}

func NewRateLimiter(ratelimit int, refillTime time.Duration) *RateLimiterTB {
	rl := &RateLimiterTB{
		Tokens:     make(chan struct{}, ratelimit),
		RefillTime: refillTime,
	}
	for range ratelimit {
		rl.Tokens <- struct{}{}
	}
	go rl.startRefill()
	return rl
}

func (rl *RateLimiterTB) startRefill() {
	ticker := time.NewTicker(rl.RefillTime)
	defer ticker.Stop()
	for range ticker.C {
		select {
		case rl.Tokens <- struct{}{}:
		default:
		}
	}
}

func (rl *RateLimiterTB) Allow() bool {
	select {
	case <-rl.Tokens:
		return true
	default:
		return false
	}
}

func tokenBucketAlgo() {
	rateLimiter := NewRateLimiter(5, time.Second)

	for range 16 {
		if rateLimiter.Allow() {
			println("Request allowed")
		} else {
			println("Request denied")
		}
		time.Sleep(200 * time.Millisecond)
	}
}
