package resilience

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPermanentErrorIsNotRetried(t *testing.T) {
	attempts := 0
	err := Policy{Attempts: 3}.Do(context.Background(), func(context.Context) error {
		attempts++
		return errors.New("declined")
	})
	if err == nil || attempts != 1 {
		t.Fatalf("err=%v attempts=%d", err, attempts)
	}
}

func TestTransientErrorRecoversWithinBound(t *testing.T) {
	attempts := 0
	p := Policy{Attempts: 3, Backoff: time.Second, Sleep: func(context.Context, time.Duration) error { return nil }}
	err := p.Do(context.Background(), func(context.Context) error {
		attempts++
		if attempts < 3 {
			return RetryableError{Err: errors.New("temporary")}
		}
		return nil
	})
	if err != nil || attempts != 3 {
		t.Fatalf("err=%v attempts=%d", err, attempts)
	}
}

func TestGateWaitHonorsContext(t *testing.T) {
	gate := NewGate(1)
	release, err := gate.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := gate.Acquire(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Acquire() error = %v", err)
	}
}
