package http

import (
	"fmt"
	nethttp "net/http"
	"sync"
	"time"
)

// EventBroker broadcasts catalog invalidations. Events carry no customer or
// catalog data; TV clients re-read the authorized catalog after a change.
type EventBroker struct {
	mu          sync.Mutex
	subscribers map[chan struct{}]struct{}
}

func NewEventBroker() *EventBroker {
	return &EventBroker{subscribers: make(map[chan struct{}]struct{})}
}

func (broker *EventBroker) Notify() {
	broker.mu.Lock()
	defer broker.mu.Unlock()
	for subscriber := range broker.subscribers {
		select {
		case subscriber <- struct{}{}:
		default: // A pending invalidation already covers this change.
		}
	}
}

func (broker *EventBroker) subscribe() (<-chan struct{}, func()) {
	updates := make(chan struct{}, 1)
	broker.mu.Lock()
	broker.subscribers[updates] = struct{}{}
	broker.mu.Unlock()
	return updates, func() {
		broker.mu.Lock()
		delete(broker.subscribers, updates)
		broker.mu.Unlock()
	}
}

func (broker *EventBroker) ServeHTTP(response nethttp.ResponseWriter, request *nethttp.Request) {
	flusher, ok := response.(nethttp.Flusher)
	if !ok {
		httpError(response, nethttp.StatusInternalServerError, "streaming unsupported")
		return
	}
	_ = nethttp.NewResponseController(response).SetWriteDeadline(time.Time{})
	response.Header().Set("Content-Type", "text/event-stream")
	response.Header().Set("Cache-Control", "no-cache, no-store")
	response.Header().Set("Connection", "keep-alive")
	response.Header().Set("X-Accel-Buffering", "no")
	updates, unsubscribe := broker.subscribe()
	defer unsubscribe()
	// A reconnect always re-reads the authorized catalog, covering Pub/Sub
	// notifications missed while this client or an API replica was offline.
	_, _ = fmt.Fprint(response, "retry: 3000\n\nevent: catalog\ndata: refresh\n\n")
	flusher.Flush()

	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()
	for {
		select {
		case <-request.Context().Done():
			return
		case <-updates:
			if _, err := fmt.Fprint(response, "event: catalog\ndata: changed\n\n"); err != nil {
				return
			}
			flusher.Flush()
		case <-heartbeat.C:
			if _, err := fmt.Fprint(response, ": keep-alive\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

type statusRecorder struct {
	nethttp.ResponseWriter
	status int
}

func (writer *statusRecorder) WriteHeader(status int) {
	writer.status = status
	writer.ResponseWriter.WriteHeader(status)
}

func NotifyOnSuccess(next nethttp.Handler, notify func()) nethttp.Handler {
	return nethttp.HandlerFunc(func(response nethttp.ResponseWriter, request *nethttp.Request) {
		recorder := &statusRecorder{ResponseWriter: response, status: nethttp.StatusOK}
		next.ServeHTTP(recorder, request)
		if recorder.status >= 200 && recorder.status < 300 {
			notify()
		}
	})
}

func httpError(response nethttp.ResponseWriter, status int, message string) {
	nethttp.Error(response, message, status)
}
