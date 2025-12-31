package circuitbreaker

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// State represents the state of the circuit breaker
type State int

const (
	StateClosed State = iota
	StateHalfOpen
	StateOpen
)

func (s State) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateHalfOpen:
		return "half-open"
	case StateOpen:
		return "open"
	default:
		return "unknown"
	}
}

// Config holds configuration for the circuit breaker
type Config struct {
	// MaxRequests is the maximum number of requests allowed while in half-open state
	MaxRequests uint32
	// Interval is the cyclic period of the closed state for Clear to run
	Interval time.Duration
	// Timeout is how long to wait for the open state to transition to half-open
	Timeout time.Duration
	// ReadyToTrip is called with a copy of the Counts whenever a request fails in the closed state
	ReadyToTrip func(counts Counts) bool
	// OnStateChange is called whenever the state of the CircuitBreaker changes
	OnStateChange func(name string, from State, to State)
}

// Counts holds the numbers of requests and their successes/failures
type Counts struct {
	Requests             uint32
	TotalSuccesses       uint32
	TotalFailures        uint32
	ConsecutiveSuccesses uint32
	ConsecutiveFailures  uint32
}

// CircuitBreaker is a state machine to prevent sending requests that are likely to fail
type CircuitBreaker struct {
	name          string
	maxRequests   uint32
	interval      time.Duration
	timeout       time.Duration
	readyToTrip   func(counts Counts) bool
	onStateChange func(name string, from State, to State)

	mutex      sync.Mutex
	state      State
	generation uint64
	counts     Counts
	expiry     time.Time
}

// NewCircuitBreaker creates a new CircuitBreaker with the given configuration
func NewCircuitBreaker(name string, cfg Config) *CircuitBreaker {
	cb := &CircuitBreaker{
		name:        name,
		maxRequests: cfg.MaxRequests,
		interval:    cfg.Interval,
		timeout:     cfg.Timeout,
		readyToTrip: cfg.ReadyToTrip,
		onStateChange: func(name string, from State, to State) {
			if cfg.OnStateChange != nil {
				cfg.OnStateChange(name, from, to)
			}
		},
	}

	if cfg.MaxRequests == 0 {
		cb.maxRequests = 1
	}

	if cfg.Interval <= 0 {
		cb.interval = 60 * time.Second
	}

	if cfg.Timeout <= 0 {
		cb.timeout = 60 * time.Second
	}

	if cb.readyToTrip == nil {
		cb.readyToTrip = DefaultReadyToTrip
	}

	cb.toNewGeneration(time.Now())

	return cb
}

// DefaultReadyToTrip is the default ReadyToTrip function
func DefaultReadyToTrip(counts Counts) bool {
	return counts.ConsecutiveFailures > 5
}

// Execute runs the given request if the CircuitBreaker accepts it
func (cb *CircuitBreaker) Execute(req func() (interface{}, error)) (interface{}, error) {
	generation, err := cb.beforeRequest()
	if err != nil {
		return nil, err
	}

	result, reqErr := req()
	success := reqErr == nil
	cb.afterRequest(generation, success)

	if reqErr != nil {
		return nil, fmt.Errorf("circuit breaker request failed: %w", reqErr)
	}

	return result, nil
}

// ExecuteWithContext runs the given request if the CircuitBreaker accepts it
// It also respects context cancellation
func (cb *CircuitBreaker) ExecuteWithContext(ctx context.Context, req func(context.Context) (interface{}, error)) (interface{}, error) {
	generation, err := cb.beforeRequest()
	if err != nil {
		return nil, err
	}

	done := make(chan struct{})
	var result interface{}
	var reqErr error

	go func() {
		defer close(done)
		result, reqErr = req(ctx)
	}()

	select {
	case <-done:
		cb.afterRequest(generation, reqErr == nil)
		if reqErr != nil {
			return nil, fmt.Errorf("circuit breaker request failed: %w", reqErr)
		}
		return result, nil
	case <-ctx.Done():
		cb.afterRequest(generation, false)
		return nil, fmt.Errorf("circuit breaker request canceled: %w", ctx.Err())
	}
}

// Name returns the name of the CircuitBreaker
func (cb *CircuitBreaker) Name() string {
	return cb.name
}

// State returns the current state of the CircuitBreaker
func (cb *CircuitBreaker) State() State {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()

	now := time.Now()
	state, _ := cb.currentState(now)
	return state
}

// Counts returns the internal counts
func (cb *CircuitBreaker) Counts() Counts {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()

	return cb.counts
}

// Reset resets all counts and transitions the CircuitBreaker to the closed state
func (cb *CircuitBreaker) Reset() {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()

	cb.toNewGeneration(time.Now())
}

