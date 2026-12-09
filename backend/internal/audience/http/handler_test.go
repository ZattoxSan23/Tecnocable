package http

import (
	"bytes"
	"context"
	"encoding/json"
	nethttp "net/http"
	"net/http/httptest"
	"tecnocable-go/backend/internal/audience/postgres"
	"testing"
)

type recorderStub struct{ called bool }

func (s *recorderStub) Record(_ context.Context, _ string, e postgres.Event) (postgres.Result, error) {
	s.called = true
	return postgres.Result{Accepted: true, WatchedSeconds: 12, SessionWatchedSeconds: 3}, nil
}
func TestEventRejectsUnownedWithoutCallingRecorder(t *testing.T) {
	s := &recorderStub{}
	h := NewHandler(s)
	body, _ := json.Marshal(postgres.Event{ProfileID: "00112233-4455-6677-8899-aabbccddeeff", SessionID: "00112233-4455-6677-8899-aabbccddeeff", Sequence: 1, State: "PLAYING", Foreground: true})
	req := httptest.NewRequest(nethttp.MethodPost, "/v1/audience/events", bytes.NewReader(body))
	w := httptest.NewRecorder()
	h.Event(w, req)
	if w.Code != nethttp.StatusForbidden || s.called {
		t.Fatalf("status=%d called=%v", w.Code, s.called)
	}
}
