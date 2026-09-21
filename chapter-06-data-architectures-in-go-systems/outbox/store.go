package outbox

import (
	"errors"
	"sync"
)

var ErrOutboxWrite = errors.New("outbox write failed")

type Store struct {
	mu         sync.Mutex
	orders     map[string]string
	events     []string
	failOutbox bool
}

func NewStore() *Store { return &Store{orders: map[string]string{}} }

func (s *Store) SetFailOutbox(fail bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failOutbox = fail
}

func (s *Store) Confirm(orderID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.orders[orderID] == "confirmed" {
		return nil
	}
	orders := make(map[string]string, len(s.orders)+1)
	for k, v := range s.orders {
		orders[k] = v
	}
	events := append([]string(nil), s.events...)
	orders[orderID] = "confirmed"
	if s.failOutbox {
		return ErrOutboxWrite
	}
	events = append(events, "OrderConfirmed:"+orderID)
	s.orders, s.events = orders, events
	return nil
}

func (s *Store) Status(orderID string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.orders[orderID]
}

func (s *Store) EventCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.events)
}
