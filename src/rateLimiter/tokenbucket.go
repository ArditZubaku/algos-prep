package ratelimiter

import (
	"sync"
	"time"
)

type TokenBucket struct {
	mu         sync.Mutex
	capacity   float64
	tokens     float64
	refillRate float64
	lastRefill time.Time
}

func NewTokenBucket(rate float64, burst float64) *TokenBucket {
	return &TokenBucket{
		mu:         sync.Mutex{},
		tokens:     burst,
		refillRate: rate,
		capacity:   burst,
		lastRefill: time.Now(),
	}
}

func (t *TokenBucket) Allow() bool {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := time.Now()
	timePassed := now.Sub(t.lastRefill).Seconds()
	toAdd := timePassed * t.refillRate

	if toAdd > 0 {
		t.tokens = min(t.capacity, t.tokens+toAdd)
		t.lastRefill = now
	}

	if t.tokens > 0 {
		t.tokens--
		return true
	}

	return false
}
