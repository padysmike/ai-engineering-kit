package main

// A watcher is signalled through a channel with room for one signal: a watcher
// that has not looked yet learns of all later changes from the same signal. The
// channel is closed when the room is removed.

// watch subscribes to the changes of a room. The returned function ends the
// subscription.
func (s *roomStore) watch(code string) (<-chan struct{}, func(), bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	found, ok := s.lookUp(code)
	if !ok {
		return nil, nil, false
	}
	changed := make(chan struct{}, 1)
	found.watchers[changed] = true
	unsubscribe := func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(found.watchers, changed)
	}
	return changed, unsubscribe, true
}

// signalChange tells every watcher that the room has changed, without waiting
// for any of them. The caller holds the store's mu.
func (r *storedRoom) signalChange() {
	for watcher := range r.watchers {
		select {
		case watcher <- struct{}{}:
		default:
		}
	}
}
