package webhooks

import (
	"context"
	"sync"
	"time"

	"main.go/contracts"
)

// EventHandler processes an accepted event. Long-running work belongs here,
// never in the webhook HTTP handler.
type EventHandler func(context.Context, contracts.Event)

// Dispatcher hands verified events to background processing.
type Dispatcher interface {
	// Dispatch returns false when the delivery is a duplicate or the queue is
	// full. The HTTP handler still acknowledges such deliveries.
	Dispatch(contracts.Event) bool
}

// ChannelDispatcher is a bounded, non-blocking dispatcher with basic delivery
// de-duplication based on the service delivery id.
type ChannelDispatcher struct {
	events chan contracts.Event

	mu   sync.Mutex
	seen map[string]time.Time
	ttl  time.Duration
	max  int
}

// NewChannelDispatcher builds a dispatcher with the given buffer size and
// de-duplication window.
func NewChannelDispatcher(buffer int, dedupeTTL time.Duration) *ChannelDispatcher {
	if buffer < 1 {
		buffer = 128
	}
	if dedupeTTL <= 0 {
		dedupeTTL = 24 * time.Hour
	}
	return &ChannelDispatcher{
		events: make(chan contracts.Event, buffer),
		seen:   make(map[string]time.Time),
		ttl:    dedupeTTL,
		max:    4096,
	}
}

// Run consumes events until the context is cancelled.
func (d *ChannelDispatcher) Run(ctx context.Context, handler EventHandler) {
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-d.events:
			if handler != nil {
				handler(ctx, event)
			}
		}
	}
}

// Healthy reports whether the bounded queue has room for new deliveries.
func (d *ChannelDispatcher) Healthy() bool {
	return d != nil && len(d.events) < cap(d.events)
}

// Dispatch records the delivery id and queues the event without blocking.
func (d *ChannelDispatcher) Dispatch(event contracts.Event) bool {
	if !d.markSeen(event.DeliveryID) {
		return false
	}
	select {
	case d.events <- event:
		return true
	default:
		return false
	}
}

// markSeen returns false for a delivery id that was already accepted within
// the de-duplication window.
func (d *ChannelDispatcher) markSeen(deliveryID string) bool {
	if deliveryID == "" {
		return true
	}

	d.mu.Lock()
	defer d.mu.Unlock()

	now := time.Now()
	for id, seenAt := range d.seen {
		if now.Sub(seenAt) > d.ttl {
			delete(d.seen, id)
		}
	}
	if _, ok := d.seen[deliveryID]; ok {
		return false
	}
	if len(d.seen) >= d.max {
		var oldestID string
		var oldestAt time.Time
		for id, seenAt := range d.seen {
			if oldestID == "" || seenAt.Before(oldestAt) {
				oldestID, oldestAt = id, seenAt
			}
		}
		delete(d.seen, oldestID)
	}
	d.seen[deliveryID] = now
	return true
}
