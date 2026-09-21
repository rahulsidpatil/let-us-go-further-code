package outbox

import (
	"errors"
	"sync"
	"testing"
)

func TestConfirmIsAtomic(t *testing.T) {
	s := NewStore()
	s.SetFailOutbox(true)
	if err := s.Confirm("o-1"); !errors.Is(err, ErrOutboxWrite) {
		t.Fatalf("got %v", err)
	}
	if s.Status("o-1") != "" || s.EventCount() != 0 {
		t.Fatal("partial transaction became visible")
	}
}

func TestConfirmIsIdempotent(t *testing.T) {
	s := NewStore()
	if err := s.Confirm("o-1"); err != nil {
		t.Fatal(err)
	}
	if err := s.Confirm("o-1"); err != nil {
		t.Fatal(err)
	}
	if s.EventCount() != 1 {
		t.Fatalf("got %d events, want 1", s.EventCount())
	}
}

func TestConcurrentConfirmationProducesOneEvent(t *testing.T) {
	s := NewStore()
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := s.Confirm("o-1"); err != nil {
				t.Errorf("confirm: %v", err)
			}
		}()
	}
	wg.Wait()
	if s.Status("o-1") != "confirmed" || s.EventCount() != 1 {
		t.Fatalf("status=%q events=%d, want confirmed and 1", s.Status("o-1"), s.EventCount())
	}
}
