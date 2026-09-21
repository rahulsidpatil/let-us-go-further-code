package evidence

import (
	"context"
	"testing"
)

func TestCorrelationPreservesCancellation(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	ctx := WithCorrelationID(parent, "corr-1")
	cancel()
	<-ctx.Done()
	if id, ok := CorrelationID(ctx); !ok || id != "corr-1" {
		t.Fatalf("CorrelationID() = %q, %v", id, ok)
	}
}

func TestRecorderBoundsDimensionsAndBuffer(t *testing.T) {
	r := NewRecorder(1)
	r.Record(Event{Operation: "order-123", Outcome: "a raw error", Reference: "safe-1"})
	r.Record(Event{Operation: "checkout", Outcome: "success", Reference: "safe-2"})
	s := r.Snapshot()
	if s.Counts["other:other"] != 1 || s.Counts["checkout:success"] != 1 {
		t.Fatalf("unexpected counts: %#v", s.Counts)
	}
	if len(s.Recent) != 1 || s.Dropped != 1 {
		t.Fatalf("unexpected buffer: %#v", s)
	}
}
