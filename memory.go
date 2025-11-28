package limiter

import (
	"context"
	"sync"
	"time"
)

// --- In-Memory Implementation ---
type MemoryStore struct {
	mu       sync.RWMutex
	counters map[string]map[int64]int64
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		counters: make(map[string]map[int64]int64),
	}
}

func (s *MemoryStore) Allow(ctx context.Context, key string, limit int64, window time.Duration, weight float64) (bool, int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	currWindow := now.Truncate(window).UnixNano()
	prevWindow := now.Add(-window).Truncate(window).UnixNano()

	if _, exists := s.counters[key]; !exists {
		s.counters[key] = make(map[int64]int64)
	}

	currCount := s.counters[key][currWindow]
	prevCount := s.counters[key][prevWindow]

	// Cleanup
	for t := range s.counters[key] {
		if t != currWindow && t != prevWindow {
			delete(s.counters[key], t)
		}
	}

	// Calculation
	// estimated_usage = (prev * weight) + curr
	estimated := (float64(prevCount) * weight) + float64(currCount)

	// Check if adding 1 would exceed limit
	if estimated < float64(limit) {
		s.counters[key][currWindow]++

		// Recalculate remaining based on new value
		newUsage := (float64(prevCount) * weight) + float64(currCount+1)
		remaining := int64(float64(limit) - newUsage)
		if remaining < 0 {
			remaining = 0
		}

		return true, remaining, nil
	}

	return false, 0, nil
}
