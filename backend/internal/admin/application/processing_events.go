package application

import (
	"context"
	"sync"
)

type ProcessingEventType string

const (
	ProcessingEventUpdated   ProcessingEventType = "processing.updated"
	ProcessingEventCompleted ProcessingEventType = "processing.completed"
	ProcessingEventFailed    ProcessingEventType = "processing.failed"
	ProcessingEventHeartbeat ProcessingEventType = "worker.heartbeat"
)

type ProcessingEvent struct {
	Type ProcessingEventType `json:"type"`
	Item ProcessingItem      `json:"item"`
}

// ProcessingEventHub provides best-effort, in-process updates. Consumers must
// reconcile persisted state after reconnecting because a full channel drops an
// event rather than delaying a worker.
type ProcessingEventHub struct {
	mu          sync.Mutex
	nextID      uint64
	subscribers map[uint64]chan ProcessingEvent
}

func NewProcessingEventHub() *ProcessingEventHub {
	return &ProcessingEventHub{subscribers: make(map[uint64]chan ProcessingEvent)}
}

func (hub *ProcessingEventHub) Subscribe(ctx context.Context) <-chan ProcessingEvent {
	hub.mu.Lock()
	subscriberID := hub.nextID
	hub.nextID++
	events := make(chan ProcessingEvent, 16)
	hub.subscribers[subscriberID] = events
	hub.mu.Unlock()

	go func() {
		<-ctx.Done()
		hub.mu.Lock()
		defer hub.mu.Unlock()
		if events, ok := hub.subscribers[subscriberID]; ok {
			delete(hub.subscribers, subscriberID)
			close(events)
		}
	}()

	return events
}

func (hub *ProcessingEventHub) Publish(event ProcessingEvent) {
	hub.mu.Lock()
	defer hub.mu.Unlock()

	for _, events := range hub.subscribers {
		select {
		case events <- event:
		default:
		}
	}
}
