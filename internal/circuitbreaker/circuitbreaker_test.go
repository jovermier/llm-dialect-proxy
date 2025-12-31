package circuitbreaker

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCircuitBreaker_InitialState(t *testing.T) {
	cb := NewCircuitBreaker("test", Config{
		MaxRequests: 1,
		Interval:    0,
		Timeout:     time.Second,
		ReadyToTrip: func(counts Counts) bool { return true },
	})

	if cb.Name() != "test" {
		t.Errorf("Expected name 'test', got %s", cb.Name())
	}

	if cb.State() != StateClosed {
		t.Errorf("Expected initial state to be closed, got %s", cb.State())
	}
}

func TestCircuitBreaker_Execute_Success(t *testing.T) {
	cb := NewCircuitBreaker("test", Config{
		MaxRequests: 1,
		Interval:    0,
		Timeout:     time.Second,
	})

	result, err := cb.Execute(func() (interface{}, error) {
		return "success", nil
	})

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if result != "success" {
		t.Errorf("Expected 'success', got %v", result)
	}

	if cb.State() != StateClosed {
		t.Errorf("Expected state to remain closed, got %s", cb.State())
	}
}

func TestCircuitBreaker_Execute_Failure(t *testing.T) {
	var tripCount int
	cb := NewCircuitBreaker("test", Config{
		MaxRequests: 1,
		Interval:    0,
		Timeout:     time.Second,
		ReadyToTrip: func(counts Counts) bool {
			tripCount++
			return counts.ConsecutiveFailures >= 3
		},
	})

	// Execute 3 failing requests
	for i := 0; i < 3; i++ {
		_, err := cb.Execute(func() (interface{}, error) {
			return nil, errors.New("test error")
		})

		// The request should fail (wrapped error)
		if err == nil {
			t.Errorf("Expected error for request %d", i)
		}
	}

	// Circuit breaker should be open now after 3 consecutive failures
	if cb.State() != StateOpen {
		t.Errorf("Expected state to be open after 3 failures, got %s", cb.State())
	}

	// Next request should fail with ErrOpenState
	_, err := cb.Execute(func() (interface{}, error) {
		return "success", nil
	})

	if err != ErrOpenState {
		t.Errorf("Expected ErrOpenState, got %v", err)
	}

	// ReadyToTrip should have been called when checking if we should trip
	if tripCount == 0 {
		t.Error("Expected ReadyToTrip to be called")
	}
}

func TestCircuitBreaker_Timeout(t *testing.T) {
	cb := NewCircuitBreaker("test", Config{
		MaxRequests: 1,
		Interval:    0,
		Timeout:     100 * time.Millisecond,
		ReadyToTrip: func(counts Counts) bool { return true },
	})

	// Force open state
	cb.forceSetState(StateOpen, time.Now())

	if cb.State() != StateOpen {
		t.Errorf("Expected state to be open, got %s", cb.State())
	}

	// Wait for timeout
	time.Sleep(150 * time.Millisecond)

	// Should be half-open now
	if cb.State() != StateHalfOpen {
		t.Errorf("Expected state to be half-open after timeout, got %s", cb.State())
	}
}

func TestCircuitBreaker_HalfOpen(t *testing.T) {
	cb := NewCircuitBreaker("test", Config{
		MaxRequests: 2,
		Interval:    0,
		Timeout:     100 * time.Millisecond,
		ReadyToTrip: func(counts Counts) bool { return true },
	})

	// Force open then half-open state
	cb.forceSetState(StateOpen, time.Now())
	time.Sleep(150 * time.Millisecond)

	if cb.State() != StateHalfOpen {
		t.Errorf("Expected state to be half-open, got %s", cb.State())
	}

	// First successful request
	_, err := cb.Execute(func() (interface{}, error) {
		return "success", nil
	})

	if err != nil {
		t.Errorf("Unexpected error in half-open state: %v", err)
	}

	// Second successful request should close the circuit
	_, err = cb.Execute(func() (interface{}, error) {
		return "success", nil
	})

	if err != nil {
		t.Errorf("Unexpected error in half-open state: %v", err)
	}

	if cb.State() != StateClosed {
		t.Errorf("Expected state to be closed after successful requests, got %s", cb.State())
	}
}

func TestCircuitBreaker_Reset(t *testing.T) {
	cb := NewCircuitBreaker("test", Config{
		MaxRequests: 1,
		Interval:    0,
		Timeout:     time.Second,
	})

	// Execute some requests to change counts
	cb.Execute(func() (interface{}, error) { return "success", nil })
	cb.Execute(func() (interface{}, error) { return nil, errors.New("error") })

	counts := cb.Counts()
	if counts.Requests != 2 {
		t.Errorf("Expected 2 requests, got %d", counts.Requests)
	}

	// Reset the circuit breaker
	cb.Reset()

	counts = cb.Counts()
	if counts.Requests != 0 {
		t.Errorf("Expected 0 requests after reset, got %d", counts.Requests)
	}

	if cb.State() != StateClosed {
		t.Errorf("Expected state to be closed after reset, got %s", cb.State())
	}
}

