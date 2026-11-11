package http

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestEventBrokerSendsCatalogRefreshOnConnect(t *testing.T) {
	server := httptest.NewServer(NewEventBroker())
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	reader := bufio.NewReader(response.Body)
	for i := 0; i < 4; i++ {
		line, readErr := reader.ReadString('\n')
		if strings.TrimSpace(line) == "event: catalog" {
			return
		}
		if readErr != nil {
			t.Fatalf("no refresh event on connect: %v", readErr)
		}
	}
	t.Fatal("no catalog refresh event on connect")
}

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
