package webhook

import (
	"sync"
	"time"
)

type DeliveryStore interface {
	Claim(id string) bool
	Release(id string)
}

type MemoryDeliveryStore struct {
	mu  sync.Mutex
	ttl time.Duration
	ids map[string]time.Time
}

func NewMemoryDeliveryStore(ttl time.Duration) *MemoryDeliveryStore {
	return &MemoryDeliveryStore{ttl: ttl, ids: make(map[string]time.Time)}
}

func (s *MemoryDeliveryStore) Claim(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.expireLocked()
	if _, exists := s.ids[id]; exists {
		return false
	}
	s.ids[id] = time.Now().Add(s.ttl)
	return true
}

func (s *MemoryDeliveryStore) Release(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.ids, id)
}

func (s *MemoryDeliveryStore) expireLocked() {
	now := time.Now()
	for id, expiry := range s.ids {
		if !expiry.After(now) {
			delete(s.ids, id)
		}
	}
}
