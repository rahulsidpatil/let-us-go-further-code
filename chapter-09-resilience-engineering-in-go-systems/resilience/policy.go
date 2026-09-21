package resilience

import (
	"context"
	"errors"
	"time"
)

type RetryableError struct{ Err error }

func (e RetryableError) Error() string { return e.Err.Error() }
func (e RetryableError) Unwrap() error { return e.Err }

type Policy struct {
	Attempts int
	Backoff  time.Duration
	Sleep    func(context.Context, time.Duration) error
}

func defaultSleep(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p Policy) Do(ctx context.Context, operation func(context.Context) error) error {
	attempts := p.Attempts
	if attempts < 1 {
		attempts = 1
	}
	sleep := p.Sleep
	if sleep == nil {
		sleep = defaultSleep
	}
	var err error
	for attempt := 0; attempt < attempts; attempt++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		err = operation(ctx)
		var retryable RetryableError
		if err == nil || !errors.As(err, &retryable) || attempt == attempts-1 {
			return err
		}
		delay := p.Backoff * time.Duration(1<<attempt)
		if err := sleep(ctx, delay); err != nil {
			return err
		}
	}
	return err
}

type Gate struct{ tokens chan struct{} }

func NewGate(limit int) *Gate {
	if limit < 1 {
		limit = 1
	}
	return &Gate{tokens: make(chan struct{}, limit)}
}

func (g *Gate) Acquire(ctx context.Context) (func(), error) {
	select {
	case g.tokens <- struct{}{}:
		return func() { <-g.tokens }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
