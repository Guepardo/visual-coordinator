// Package events provides the in-memory, per-plan document revision broker
// used to push Server-Sent Events after a document mutation commits.
package events

import "sync"

// subscriberBuffer is the maximum number of unread revision notifications kept
// per subscriber. The hub is best-effort: notifications only signal that the
// document changed and clients reload the current snapshot, so when a slow
// subscriber fills its buffer new notifications are dropped instead of
// blocking the publisher or other subscribers.
const subscriberBuffer = 16

// Hub is a concurrency-safe publish/subscribe broker keyed by plan ID.
//
// Publish never blocks on a subscriber: each subscriber owns a bounded buffer
// and excess notifications are discarded. Notifications are delivered only
// after a successful persistence commit by the application layer; publishing
// is never part of the database transaction.
type Hub struct {
	mu          sync.Mutex
	closed      bool
	subscribers map[string]map[<-chan int]*subscription
}

type subscription struct {
	ch chan int
}

// NewHub creates an empty hub ready for use.
func NewHub() *Hub {
	return &Hub{subscribers: make(map[string]map[<-chan int]*subscription)}
}

// Subscribe registers a new subscriber for planID and returns its receive-only
// channel. The channel has a bounded buffer; if the hub is closed, or closes
// later, the channel is closed so consumers can terminate promptly.
func (h *Hub) Subscribe(planID string) <-chan int {
	ch := make(chan int, subscriberBuffer)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		close(ch)
		return ch
	}
	if h.subscribers == nil {
		h.subscribers = make(map[string]map[<-chan int]*subscription)
	}
	subscribers := h.subscribers[planID]
	if subscribers == nil {
		subscribers = make(map[<-chan int]*subscription)
		h.subscribers[planID] = subscribers
	}
	subscribers[ch] = &subscription{ch: ch}
	return ch
}

// Unsubscribe removes the subscriber and closes its channel. It is idempotent
// and safe to call after the hub was closed or before Subscribe completed.
func (h *Hub) Unsubscribe(planID string, stream <-chan int) {
	if stream == nil {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	subscribers := h.subscribers[planID]
	if subscribers == nil {
		return
	}
	sub, ok := subscribers[stream]
	if !ok {
		return
	}
	delete(subscribers, stream)
	close(sub.ch)
	if len(subscribers) == 0 {
		delete(h.subscribers, planID)
	}
}

// Publish delivers revision to all current subscribers of planID without ever
// blocking. A subscriber whose buffer is full misses this notification; it
// still has earlier notifications queued and the client always refetches the
// latest document snapshot, so delivery is intentionally best-effort.
func (h *Hub) Publish(planID string, revision int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	for _, sub := range h.subscribers[planID] {
		select {
		case sub.ch <- revision:
		default:
		}
	}
}

// Close closes every active subscription and rejects new subscriptions by
// returning an already-closed channel. It is idempotent.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return
	}
	h.closed = true
	for _, subscribers := range h.subscribers {
		for _, sub := range subscribers {
			close(sub.ch)
		}
	}
	h.subscribers = nil
}
