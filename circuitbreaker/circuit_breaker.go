package circuitbreaker

import (
	"context"
	"errors"
	"log"
	"sync"
	"time"

	"influxql-proxy/config"
)

type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

var (
	ErrCircuitOpen = errors.New("circuit breaker is open - service unavailable")
	ErrTimeout     = errors.New("request timeout")
)

type CircuitBreaker interface {
	Execute(ctx context.Context, fn func() (interface{}, error)) (interface{}, error)
	State() State
	Reset()
}

type InfluxDBCircuitBreaker struct {
	mu               sync.RWMutex
	state            State
	failureCount     int
	threshold        int
	timeout          time.Duration
	resetTimeout     time.Duration
	lastFailureTime  time.Time
	enabled          bool
}

func NewInfluxDBCircuitBreaker(cfg *config.Config) *InfluxDBCircuitBreaker {
	if !cfg.CircuitBreakerEnabled {
		log.Println("Circuit breaker is disabled")
		return &InfluxDBCircuitBreaker{enabled: false}
	}

	return &InfluxDBCircuitBreaker{
		state:        StateClosed,
		threshold:    cfg.CircuitBreakerThreshold,
		timeout:      time.Duration(cfg.CircuitBreakerTimeoutMS) * time.Millisecond,
		resetTimeout: time.Duration(cfg.CircuitBreakerResetTimeoutMS) * time.Millisecond,
		enabled:      true,
	}
}

func (cb *InfluxDBCircuitBreaker) Execute(ctx context.Context, fn func() (interface{}, error)) (interface{}, error) {
	if !cb.enabled {
		return fn()
	}

	cb.mu.RLock()
	state := cb.state
	cb.mu.RUnlock()

	if state == StateOpen {
		cb.mu.Lock()
		if time.Since(cb.lastFailureTime) > cb.resetTimeout {
			cb.state = StateHalfOpen
			log.Println("Circuit breaker transitioning to Half-Open state")
		} else {
			cb.mu.Unlock()
			return nil, ErrCircuitOpen
		}
		cb.mu.Unlock()
	}

	resultChan := make(chan interface{}, 1)
	errorChan := make(chan error, 1)

	go func() {
		result, err := fn()
		if err != nil {
			errorChan <- err
			return
		}
		resultChan <- result
	}()

	select {
	case result := <-resultChan:
		cb.onSuccess()
		return result, nil
	case err := <-errorChan:
		cb.onFailure()
		return nil, err
	case <-ctx.Done():
		cb.onFailure()
		return nil, ctx.Err()
	case <-time.After(cb.timeout):
		cb.onFailure()
		return nil, ErrTimeout
	}
}

func (cb *InfluxDBCircuitBreaker) onSuccess() {
	if !cb.enabled {
		return
	}

	cb.mu.Lock()
	defer cb.mu.Unlock()

	if cb.state == StateHalfOpen || cb.state == StateOpen {
		log.Println("Circuit breaker transitioning to Closed state (success)")
		cb.state = StateClosed
		cb.failureCount = 0
	}
}

func (cb *InfluxDBCircuitBreaker) onFailure() {
	if !cb.enabled {
		return
	}

	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failureCount++
	cb.lastFailureTime = time.Now()

	if cb.state == StateClosed && cb.failureCount >= cb.threshold {
		log.Printf("Circuit breaker tripped! Failure count: %d/%d, transitioning to Open state",
			cb.failureCount, cb.threshold)
		cb.state = StateOpen
	} else if cb.state == StateHalfOpen {
		log.Println("Circuit breaker failed in Half-Open, transitioning back to Open state")
		cb.state = StateOpen
	}
}

func (cb *InfluxDBCircuitBreaker) State() State {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

func (cb *InfluxDBCircuitBreaker) Reset() {
	if !cb.enabled {
		return
	}

	cb.mu.Lock()
	defer cb.mu.Unlock()

	log.Println("Circuit breaker manually reset to Closed state")
	cb.state = StateClosed
	cb.failureCount = 0
}

func (cb *InfluxDBCircuitBreaker) GetMetrics() (failureCount int, currentState string) {
	if !cb.enabled {
		return 0, "disabled"
	}

	cb.mu.RLock()
	defer cb.mu.RUnlock()

	stateStr := "Closed"
	switch cb.state {
	case StateOpen:
		stateStr = "Open"
	case StateHalfOpen:
		stateStr = "Half-Open"
	}

	return cb.failureCount, stateStr
}
