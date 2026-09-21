package evidence

import (
	"context"
	"sync"
)

type correlationKey struct{}

func WithCorrelationID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, correlationKey{}, id)
}

func CorrelationID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(correlationKey{}).(string)
	return id, ok && id != ""
}

type Event struct {
	Operation string
	Outcome   string
	Reference string
}

type Snapshot struct {
	Counts  map[string]uint64
	Recent  []Event
	Dropped uint64
}

type Recorder struct {
	mu      sync.Mutex
	limit   int
	counts  map[string]uint64
	recent  []Event
	dropped uint64
}

func NewRecorder(limit int) *Recorder {
	if limit < 0 {
		limit = 0
	}
	return &Recorder{limit: limit, counts: make(map[string]uint64)}
}

func bounded(value string, allowed map[string]bool, fallback string) string {
	if allowed[value] {
		return value
	}
	return fallback
}

var operations = map[string]bool{"create_order": true, "publish_outbox": true, "checkout": true}
var outcomes = map[string]bool{"success": true, "invalid": true, "deadline": true, "internal": true}

func (r *Recorder) Record(event Event) {
	event.Operation = bounded(event.Operation, operations, "other")
	event.Outcome = bounded(event.Outcome, outcomes, "other")
	r.mu.Lock()
	defer r.mu.Unlock()
	r.counts[event.Operation+":"+event.Outcome]++
	if len(r.recent) == r.limit {
		r.dropped++
		return
	}
	r.recent = append(r.recent, event)
}

func (r *Recorder) Snapshot() Snapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	counts := make(map[string]uint64, len(r.counts))
	for key, value := range r.counts {
		counts[key] = value
	}
	return Snapshot{Counts: counts, Recent: append([]Event(nil), r.recent...), Dropped: r.dropped}
}
