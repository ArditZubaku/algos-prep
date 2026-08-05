package ratelimiter

import (
	"container/list"
	"sync"
	"time"
)

type SlidingWindow struct {
	mu       sync.Mutex
	window   time.Duration
	maxReqs  int
	requests *list.List
}

func NewSlidingWindow(
	maxReqs int,
	window time.Duration,
) *SlidingWindow {
	return &SlidingWindow{
		window:   window,
		maxReqs:  maxReqs,
		requests: list.New(),
	}
}

func (s *SlidingWindow) Allow() bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-s.window)

	for s.requests.Len() > 0 {
		front := s.requests.Front()
		if front.Value.(time.Time).Before(cutoff) {
			s.requests.Remove(front)
		} else {
			break
		}
	}

	if s.requests.Len() < s.maxReqs {
		s.requests.PushBack(now)
		return true
	}

	return false
}
