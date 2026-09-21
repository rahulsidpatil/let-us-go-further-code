package events

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"
)

var ErrUnsupportedSchema = errors.New("unsupported event schema")
var ErrInvalidEvent = errors.New("invalid event")

type Event struct {
	ID            string          `json:"id"`
	Type          string          `json:"type"`
	Source        string          `json:"source"`
	Subject       string          `json:"subject"`
	Time          time.Time       `json:"time"`
	SchemaVersion int             `json:"schema_version"`
	CorrelationID string          `json:"correlation_id"`
	Data          json.RawMessage `json:"data"`
}

type Consumer struct {
	mu        sync.Mutex
	processed map[string]struct{}
	scheduled map[string]int
}

func NewConsumer() *Consumer {
	return &Consumer{processed: map[string]struct{}{}, scheduled: map[string]int{}}
}

func (c *Consumer) Handle(_ context.Context, event Event) error {
	if event.ID == "" || event.Type == "" || event.Source == "" || event.Subject == "" || event.Time.IsZero() {
		return ErrInvalidEvent
	}
	if event.SchemaVersion != 1 {
		return ErrUnsupportedSchema
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.processed[event.ID]; ok {
		return nil
	}
	c.scheduled[event.Subject]++
	c.processed[event.ID] = struct{}{}
	return nil
}

func (c *Consumer) Scheduled(subject string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.scheduled[subject]
}
