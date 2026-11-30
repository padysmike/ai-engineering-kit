package main

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// sendRecorder runs sendOnChange in a synctest bubble and notes when it sends
// and what the state was then.
type sendRecorder struct {
	changed chan struct{}
	// mu guards state, sentAt and sent, as the store's lock guards a room.
	mu     sync.Mutex
	state  int
	sentAt []time.Duration
	sent   []int
	cancel context.CancelFunc
	ended  chan error
}

func startSending(sendTakes time.Duration) *sendRecorder {
	ctx, cancel := context.WithCancel(context.Background())
	r := &sendRecorder{changed: make(chan struct{}, 1), cancel: cancel, ended: make(chan error, 1)}
	start := time.Now()
	go func() {
		r.ended <- sendOnChange(ctx, r.changed, sendInterval, func() error {
			r.mu.Lock()
			r.sentAt = append(r.sentAt, time.Since(start))
			r.sent = append(r.sent, r.state)
			r.mu.Unlock()
			time.Sleep(sendTakes)
			return nil
		})
	}()
	synctest.Wait()
	return r
}

func (r *sendRecorder) change() {
	r.mu.Lock()
	r.state++
	r.mu.Unlock()
	select {
	case r.changed <- struct{}{}:
	default:
	}
	synctest.Wait()
}

func (r *sendRecorder) stop(t *testing.T) {
	r.cancel()
	if err := <-r.ended; !errors.Is(err, context.Canceled) {
		t.Errorf("ended with %v", err)
	}
}

func (r *sendRecorder) expect(t *testing.T, at []time.Duration, states []int) {
	t.Helper()
	synctest.Wait()
	r.mu.Lock()
	defer r.mu.Unlock()
	if !slices.Equal(r.sentAt, at) || !slices.Equal(r.sent, states) {
		t.Errorf("sent states %v at %v, want %v at %v", r.sent, r.sentAt, states, at)
	}
}

func TestSendOnChange_NoChange_SendsOnlyTheFirstTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := startSending(0)

		time.Sleep(time.Minute)

		r.expect(t, []time.Duration{0}, []int{0})
		r.stop(t)
	})
}

func TestSendOnChange_ChangesInQuickSuccession_AreMergedIntoOneLaterSend(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := startSending(0)

		for range 3 {
			time.Sleep(50 * time.Millisecond)
			r.change()
		}
		time.Sleep(time.Second)

		r.expect(t, []time.Duration{0, sendInterval}, []int{0, 3})
		r.stop(t)
	})
}

func TestSendOnChange_ChangeAfterAQuietSpell_IsSentAtOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := startSending(0)

		time.Sleep(time.Second)
		r.change()

		r.expect(t, []time.Duration{0, time.Second}, []int{0, 1})
		r.stop(t)
	})
}

func TestSendOnChange_SlowSend_StillLeavesTheIntervalAfterIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := startSending(time.Second)

		r.change()
		time.Sleep(3 * time.Second)

		r.expect(t, []time.Duration{0, time.Second + sendInterval}, []int{0, 1})
		r.stop(t)
	})
}
