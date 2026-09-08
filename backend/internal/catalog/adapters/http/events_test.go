package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEventBrokerCoalescesPendingNotifications(t *testing.T) {
	broker := NewEventBroker()
	events, unsubscribe := broker.subscribe()
	defer unsubscribe()

	broker.Notify()
	broker.Notify()

	select {
	case <-events:
	default:
		t.Fatal("expected a catalog change notification")
	}
	select {
	case <-events:
		t.Fatal("pending notifications must be coalesced")
	default:
	}
}

func TestNotifyOnSuccessPublishesOnlyForSuccessfulMutation(t *testing.T) {
	broker := NewEventBroker()
	events, unsubscribe := broker.subscribe()
	defer unsubscribe()

	success := NotifyOnSuccess(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), broker.Notify)
	success.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPatch, "/v1/admin/channels/one", nil))
	select {
	case <-events:
	default:
		t.Fatal("successful mutation did not publish")
	}

	failure := NotifyOnSuccess(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "bad request", http.StatusBadRequest)
	}), broker.Notify)
	failure.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPatch, "/v1/admin/channels/one", nil))
	select {
	case <-events:
		t.Fatal("failed mutation must not publish")
	default:
	}
}
