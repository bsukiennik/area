package webhooks

import (
	"context"
	"testing"
	"time"

	"main.go/contracts"
)

func TestChannelDispatcherDispatch(t *testing.T) {
	dispatcher := NewChannelDispatcher(2, time.Hour)

	first := contracts.Event{Service: "GitHub", Type: "push", DeliveryID: "delivery-1", ResourceID: "1"}
	if !dispatcher.Dispatch(first) {
		t.Fatal("first delivery was rejected")
	}
	if dispatcher.Dispatch(first) {
		t.Fatal("duplicate delivery was accepted")
	}

	select {
	case event := <-dispatcher.events:
		if event.DeliveryID != first.DeliveryID {
			t.Fatalf("dispatched delivery = %q, want %q", event.DeliveryID, first.DeliveryID)
		}
	default:
		t.Fatal("event was not queued")
	}
}

func TestChannelDispatcherRunIsAsynchronous(t *testing.T) {
	dispatcher := NewChannelDispatcher(4, time.Hour)
	processed := make(chan contracts.Event, 1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go dispatcher.Run(ctx, func(_ context.Context, event contracts.Event) {
		processed <- event
	})

	event := contracts.Event{Service: "GitHub", Type: "pull_request", DeliveryID: "delivery-7", ResourceID: "42"}
	if !dispatcher.Dispatch(event) {
		t.Fatal("delivery was rejected")
	}

	select {
	case got := <-processed:
		if got.DeliveryID != event.DeliveryID {
			t.Fatalf("processed delivery = %q, want %q", got.DeliveryID, event.DeliveryID)
		}
	case <-time.After(time.Second):
		t.Fatal("event was not processed by the background worker")
	}
}
