package events

import (
	"context"
	"errors"
	"testing"
	"time"
)

func validEvent() Event {
	return Event{ID: "evt-1", Type: "OrderConfirmed", Source: "order", Subject: "order-42", Time: time.Now(), SchemaVersion: 1}
}

func TestConsumerIsIdempotent(t *testing.T) {
	c := NewConsumer()
	e := validEvent()
	for range 2 {
		if err := c.Handle(context.Background(), e); err != nil {
			t.Fatal(err)
		}
	}
	if got := c.Scheduled(e.Subject); got != 1 {
		t.Fatalf("scheduled %d times, want 1", got)
	}
}

func TestUnsupportedSchemaIsNotProcessed(t *testing.T) {
	c := NewConsumer()
	e := validEvent()
	e.SchemaVersion = 2
	if err := c.Handle(context.Background(), e); !errors.Is(err, ErrUnsupportedSchema) {
		t.Fatalf("got %v", err)
	}
	if got := c.Scheduled(e.Subject); got != 0 {
		t.Fatalf("scheduled %d times, want 0", got)
	}
}

func TestInvalidEventIsRejectedBeforeDeduplication(t *testing.T) {
	c := NewConsumer()
	e := validEvent()
	e.ID = ""
	if err := c.Handle(context.Background(), e); !errors.Is(err, ErrInvalidEvent) {
		t.Fatalf("got %v, want ErrInvalidEvent", err)
	}
	if got := c.Scheduled(e.Subject); got != 0 {
		t.Fatalf("scheduled %d times, want 0", got)
	}
}
