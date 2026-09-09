package application

import (
	"context"
	"testing"
	"time"
)

func TestProcessingEventHubPublishesToSubscriber(t *testing.T) {
	hub := NewProcessingEventHub()
	events := hub.Subscribe(context.Background())
	want := ProcessingEvent{
		Type: ProcessingEventUpdated,
		Item: ProcessingItem{ID: "job-1", Kind: ProcessingKindMedia, Status: ProcessingStatusRunning},
	}

	hub.Publish(want)
	got := <-events

	if got != want {
		t.Fatalf("event = %#v, want %#v", got, want)
	}
}

func TestProcessingEventHubRemovesCancelledSubscriber(t *testing.T) {
	hub := NewProcessingEventHub()
	ctx, cancel := context.WithCancel(context.Background())
	events := hub.Subscribe(ctx)
	cancel()

	select {
	case _, open := <-events:
		if open {
			t.Fatal("subscription remained open after context cancellation")
		}
	case <-time.After(time.Second):
		t.Fatal("subscription was not removed after context cancellation")
	}
}