// beforeRequest checks if the request should proceed
func (cb *CircuitBreaker) beforeRequest() (uint64, error) {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()

	now := time.Now()
	state, generation := cb.currentState(now)

	if state == StateOpen {
		return generation, ErrOpenState
	} else if state == StateHalfOpen && cb.counts.Requests >= cb.maxRequests {
		return generation, ErrTooManyRequests
	}

	cb.counts.Requests++
	return generation, nil
}

// afterRequest updates the CircuitBreaker state after a request
func (cb *CircuitBreaker) afterRequest(before uint64, success bool) {
	cb.mutex.Lock()
	defer cb.mutex.Unlock()

	now := time.Now()
	state, generation := cb.currentState(now)
	if generation != before {
		return
	}

	if success {
		cb.onSuccess(state, now)
	} else {
		cb.onFailure(state, now)
	}
}

// onSuccess handles a successful request
func (cb *CircuitBreaker) onSuccess(state State, now time.Time) {
	cb.counts.TotalSuccesses++
	cb.counts.ConsecutiveSuccesses++
	cb.counts.ConsecutiveFailures = 0

	if state == StateHalfOpen && cb.counts.ConsecutiveSuccesses >= cb.maxRequests {
		cb.setState(StateClosed, now)
	}
}

// onFailure handles a failed request
func (cb *CircuitBreaker) onFailure(state State, now time.Time) {
	cb.counts.TotalFailures++
	cb.counts.ConsecutiveFailures++
	cb.counts.ConsecutiveSuccesses = 0

	if cb.readyToTrip(cb.counts) {
		cb.setState(StateOpen, now)
	}
}

// currentState returns the current state and generation
func (cb *CircuitBreaker) currentState(now time.Time) (State, uint64) {
	switch cb.state {
	case StateClosed:
		if !cb.expiry.IsZero() && cb.expiry.Before(now) {
			cb.toNewGeneration(now)
		}
	case StateOpen:
		if cb.expiry.Before(now) {
			cb.setState(StateHalfOpen, now)
		}
	}
	return cb.state, cb.generation
}

// setState sets the new state
func (cb *CircuitBreaker) setState(state State, now time.Time) {
	if cb.state == state {
		return
	}

	prev := cb.state
	cb.state = state

	cb.toNewGeneration(now)

	cb.onStateChange(cb.name, prev, state)
}

// toNewGeneration resets counts and sets a new expiry
func (cb *CircuitBreaker) toNewGeneration(now time.Time) {
	cb.generation++
	cb.counts = Counts{}

	var zero time.Time
	switch cb.state {
	case StateClosed:
		if cb.interval == 0 {
			cb.expiry = zero
		} else {
			cb.expiry = now.Add(cb.interval)
		}
	case StateOpen:
		cb.expiry = now.Add(cb.timeout)
	default: // StateHalfOpen
		cb.expiry = zero
	}
}

// Errors
var (
	ErrOpenState        = errors.New("circuit breaker is open")
	ErrTooManyRequests  = errors.New("too many requests in circuit breaker half-open state")
)

// CircuitBreakerGroup manages multiple circuit breakers
type CircuitBreakerGroup struct {
	breakers map[string]*CircuitBreaker
	mutex    sync.RWMutex
}

// NewCircuitBreakerGroup creates a new CircuitBreakerGroup
func NewCircuitBreakerGroup() *CircuitBreakerGroup {
	return &CircuitBreakerGroup{
		breakers: make(map[string]*CircuitBreaker),
	}
}

// Get returns a circuit breaker by name, creating it if it doesn't exist
func (g *CircuitBreakerGroup) Get(name string, cfg Config) *CircuitBreaker {
	g.mutex.RLock()
	cb, exists := g.breakers[name]
	g.mutex.RUnlock()

	if exists {
		return cb
	}

	g.mutex.Lock()
	defer g.mutex.Unlock()

	// Check again in case another goroutine created it
	if cb, exists := g.breakers[name]; exists {
		return cb
	}

	cb = NewCircuitBreaker(name, cfg)
	g.breakers[name] = cb
	return cb
}

// GetAll returns all circuit breakers
func (g *CircuitBreakerGroup) GetAll() map[string]*CircuitBreaker {
	g.mutex.RLock()
	defer g.mutex.RUnlock()

	result := make(map[string]*CircuitBreaker)
	for name, cb := range g.breakers {
		result[name] = cb
	}
	return result
}

// ResetAll resets all circuit breakers
func (g *CircuitBreakerGroup) ResetAll() {
	g.mutex.RLock()
	defer g.mutex.RUnlock()

	for _, cb := range g.breakers {
		cb.Reset()
	}
}