func TestCircuitBreaker_ExecuteWithContext(t *testing.T) {
	cb := NewCircuitBreaker("test", Config{
		MaxRequests: 1,
		Interval:    0,
		Timeout:     time.Second,
	})

	// Test successful request
	result, err := cb.ExecuteWithContext(context.Background(), func(ctx context.Context) (interface{}, error) {
		return "success", nil
	})

	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if result != "success" {
		t.Errorf("Expected 'success', got %v", result)
	}

	// Test context cancellation
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	time.Sleep(20 * time.Millisecond) // Ensure context times out

	_, err = cb.ExecuteWithContext(ctx, func(ctx context.Context) (interface{}, error) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			return "success", nil
		}
	})

	if err == nil || !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Expected context cancellation error, got %v", err)
	}
}

func TestCircuitBreaker_StateChanges(t *testing.T) {
	var changes []struct {
		name string
		from State
		to   State
	}

	cb := NewCircuitBreaker("test", Config{
		MaxRequests: 1,
		Interval:    0,
		Timeout:     50 * time.Millisecond,
		ReadyToTrip: func(counts Counts) bool { return counts.ConsecutiveFailures >= 1 },
		OnStateChange: func(name string, from State, to State) {
			changes = append(changes, struct {
				name string
				from State
				to   State
			}{name, from, to})
		},
	})

	// Force a failure to open the circuit
	_, err := cb.Execute(func() (interface{}, error) {
		return nil, errors.New("test error")
	})
	if err == nil {
		t.Error("Expected error from first request")
	}

	// Check that we got the first state change
	if len(changes) < 1 {
		t.Error("Expected at least 1 state change")
	} else if changes[0].from != StateClosed || changes[0].to != StateOpen {
		t.Errorf("Expected state change from closed to open, got %v", changes[0])
	}

	// Manually open the circuit to ensure we're in the right state
	cb.forceSetState(StateOpen, time.Now())

	// Wait for timeout to half-open
	time.Sleep(60 * time.Millisecond)

	// currentState should trigger the state change to half-open
	state := cb.State()
	if state != StateHalfOpen {
		t.Errorf("Expected state to be half-open, got %s", state)
	}

	// Now check for the second state change
	if len(changes) < 2 {
		t.Error("Expected at least 2 state changes")
	} else if changes[1].from != StateOpen || changes[1].to != StateHalfOpen {
		t.Errorf("Expected state change from open to half-open, got %v", changes[1])
	}
}

func TestCircuitBreakerGroup(t *testing.T) {
	group := NewCircuitBreakerGroup()

	cfg := Config{
		MaxRequests: 1,
		Interval:    0,
		Timeout:     time.Second,
	}

	// Get first circuit breaker
	cb1 := group.Get("breaker1", cfg)
	if cb1 == nil {
		t.Error("Expected non-nil circuit breaker")
	}

	// Get the same circuit breaker again
	cb1Again := group.Get("breaker1", cfg)
	if cb1 != cb1Again {
		t.Error("Expected same circuit breaker instance")
	}

	// Get a different circuit breaker
	cb2 := group.Get("breaker2", cfg)
	if cb2 == nil || cb2 == cb1 {
		t.Error("Expected different non-nil circuit breaker")
	}

	// Get all circuit breakers
	all := group.GetAll()
	if len(all) != 2 {
		t.Errorf("Expected 2 circuit breakers, got %d", len(all))
	}

	// Reset all
	cb1.Execute(func() (interface{}, error) { return "success", nil })
	cb2.Execute(func() (interface{}, error) { return "success", nil })

	group.ResetAll()

	counts1 := cb1.Counts()
	counts2 := cb2.Counts()

	if counts1.Requests != 0 || counts2.Requests != 0 {
		t.Error("Expected all counts to be reset")
	}
}

func TestDefaultReadyToTrip(t *testing.T) {
	tests := []struct {
		name     string
		counts   Counts
		expected bool
	}{
		{
			name: "No failures",
			counts: Counts{
				ConsecutiveFailures: 0,
			},
			expected: false,
		},
		{
			name: "5 failures",
			counts: Counts{
				ConsecutiveFailures: 5,
			},
			expected: false,
		},
		{
			name: "6 failures",
			counts: Counts{
				ConsecutiveFailures: 6,
			},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := DefaultReadyToTrip(tt.counts)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// Helper method for testing
func (cb *CircuitBreaker) forceSetState(state State, now time.Time) {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()
	cb.setState(state, now)
}

// Benchmark
func BenchmarkCircuitBreaker_Execute(b *testing.B) {
	cb := NewCircuitBreaker("bench", Config{
		MaxRequests: 100,
		Interval:    0,
		Timeout:     time.Second,
	})

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_, err := cb.Execute(func() (interface{}, error) {
				return "success", nil
			})
			if err != nil {
				b.Fatal(err)
			}
		}
	})
}