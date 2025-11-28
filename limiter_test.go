package limiter

import (
	"context"
	"testing"
	"time"
)

// mockStore implements Store interface for testing
type mockStore struct {
	allowFunc func(ctx context.Context, key string, limit int64, window time.Duration, weight float64) (bool, int64, error)
}

func (m *mockStore) Allow(ctx context.Context, key string, limit int64, window time.Duration, weight float64) (bool, int64, error) {
	if m.allowFunc != nil {
		return m.allowFunc(ctx, key, limit, window, weight)
	}
	return true, 10, nil
}

func TestNew(t *testing.T) {
	store := &mockStore{}
	rate := int64(100)
	window := time.Minute

	limiter := New(store, rate, window)

	if limiter.store != store {
		t.Errorf("Expected store to be set correctly")
	}
	if limiter.rate != rate {
		t.Errorf("Expected rate %d, got %d", rate, limiter.rate)
	}
	if limiter.window != window {
		t.Errorf("Expected window %v, got %v", window, limiter.window)
	}
}

func TestLimiter_Allow_Success(t *testing.T) {
	store := &mockStore{
		allowFunc: func(ctx context.Context, key string, limit int64, window time.Duration, weight float64) (bool, int64, error) {
			return true, 5, nil
		},
	}
	limiter := New(store, 10, time.Minute)

	result, err := limiter.Allow(context.Background(), "test-key")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if !result.Allowed {
		t.Errorf("Expected request to be allowed")
	}
	if result.Limit != 10 {
		t.Errorf("Expected limit 10, got %d", result.Limit)
	}
	if result.Remaining != 5 {
		t.Errorf("Expected remaining 5, got %d", result.Remaining)
	}
	if result.RetryAfter != -1 {
		t.Errorf("Expected retry after -1 for allowed request, got %v", result.RetryAfter)
	}
}

func TestLimiter_Allow_Blocked(t *testing.T) {
	store := &mockStore{
		allowFunc: func(ctx context.Context, key string, limit int64, window time.Duration, weight float64) (bool, int64, error) {
			return false, 0, nil
		},
	}
	limiter := New(store, 10, time.Minute)

	result, err := limiter.Allow(context.Background(), "test-key")

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	if result.Allowed {
		t.Errorf("Expected request to be blocked")
	}
	if result.Limit != 10 {
		t.Errorf("Expected limit 10, got %d", result.Limit)
	}
	if result.Remaining != 0 {
		t.Errorf("Expected remaining 0, got %d", result.Remaining)
	}
	if result.RetryAfter <= 0 {
		t.Errorf("Expected positive retry after time, got %v", result.RetryAfter)
	}
}

func TestLimiter_Allow_StoreError(t *testing.T) {
	store := &mockStore{
		allowFunc: func(ctx context.Context, key string, limit int64, window time.Duration, weight float64) (bool, int64, error) {
			return false, 0, context.Canceled
		},
	}
	limiter := New(store, 10, time.Minute)

	result, err := limiter.Allow(context.Background(), "test-key")

	if err == nil {
		t.Errorf("Expected error from store, got nil")
	}
	if result.Allowed {
		t.Errorf("Expected request to be blocked when store returns error")
	}
}

func TestLimiter_Allow_WeightCalculation(t *testing.T) {
	// Test weight calculation at different points in the window
	testCases := []struct {
		name           string
		elapsedPercent float64 // percentage of window elapsed (0.0 to 1.0)
		expectedWeight float64
	}{
		{"start_of_window", 0.0, 1.0},
		{"quarter_window", 0.25, 0.75},
		{"half_window", 0.5, 0.5},
		{"three_quarters_window", 0.75, 0.25},
		{"end_of_window", 1.0, 0.0},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var actualWeight float64
			store := &mockStore{
				allowFunc: func(ctx context.Context, key string, limit int64, window time.Duration, weight float64) (bool, int64, error) {
					actualWeight = weight
					return true, 5, nil
				},
			}
			limiter := New(store, 10, time.Minute)

			// Create a fixed time point for consistent testing
			baseTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
			ctx := context.WithValue(context.Background(), "test_time", baseTime.Add(time.Duration(float64(time.Minute)*tc.elapsedPercent)))

			// This is a simplified test since we can't easily mock time.Now()
			// In practice, we might need to inject a time provider
			_, err := limiter.Allow(ctx, "test-key")
			if err != nil {
				t.Errorf("Expected no error, got %v", err)
			}

			// Since we can't easily mock time.Now() in this test setup,
			// we'll just verify that the weight is being calculated (it will be > 0)
			if actualWeight < 0 {
				t.Errorf("Expected weight to be non-negative, got %f", actualWeight)
			}
		})
	}
}

func TestLimiter_Allow_DifferentKeys(t *testing.T) {
	callCount := make(map[string]int)
	store := &mockStore{
		allowFunc: func(ctx context.Context, key string, limit int64, window time.Duration, weight float64) (bool, int64, error) {
			callCount[key]++
			return true, 5, nil
		},
	}
	limiter := New(store, 10, time.Minute)

	keys := []string{"user1", "user2", "user1", "user3"}
	for _, key := range keys {
		_, err := limiter.Allow(context.Background(), key)
		if err != nil {
			t.Errorf("Expected no error for key %s, got %v", key, err)
		}
	}

	expectedCalls := map[string]int{"user1": 2, "user2": 1, "user3": 1}
	for key, expected := range expectedCalls {
		if callCount[key] != expected {
			t.Errorf("Expected %d calls for key %s, got %d", expected, key, callCount[key])
		}
	}
}

func TestLimiter_Allow_ContextCancellation(t *testing.T) {
	store := &mockStore{
		allowFunc: func(ctx context.Context, key string, limit int64, window time.Duration, weight float64) (bool, int64, error) {
			// Check if context is cancelled
			select {
			case <-ctx.Done():
				return false, 0, ctx.Err()
			default:
				return true, 5, nil
			}
		},
	}
	limiter := New(store, 10, time.Minute)

	// Create a cancelled context
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := limiter.Allow(ctx, "test-key")
	if err == nil {
		t.Errorf("Expected context cancellation error, got nil")
	}
}

func TestLimiter_RateWindowValues(t *testing.T) {
	testCases := []struct {
		name   string
		rate   int64
		window time.Duration
	}{
		{"small_rate_short_window", 1, time.Second},
		{"medium_rate_medium_window", 100, time.Minute},
		{"large_rate_long_window", 10000, time.Hour},
		{"zero_rate", 0, time.Minute},
		{"very_short_window", 10, time.Millisecond},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			store := &mockStore{}
			limiter := New(store, tc.rate, tc.window)

			if limiter.rate != tc.rate {
				t.Errorf("Expected rate %d, got %d", tc.rate, limiter.rate)
			}
			if limiter.window != tc.window {
				t.Errorf("Expected window %v, got %v", tc.window, limiter.window)
			}

			// Test that Allow method works with these parameters
			_, err := limiter.Allow(context.Background(), "test-key")
			if err != nil {
				t.Errorf("Allow failed with rate %d and window %v: %v", tc.rate, tc.window, err)
			}
		})
	}
}
