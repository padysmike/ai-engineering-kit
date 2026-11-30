package main

import (
	"context"
	"time"
)

const (
	roomLifetime    = 30 * 24 * time.Hour
	cleanupInterval = time.Minute
)

// expired reports whether the room has lived its whole life. Only the time it
// was opened counts.
func (s *roomStore) expired(r *storedRoom) bool {
	return s.now().Sub(r.openedAt) >= roomLifetime
}

// remove deletes the room with the code, if one is stored, and tells its
// watchers. The caller holds mu.
func (s *roomStore) remove(code string) {
	stored, ok := s.rooms[code]
	if !ok {
		return
	}
	delete(s.rooms, code)
	for watcher := range stored.watchers {
		close(watcher)
	}
	clear(stored.watchers)
}

func (s *roomStore) removeExpired() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for code, stored := range s.rooms {
		if s.expired(stored) {
			s.remove(code)
		}
	}
}

// removeExpiredOn removes the expired rooms at every tick until ctx ends.
func (s *roomStore) removeExpiredOn(ctx context.Context, ticks <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			s.removeExpired()
		}
	}
}

func (s *roomStore) removeExpiredEvery(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	s.removeExpiredOn(ctx, ticker.C)
}
